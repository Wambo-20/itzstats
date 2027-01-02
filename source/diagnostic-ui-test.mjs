import assert from 'node:assert/strict';
import fs from 'node:fs';
for(const module of ['windows','homeassistant','nas']){
 const html=fs.readFileSync(new URL('./'+module+'/index.html',import.meta.url),'utf8');
 const block=html.match(/\/\/ BEGIN job-diagnostic([\s\S]*?)\/\/ END job-diagnostic/);
 assert.ok(block,module+' diagnostic functions absent');
 const make=new Function(block[1]+'\nreturn buildJobDiagnostic')();
 const device={SN:'SERIAL_PRIVATE_123',IP:'192.168.10.11',Secret:'PRIVATE_API_KEY',Pin:'PRIVATE_PIN',FilePin:'PRIVATE_FILE_PIN',Name:'PRIVATE_DEVICE_NAME',Brand:'bambu',Link:'online 192.168.10.11',Files:'token=PRIVATE_TOKEN'};
 const job={ID:'ID_SERIAL_PRIVATE_123',SN:device.SN,Name:'Körper12 + Aufsatz',File:'C:\\Users\\PRIVATE_USER\\Desktop\\Assembly.gcode.3mf',Task:'42',Plate:'plate_1',MD5:'a'.repeat(32),Start:100,Last:220,Seconds:120,Parts:[{ID:'1',Type:'PLA',Grams:12,Meters:4,Profile:'PRIVATE_PROFILE'}],Note:'HTTP 404 https://user:PRIVATE_PASS@host/path?token=other',CacheNote:'Kein Treffer',LastFileCheckAt:220,LastFileCheckNote:'Datei fehlt'};
 const report=make(job,device,'Windows','0.6.13','0.6.13',{at:'2026-12-27T21:00:00Z',message:'HTTP 404'});
 assert.equal(report.job.file,'Assembly.gcode.3mf');
 assert.equal(report.job.task,'42');
 assert.equal(report.job.checksumPresent,true);
 assert.equal(report.fileChecks.lastManual,'HTTP 404');
 assert.equal(report.materials[0].grams,12);
 const json=JSON.stringify(report);
 for(const secret of ['SERIAL_PRIVATE_123','192.168.10.11','PRIVATE_API_KEY','PRIVATE_PIN','PRIVATE_FILE_PIN','PRIVATE_DEVICE_NAME','PRIVATE_TOKEN','PRIVATE_USER','PRIVATE_PROFILE','PRIVATE_PASS','a'.repeat(32)])assert.ok(!json.includes(secret),module+' exported '+secret);
 assert.equal(make({...job,File:'/usb/REGULA~5.BGC'},device,'HA','0.6.13','',null).job.file,'usb/REGULA~5.BGC');
 assert.ok(html.includes('Diagnose exportieren'));
 assert.ok(html.includes('onclick="backupView()">Backup</button>')&&html.includes('id="restoreCheck"'),module+' backup absent');
 for(const old of ['migrationView','exportView()','statisticsImportView'])assert.ok(!html.includes(old),module+' still offers '+old);
 const problem=new Function(block[1]+'\nreturn buildProblemReport')();
 const other={SN:'OTHER_SERIAL_9',IP:'drucker.PRIVATE.lan',Name:'PRIVATE_DEVICE_NAME'};
 const text=problem({problem:'Bricht ab\nseit gestern, IP 192.168.10.11, drucker.PRIVATE.lan',model:'P1S',device,job:{...job,State:'PAUSE',Progress:41.6,Seconds:600},devices:[device,other],system:'NAS 0.8.0',labels:{PAUSE:'Pausiert'}});
 for(const part of ['Problem: Bricht ab seit gestern','Drucker: P1S (Bambu Lab)','nicht verbunden','Pausiert bei 42 % · Druckzeit 10 min','itzStats: NAS 0.8.0','Eingerichtete Drucker: 2'])assert.ok(text.includes(part),module+' problem report lacks '+part+'\n'+text);
 for(const secret of ['PRIVATE','192.168.10.11','OTHER_SERIAL_9','Assembly','Körper12'])assert.ok(!text.includes(secret),module+' problem report exposes '+secret);
 const synced=o=>problem({problem:'x',system:'NAS 0.8.0',now:100000,online:o});
 assert.ok(synced({enabled:true,last:99400,late:false,error:'Online-Server meldet HTTP 500 192.168.10.11',errorAt:92800}).includes('itzStats Online: letzter Abgleich vor 10 min · letzter Fehler vor 2 h: Online-Server meldet HTTP 500 [IP entfernt]'),module+' sync status wrong');
 assert.ok(synced({enabled:true,last:0,late:true}).includes('itzStats Online: noch kein Abgleich · überfällig'),module+' missing sync not reported');
 assert.ok(!synced({enabled:false,last:5,error:'x'}).includes('itzStats Online'),module+' reports a disconnected account');
 assert.ok(!problem({problem:'x',devices:[],system:'NAS 0.8.0'}).includes('\nDrucker: '),module+' problem report invents a printer');
 assert.ok(html.includes('onclick="problemView()">Problem melden</button>'),module+' problem button absent');
 for(const part of ['id="problemReach"','Ohne E-Mail-Adresse oder verbundenes Online-Konto können wir dir nicht antworten.','placeholder="zum Beispiel deine E-Mail-Adresse"'])assert.ok(html.includes(part),module+' reply hint absent');
 console.log(module+' diagnostic privacy and fields OK');
}
// The showcase lists earned pins by origin and never reveals locked secret pins.
for(const module of ['windows','homeassistant','nas']){
 const html=fs.readFileSync(new URL('./'+module+'/index.html',import.meta.url),'utf8');
 const block=html.match(/function showcaseGroups\(collections\)\{[\s\S]*?\n\}/);
 assert.ok(block,module+' showcase groups absent');
 const groups=new Function(block[0]+'\nreturn showcaseGroups')();
 const pin=(Name,Date)=>({Name,Date});
 const all=[
  {Year:2028,Categories:[{Key:'prints',Pins:[pin('y28',5)]}]},
  {Year:2027,Categories:[{Key:'prints',Pins:[pin('y27',2),pin('open',0)]}]},
  {Year:-2027,Categories:[{Key:'monthly',Pins:[pin('jan',3),pin('champion',4)]}]},
  {Year:0,Categories:[{Key:'prints',Pins:[pin('life',2)]},{Key:'secret',Pins:[pin('LOCKED',0),pin('found',6)]},{Key:'stage',Pins:[pin('trip',7)]}]}
 ];
 const found=groups(all);
 assert.deepEqual(found.map(x=>[x.title,x.items.map(i=>i.p.Name)]),[['Jahreskollektion 2028',['y28']],['Jahreskollektion 2027',['y27']],['Herausforderungen',['champion','jan']],['Lebenswerk',['life']],['Gemeinsame Reise',['trip']],['Geheime Pins',['found']]]);
 for(const {year,gi,i,p} of found.flatMap(x=>x.items))assert.equal(all.find(c=>c.Year===year).Categories[gi].Pins[i],p);
 all[3].Categories.pop();
 assert.ok(!groups(all).some(x=>x.title==='Gemeinsame Reise'),module+' hints at stages nobody has earned');
 all[3].Categories[1].Pins=[pin('LOCKED',0)];
 assert.ok(!groups(all).some(x=>x.title==='Geheime Pins'),module+' shows an empty secret group');
 console.log(module+' showcase groups OK');
}
// The whole page script must parse: a name declared twice leaves the page empty.
for(const module of ['windows','homeassistant','nas']){
 const html=fs.readFileSync(new URL('./'+module+'/index.html',import.meta.url),'utf8');
 for(const script of html.matchAll(/<script[^>]*>([\s\S]*?)<\/script>/g))new Function(script[1]);
 const block=html.match(/function lossParts\(j\)\{[\s\S]*?\n\}/);assert.ok(block,module+' loss share absent');
 const loss=new Function(block[0]+'\nreturn lossParts')(),job={SN:'X',State:'FAILED',Progress:68,LossParts:[{Grams:200,Meters:50}]};
 assert.equal(Math.round(loss(job)[0].Grams),136);
 for(const other of [{State:'FINISH'},{Plausibility:'excluded'},{Progress:0},{LossParts:undefined,Parts:job.LossParts}])assert.equal(loss({...job,...other}).length,0,module);
 console.log(module+' page script and loss share OK');
}
