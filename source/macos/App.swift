import AppKit
import WebKit
import Foundation

final class ItzApp: NSObject, NSApplicationDelegate, NSWindowDelegate, WKScriptMessageHandler, WKNavigationDelegate, WKUIDelegate {
    var window: NSWindow!
    var web: WKWebView!
    var core: Process?
    var input: Pipe?
    var output: Pipe?
    var buffer = Data()
    var quitting = false
    var loaded = false

    func applicationDidFinishLaunching(_ notification: Notification) {
        let config = WKWebViewConfiguration()
        config.websiteDataStore = .nonPersistent()
        config.userContentController.add(self, name: "itzstats")
        config.userContentController.addUserScript(WKUserScript(source: """
            window.native = (key,id,op,data) => window.webkit.messageHandlers.itzstats.postMessage({Key:key,ID:id,Op:op,Data:data});
            """, injectionTime: .atDocumentStart, forMainFrameOnly: true))
        web = WKWebView(frame: .zero, configuration: config)
        web.navigationDelegate = self
        web.uiDelegate = self
        window = NSWindow(contentRect: NSRect(x:0,y:0,width:1000,height:885),
                          styleMask:[.titled,.closable,.miniaturizable,.resizable],
                          backing:.buffered,defer:false)
        window.title="itzStats"
        window.minSize=NSSize(width:380,height:480)
        window.contentView=web
        window.delegate=self
        window.isReleasedWhenClosed=false
        window.center()
        let main = NSMenu()
        let appItem = NSMenuItem()
        main.addItem(appItem)
        let appMenu = NSMenu()
        appMenu.addItem(withTitle:"Über itzStats", action:#selector(NSApplication.orderFrontStandardAboutPanel(_:)), keyEquivalent:"")
        appMenu.addItem(NSMenuItem.separator())
        appMenu.addItem(withTitle:"itzStats beenden", action:#selector(NSApplication.terminate(_:)), keyEquivalent:"q")
        appItem.submenu=appMenu
        let editItem=NSMenuItem()
        main.addItem(editItem)
        let edit=NSMenu(title:"Bearbeiten")
        edit.addItem(withTitle:"Ausschneiden", action:Selector(("cut:")), keyEquivalent:"x")
        edit.addItem(withTitle:"Kopieren", action:Selector(("copy:")), keyEquivalent:"c")
        edit.addItem(withTitle:"Einsetzen", action:Selector(("paste:")), keyEquivalent:"v")
        edit.addItem(withTitle:"Alles auswählen", action:Selector(("selectAll:")), keyEquivalent:"a")
        editItem.submenu=edit
        NSApp.mainMenu=main
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps:true)
        startCore()
    }
    func startCore() {
        guard let url=Bundle.main.url(forAuxiliaryExecutable:"itzstats-core") else {
            warning("Programmdatei fehlt. Bitte itzStats erneut aus dem ZIP entpacken."); return
        }
        let proc=Process(), stdin=Pipe(), stdout=Pipe()
        proc.executableURL=url
        proc.standardInput=stdin
        proc.standardOutput=stdout
        proc.standardError=FileHandle.standardError
        input=stdin; output=stdout; core=proc
        stdout.fileHandleForReading.readabilityHandler={ [weak self] handle in
            let part=handle.availableData
            if part.isEmpty {handle.readabilityHandler=nil; return}
            DispatchQueue.main.async {self?.consume(part)}
        }
        proc.terminationHandler={ [weak self] _ in
            DispatchQueue.main.asyncAfter(deadline:.now()+0.3) {
                guard let self=self,!self.quitting else{return}
                self.warning("Die lokale itzStats-Datenverbindung wurde beendet. Bitte die App erneut öffnen.")
            }
        }
        do {try proc.run()} catch {warning("itzStats konnte nicht gestartet werden: "+error.localizedDescription)}
    }
    func consume(_ part:Data){
        buffer.append(part)
        while let idx=buffer.firstIndex(of:10){
            let line=Data(buffer[..<idx]);buffer.removeSubrange(...idx)
            guard let obj=(try? JSONSerialization.jsonObject(with:line)) as? [String:Any],
                  let kind=obj["kind"] as? String else{continue}
            let text=obj["text"] as? String ?? ""
            switch kind {
            case "html":
                guard !loaded else{continue};loaded=true
                web.loadHTMLString(text,baseURL:nil)
            case "js":
                if loaded {web.evaluateJavaScript(text,completionHandler:nil)}
            case "quit": NSApp.terminate(nil)
            case "show": window.makeKeyAndOrderFront(nil)
            case "warning","error": warning(text)
            default: break
            }
        }
        if buffer.count>64*1024*1024 {buffer.removeAll();warning("Antwort zu groß. Bitte itzStats neu starten.")}
    }
    func userContentController(_ userContentController:WKUserContentController,didReceive message:WKScriptMessage){
        guard message.name=="itzstats", message.frameInfo.isMainFrame,
              let o=message.body as? [String:Any], JSONSerialization.isValidJSONObject(o),
              var bytes=try? JSONSerialization.data(withJSONObject:o),
              bytes.count<20*1024*1024,let handle=input?.fileHandleForWriting else{return}
        bytes.append(10)
        do{try handle.write(contentsOf:bytes)}catch{warning("Die lokale Datenverbindung ist nicht verfügbar.")}
    }
    func webView(_ webView:WKWebView,decidePolicyFor navigationAction:WKNavigationAction,decisionHandler:@escaping(WKNavigationActionPolicy)->Void){
        let url=navigationAction.request.url
        if url?.absoluteString=="about:blank" || url==nil {decisionHandler(.allow)}
        else {decisionHandler(.cancel)}
    }
    func webView(_ webView:WKWebView,runJavaScriptAlertPanelWithMessage message:String,initiatedByFrame frame:WKFrameInfo,completionHandler:@escaping()->Void){
        warning(message);completionHandler()
    }
    func webView(_ webView:WKWebView,runJavaScriptConfirmPanelWithMessage message:String,initiatedByFrame frame:WKFrameInfo,completionHandler:@escaping(Bool)->Void){
        let a=NSAlert();a.messageText="itzStats";a.informativeText=message;a.addButton(withTitle:"OK");a.addButton(withTitle:"Abbrechen")
        completionHandler(a.runModal() == .alertFirstButtonReturn)
    }
    func warning(_ text:String){
        let a=NSAlert();a.messageText="itzStats";a.informativeText=text;a.addButton(withTitle:"OK");a.runModal()
    }
    func windowShouldClose(_ sender:NSWindow)->Bool{sender.orderOut(nil);return false}
    func applicationShouldHandleReopen(_ sender:NSApplication,hasVisibleWindows flag:Bool)->Bool{window.makeKeyAndOrderFront(nil);return true}
    func applicationShouldTerminateAfterLastWindowClosed(_ sender:NSApplication)->Bool{false}
    func applicationWillTerminate(_ notification:Notification){
        quitting=true
        try? input?.fileHandleForWriting.close()
        if let p=core,p.isRunning{
            for _ in 0..<20{if !p.isRunning{break};Thread.sleep(forTimeInterval:0.05)}
            if p.isRunning{p.terminate()}
        }
        output?.fileHandleForReading.readabilityHandler=nil
    }
}
let app=NSApplication.shared
let delegate=ItzApp()
app.delegate=delegate
app.setActivationPolicy(.regular)
app.run()
