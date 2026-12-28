'use strict';
const {app, BrowserWindow, ipcMain, protocol, dialog, Notification} = require('electron');
const {spawn}=require('node:child_process');
const path=require('node:path');
const icon=path.join(process.resourcesPath,'itzstats.png');
const buddyIcon=path.join(process.resourcesPath,'buddy.png');
const smoke=process.argv.includes('--itzstats-smoke');
const notices=new Set();
function notifyBuddy(msg){
 if(msg.disabled||!Notification.isSupported())return;
 if(!msg.force&&win?.isFocused()&&!win.isMinimized())return;
 const n=new Notification({title:String(msg.title),body:String(msg.text),icon:buddyIcon});
 notices.add(n);n.on('close',()=>notices.delete(n));n.on('failed',()=>notices.delete(n));
 n.on('click',()=>{if(win){win.restore();win.show();win.focus();win.webContents.executeJavaScript('openDesktopBuddy('+JSON.stringify(String(msg.title))+')').catch(()=>{});}});
 n.show();
}
const readline=require('node:readline');
protocol.registerSchemesAsPrivileged([{scheme:'itzstats',privileges:{standard:true,secure:true}}]);
app.setName('itzStats');
let win,core,html='',quitting=false,ready=false;
const origin='itzstats://app/index.html';
function warning(text){if(smoke){console.error(text);app.exit(1);return;}if(!quitting)dialog.showMessageBox({type:'warning',title:'itzStats',message:String(text)});}
if(!app.requestSingleInstanceLock()){app.quit();}
else {
 app.on('second-instance',()=>{if(win){win.show();win.focus();}});
 app.whenReady().then(()=>{
   protocol.handle('itzstats',req=>{
     if(req.url!==origin||!html)return new Response('Nicht verfügbar',{status:404});
     return new Response(html,{headers:{'Content-Type':'text/html; charset=utf-8','Content-Security-Policy':"default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; connect-src 'none'; frame-src 'none'; base-uri 'none'; form-action 'none'"}});
   });
   win=new BrowserWindow({width:1000,height:885,minWidth:380,minHeight:480,title:'itzStats',icon,show:true,webPreferences:{preload:path.join(__dirname,'preload.js'),contextIsolation:true,nodeIntegration:false,sandbox:true,webSecurity:true}});
   win.webContents.session.setPermissionRequestHandler((_contents,_permission,callback)=>callback(false));
   win.webContents.setWindowOpenHandler(()=>({action:'deny'}));
   win.webContents.on('will-navigate',(event,url)=>{if(url!==origin)event.preventDefault();});
   win.webContents.on('did-finish-load',()=>{ready=true;if(smoke){win.webContents.executeJavaScript("(async()=>{const v=await rpc('sourceInfo');return document.body.innerText.includes('itzStats') && v.Version==='0.6.18'})()").then(ok=>{if(!ok)throw new Error('RPC smoke failed');console.log('Electron window and RPC smoke passed');app.quit();}).catch(e=>{console.error(e);app.exit(1);});}});
   win.on('closed',()=>{win=null;app.quit();});
   core=spawn(path.join(process.resourcesPath,'itzstats-core'),[],{stdio:['pipe','pipe','inherit']});
   core.stdin.on('error',()=>{if(!quitting)warning('Die lokale Datenverbindung wurde beendet.');});
   core.on('error',e=>warning('itzStats konnte nicht gestartet werden: '+e.message));
   core.on('exit',()=>{if(!quitting)warning('Der Statistikdienst wurde beendet. Bitte App neu starten.');});
   readline.createInterface({input:core.stdout,crlfDelay:Infinity}).on('line',line=>{
     let msg;try{msg=JSON.parse(line)}catch{return;}
     switch(msg.kind){
       case 'html': if(!html){html=msg.text;win.loadURL(origin).catch(e=>warning(e.message));} break;
       case 'js': if(ready&&win&&!win.isDestroyed())win.webContents.executeJavaScript(msg.text).catch(()=>{});break;
       case 'buddy':notifyBuddy(msg);break;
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
 if(smoke)setTimeout(()=>{if(!quitting){console.error('Smoke timed out');app.exit(1);}},30000).unref();
}
