'use strict';
const {app, BrowserWindow, ipcMain, protocol, dialog, Tray, Menu, nativeImage} = require('electron');
const {spawn}=require('node:child_process');
const path=require('node:path');
const readline=require('node:readline');
protocol.registerSchemesAsPrivileged([{scheme:'itzstats',privileges:{standard:true,secure:true}}]);
app.setName('itzStats');
let win,core,tray,html='',quitting=false,ready=false;
const origin='itzstats://app/index.html';
function warning(text){if(!quitting)dialog.showMessageBox({type:'warning',title:'itzStats',message:String(text)});}
if(!app.requestSingleInstanceLock()){app.quit();}
else {
 app.on('second-instance',()=>{if(win){win.show();win.focus();}});
 app.whenReady().then(()=>{
   protocol.handle('itzstats',req=>{
     if(req.url!==origin||!html)return new Response('Nicht verfügbar',{status:404});
     return new Response(html,{headers:{'Content-Type':'text/html; charset=utf-8','Content-Security-Policy':"default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; connect-src 'none'; frame-src 'none'; base-uri 'none'; form-action 'none'"}});
   });
   win=new BrowserWindow({width:1000,height:885,minWidth:380,minHeight:480,title:'itzStats',show:true,webPreferences:{preload:path.join(__dirname,'preload.js'),contextIsolation:true,nodeIntegration:false,sandbox:true,webSecurity:true}});
   // Das Dock behält nach Updates teils das alte Symbol; beim Start das aktuelle setzen.
   const dockIcon=nativeImage.createFromPath(path.join(process.resourcesPath,'itzStats.png'));if(app.dock&&!dockIcon.isEmpty())app.dock.setIcon(dockIcon);
   const trayImage=nativeImage.createFromPath(path.join(process.resourcesPath,'itzStatsTrayTemplate.png'));trayImage.setTemplateImage(true);
   tray=new Tray(trayImage);tray.setToolTip('itzStats');tray.setContextMenu(Menu.buildFromTemplate([{label:'itzStats öffnen',click:()=>{win.show();win.focus();}},{label:'itzStats beenden',click:()=>app.quit()}]));
   win.webContents.session.setPermissionRequestHandler((_contents,_permission,callback)=>callback(false));
   win.webContents.setWindowOpenHandler(()=>({action:'deny'}));
   win.webContents.on('will-navigate',(event,url)=>{if(url!==origin)event.preventDefault();});
   win.webContents.on('did-finish-load',()=>{ready=true;});
   win.on('close',e=>{if(!quitting){e.preventDefault();win.hide();}});
   core=spawn(path.join(process.resourcesPath,'itzstats-core'),[],{stdio:['pipe','pipe','inherit']});
   core.stdin.on('error',()=>{if(!quitting)warning('Die lokale Datenverbindung wurde beendet.');});
   core.on('error',e=>warning('itzStats konnte nicht gestartet werden: '+e.message));
   core.on('exit',()=>{if(!quitting)warning('Der Statistikdienst wurde beendet. Bitte App neu starten.');});
   readline.createInterface({input:core.stdout,crlfDelay:Infinity}).on('line',line=>{
     let msg;try{msg=JSON.parse(line)}catch{return;}
     switch(msg.kind){
       case 'html': if(!html){html=msg.text;ready=true;win.loadURL(origin).catch(e=>warning(e.message));} break;
       case 'js': if(ready&&win&&!win.isDestroyed())win.webContents.executeJavaScript(msg.text).catch(()=>{});break;
       case 'quit': app.quit();break;
       case 'show':win.show();win.focus();break;
       case 'error':case 'warning':warning(msg.text);break;
     }
   });
   ipcMain.on('itzstats:rpc',(event,data)=>{
     if(!win||event.sender!==win.webContents||event.senderFrame?.url!==origin||event.senderFrame!==win.webContents.mainFrame||!core?.stdin.writable)return;
     let json;try{json=JSON.stringify(data)}catch{return;}
     if(Buffer.byteLength(json)>20*1024*1024)return;
     core.stdin.write(json+'\n');
   });
 });
 app.on('activate',()=>{if(win){win.show();win.focus();}});
 app.on('before-quit',()=>{quitting=true;if(core){core.stdin.end();}});
}
