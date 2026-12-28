'use strict';
const {contextBridge,ipcRenderer}=require('electron');
contextBridge.exposeInMainWorld('native',(key,id,op,data)=>{
 if(typeof key!=='string'||!Number.isInteger(id)||typeof op!=='string'||!data||typeof data!=='object')return;
 ipcRenderer.send('itzstats:rpc',{Key:key,ID:id,Op:op,Data:data});
});
