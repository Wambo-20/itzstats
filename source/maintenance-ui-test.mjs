// Browser smoke tests with synthetic data against the actual embedded HTML.
import {readFileSync,writeFileSync,mkdirSync,mkdtempSync,existsSync} from 'node:fs';
import {spawnSync} from 'node:child_process';
import {tmpdir} from 'node:os';
import {join,resolve} from 'node:path';
import {fileURLToPath,pathToFileURL} from 'node:url';
const root=fileURLToPath(new URL('.',import.meta.url));
const out=resolve(process.argv[2]||join(tmpdir(),'itzstats-maintenance-preview'));
mkdirSync(out,{recursive:true});
const chrome=process.env.CHROME_BIN||['/usr/bin/google-chrome','/usr/bin/google-chrome-stable','/usr/bin/chromium'].find(existsSync);
if(!chrome)throw Error('Chromium not installed');
const now=Math.floor(Date.now()/1000);
for(const [platform,mode,theme,width,height] of [
 ['windows','single','dark',980,900],
 ['homeassistant','all','dark',1448,1084],
 ['nas','single','light',1280,920],
 ['homeassistant','single','light',500,850]
]){
 const html=readFileSync(join(root,platform,'index.html'),'utf8');
 const catalog=JSON.parse(readFileSync(join(root,platform,'maintenance.go'),'utf8').match(/const maintenanceCatalog = `([^\x60]+)`/)[1]);
 const data={Catalog:catalog,Entries:[{SN:'one',Profile:'generic-fdm',Marks:{guides:{At:now-86400*100,Seconds:0},belts:{At:now-86400*60,Seconds:3600*80},fans:{At:now-86400*10,Seconds:3600*230}}},{SN:'two',Profile:'bambu-a1',Marks:{fans:{At:now-86400*3,Seconds:0},rails:{At:now-86400*12,Seconds:0},z_screw:{At:now-86400*70,Seconds:0},cutter:{At:now-86400*20,Seconds:0}}},{SN:'three',Profile:'bambu-p3c',Marks:{}}]};
 const fixtures={devices:[{SN:'one',Name:'X1 Carbon',Online:true},{SN:'two',Name:'A1 links',Online:true},{SN:'three',Name:'P3C',Online:false}],jobs:[{SN:'one',Seconds:3600*260},{SN:'two',State:'FINISH',Last:now-86400,Seconds:3600*24,Parts:[{Type:'PLA',Grams:2100}]}]};
 const fixture=`
 (async()=>{
 const assert=(x,m)=>{if(!x)throw Error(m)};
 state=${JSON.stringify(fixtures)};
 let payload=${JSON.stringify(data)},saved=0;
 ${platform==='windows'?'sourceMode="local";':''}
 rpc=async(op,d={})=>{if(op==='maintenanceState')return payload;if(op==='maintenanceDone'){saved++;payload.Entries[0].Marks[d.Name]={At:Math.floor(Date.now()/1000),Seconds:3600*260};return true}throw Error(op)};
 document.documentElement.dataset.theme=${JSON.stringify(theme)};
 const maintRPC=rpc,maintState=state;
 const profileGroups=materialGroups([{State:'FINISH',Parts:[{Type:'PLA',Vendor:'Bambu Lab',Profile:'PLA Basic',Color:'#FFFFFF',Grams:3,Meters:1},{Type:'PLA',Vendor:'Bambu Lab',Profile:'PLA Matte',Color:'#ffffff',Grams:6,Meters:2},{Type:'PLA',Vendor:'Bambu Lab',Profile:'PLA Basic',Color:'#ffffff',Grams:9,Meters:3},{Type:'PLA',Color:'#FFFFFF',Grams:5,Meters:2}]}]);
 assert(profileGroups.length===3&&profileGroups[0].g===12&&profileGroups[0].label.includes('Basic'),'same color different profiles and legacy separate');
 assert(validBuddySeconds(10)===10&&validBuddySeconds(20)===20&&validBuddySeconds(60)===60&&validBuddySeconds(0)===0&&validBuddySeconds(999)===0,'valid duration options');
 uiPrefs.BuddySeconds=20;
 ${platform==='windows'?'desktopBuddySettings();':'browserBuddySettings();'}
 assert($('buddyDuration').value==='20','stored duration selected');
 $('modal').close();uiPrefs.BuddySeconds=0;
 const mood=()=>document.querySelector('#buddyLauncher .lid .on').dataset.f+'/'+document.querySelector('#buddyLauncher .lip .on').dataset.f,at=Math.floor(Date.now()/1000),keep=state;
 uiPrefs.BuddyStill=true;Buddies.sync();
 for(const [want,s,log] of [
  ['open/smile',{devices:[{Online:true,Printing:true}],jobs:[]},[]],
  ['smile/grin',{devices:[{Online:true,Printing:true}],jobs:[{State:'FINISH',Last:at-20}]},[]],
  ['sad/frown',{devices:[],jobs:[{State:'FAILED',Last:at-20},{State:'FINISH',Last:at-90}]},[]],
  ['smile/smile',{devices:[],jobs:[{State:'FAILED',Last:at-20,PersonalLabel:'test'},{State:'FINISH',Last:at-900}]},[]],
  ['star/grin',{devices:[],jobs:[{State:'FINISH',Last:at-20}]},[{Title:'Druckaufträge · 100 Drucke (Lebenswerk)',At:at-10}]],
  ['smile/smile',{devices:[],jobs:[]},[{Title:'Neue Monatsherausforderung · Test',At:at-10}]],
  ['wide/o',{devices:[],jobs:[],seriesStatus:'pending'},[{Title:'Deine Druckserie',At:at}]],
  ['smile/smile',{devices:[],jobs:[],seriesStatus:'done'},[{Title:'Deine Druckserie',At:at}]]
 ]){state=s;Buddies.feel(log);assert(mood()===want,'Buddy '+want+' statt '+mood())}
 const moving=document.querySelector('#buddyLauncher .buddyMascot').getAnimations({subtree:true}).map(a=>(a.transitionProperty||'motion')+' '+a.effect.target.className);assert(!moving.length,'Buddy still when switched off: '+moving);
 window.scrollTo(0,0);showPersonalComment('Hallo');assert($('buddyComment').classList.contains('speech'),'speech bubble on the overview');
 const bubble=$('buddyComment').getBoundingClientRect();assert(bubble.left>=0&&bubble.right<=innerWidth,'bubble inside the window');hidePersonalComment();
 buddyInApp('Deine Druckserie','Eins');buddyInApp('Serie gerettet!','Zwei');assert($('buddy').classList.contains('speech')&&$('buddyText').textContent==='Eins'&&buddyWaiting.length===1,'messages wait for each other');const wait=setTimeout,delays=[];window.setTimeout=(f,ms)=>{delays.push(ms);return 0};armBuddyTimeout();uiPrefs.BuddyAppSeconds=20;armBuddyTimeout();uiPrefs.BuddyAppSeconds=-1;armBuddyTimeout();uiPrefs.BuddyAppSeconds=0;window.setTimeout=wait;assert(delays.join()==='8000,20000','bubble leaves on its own, later or not at all: '+delays);buddyWaiting=[];hideBuddyOverlay();
 const saveRPC=rpc,sent=[];rpc=async(op,d)=>{if(op==='uiSettingsSave'){sent.push(JSON.parse(d.Secret));return true}return saveRPC(op,d)};
 buddyMenu(settings);assert(!$('buddyMoves').checked,'Buddy switch reflects setting');$('buddyKind-streak').click();await uiSaveQueue;assert(sent.at(-1).BuddyMute.join()==='streak','kind saved');$('bubbleDuration').value='60';$('bubbleDuration').onchange({target:$('bubbleDuration')});await uiSaveQueue;assert(sent.at(-1).BuddyAppSeconds===60&&sent.at(-1).BuddySeconds===0,'bubble duration saved on its own');uiPrefs.BuddyAppSeconds=0;
 buddyInApp('Deine Druckserie','Stumm');assert(!buddyWaiting.length,'muted kind stays silent');assert(Buddies.muted('Serie gerettet!')&&!Buddies.muted('Wartung prüfen'),'only the chosen kind');
 $('buddyEnabled').click();assert(!$('buddyKind-care').disabled&&$('buddyDuration').disabled,'bubble still on');$('buddyApp').click();assert($('bubbleDuration').disabled&&Buddies.off()&&$('buddyKind-care').disabled&&$('buddyDuration').disabled,'details off when both places are off');$('buddyApp').click();$('buddyEnabled').click();assert(Buddies.can(),'both places back');$('buddyKind-streak').click();await uiSaveQueue;assert(sent.at(-1).BuddyMute.length===0,'kind back on');rpc=saveRPC;$('modal').close();
uiPrefs.BuddyStill=false;Buddies.sync();
 {// Nothing twice within a week unless asked, and the memory outlives a restart.
  const old=rpc,kept=[];rpc=async(op,d)=>{if(op==='uiSettingsSave'){kept.push(JSON.parse(d.Secret));return true}return old(op,d)};
  let stored=true;try{localStorage.removeItem('itzstats.buddy.heard')}catch{stored=false}
  assert(stored===${platform!=='windows'},'storage as in the real app');
  uiPrefs.BuddySaid=[];state={devices:[],jobs:[{State:'FAILED',Last:Math.floor(Date.now()/1000)}],cur:0};Buddies.feel([]);
  const say=()=>{hidePersonalComment();$('buddy').hidden=true;assert(Buddies.joke(true),'remark shown');return $('buddyCommentText').textContent},heard=[],count=buddyFitting(Buddies.facts()).length;assert(count>=8,'remarks after a failed print');
  const rounds=count+22;for(let i=0;i<rounds;i++)heard.push(say());
  assert(new Set(heard.slice(0,count)).size===count,'every remark once first');
  assert(heard.every((x,i)=>!i||x!==heard[i-1])&&heard.every((x,i)=>i<2||x!==heard[i-2]),'never the same again right away: '+heard);
  await uiSaveQueue;const memory=stored?JSON.parse(localStorage.getItem('itzstats.buddy.heard')):kept.at(-1).BuddySaid;
  assert(memory.length===count&&(stored?!kept.length:kept.length===rounds),'remarks remembered');
  hidePersonalComment();assert(!Buddies.joke()&&$('buddyComment').hidden,'quiet when everything was heard');
  rpc=old;uiPrefs.BuddySaid=uiPrefs.BuddySaidAt=null;
 }
 {// Checklist for new printers: ticks what itzStats sees itself, and asks for the rest before connecting.
  state={devices:[{SN:'x',Name:'P1S',Online:true,Files:'Kein Dateizugriff'},{SN:'y',Name:'P1P',Online:true,Files:''}],jobs:[{SN:'y',State:'FINISH',Parts:[{Grams:5}]},{SN:'x',State:'FINISH',Parts:[]}]};
  assert(usageHint(state.devices[0]).includes('Speicheroption')&&!usageHint(state.devices[1])&&!usageHint({SN:'z',Brand:'creality'}),'hint only where the amount is missing');
  assert(usageButton(state.jobs[1])&&!usageButton(state.jobs[0]),'way back to the checklist');
  printerChecklist(state.devices[0],()=>{});const item=id=>document.querySelector('[data-check-item="'+id+'"]');
  assert(item('net0').checked&&item('net0').disabled&&!item('use2').checked&&item('use2').disabled&&!item('use0').disabled,'own findings ticked');
  printerChecklist(state.devices[1],()=>{});assert([...document.querySelectorAll('[data-check-item]')].every(x=>x.checked),'all done after the first print');
  setupBambu({},false);assert(!checksReady()&&$('err').textContent,'open points stop the connection');document.querySelectorAll('[data-check-item^="net"]').forEach(x=>x.click());assert(document.querySelectorAll('.mustChecks [data-check-item]').length===2&&!checksReady()&&$('test').textContent.startsWith('Ohne Filament'),'storage points are asked for');document.querySelectorAll('.mustChecks [data-check-item]').forEach(x=>x.click());assert(checksReady()&&$('test').textContent.startsWith('Verbindung'),'ready');setupBambu({},false);document.querySelectorAll('[data-check-item^="net"]').forEach(x=>x.click());assert(!checksReady()&&checksReady(),'saved knowingly without them');
  setupBambu({SN:'x'},true);assert(checksReady()&&!document.querySelector('[data-check-item]'),'no list when editing');$('modal').close();
 }
 state=keep;

 const testNow=Math.floor(Date.now()/1000);
 state={devices:maintState.devices.map(d=>({...d})),cur:0,best:0,seriesStatus:'lost',jobs:[
  {ID:'ok',SN:'one',Name:'Gut',State:'FINISH',Start:testNow-80,Last:testNow-70,Seconds:10,Parts:[]},
  {ID:'abort',SN:'one',Name:'Test',State:'FAILED',Start:testNow-60,Last:testNow-50,Seconds:10,Progress:10,Parts:[]}
 ]};
 let markCalls=0,commentCalls=0,serverJob=state.jobs[1];
 rpc=async(op,d={})=>{
  if(op==='personalMark'){assert(d.Name==='abort','correct job');serverJob.PersonalLabel=d.Secret;markCalls++;return d.Secret?'Na gut, ich glaub dir. Diesmal.':''}
  if(op==='status')return state;
  if(op==='buddyComment'){commentCalls++;showPersonalComment(d.Name);return true;}
  return maintRPC(op,d);
 };
 paint();assert($('success').textContent==='50 %','raw success ratio');
 historyView();markPersonalPrint(1);
 assert($('title').textContent==='Sei ehrlich …','confirmation');
 $('markTest').click();for(let i=0;i<8;i++)await Promise.resolve();
 assert(markCalls===1&&$('success').textContent==='100 %'&&!document.querySelector('.stats').textContent.includes('nicht gewertet'),'personal ratio without a note');
 assert(serverJob.State==='FAILED'&&serverJob.Seconds===10,'raw data remains');
 assert(!$('buddyComment').hidden,'comment visible');$('buddyComment').querySelector('button').click();assert($('buddyComment').hidden,'comment x');
 assert(getComputedStyle($('buddyLauncher')).backgroundColor==='rgba(0, 0, 0, 0)','no permanent background');
 historyView();markPersonalPrint(1);$('markReset').click();for(let i=0;i<8;i++)await Promise.resolve();
 assert(markCalls===2&&$('success').textContent==='50 %','undo restores quota');
 ${platform==='windows'?"sourceMode='server';assert(personalAction(state.jobs[1],1).includes('Server'),'read-only client');sourceMode='local';":''}
 state=maintState;rpc=maintRPC;
 // Medals: old hubs can still send technical rule text; it must not appear
 // in the actual detail modal. A rounded fill needs no outer compositor.
 const originalLoadPinSheets=loadPinSheets;
 loadPinSheets=async()=>{};
 const legacyPin={Goal:23,Name:'Vitamin Itz',Date:testNow,Value:1,Rule:'Einen erfolgreichen Druck eines beliebigen Modells von itzdruckt abschließen. Ausschließlich DesignerUserId == 682904995 prüfen; unabhängig von Titel, Modell-ID oder Profil-ID.'};
 const secretGroup={Key:'secret',Title:'Geheime Medaillen',Unit:'Pin',Pins:[legacyPin]};
 pinCollections=[{Year:-2027,Earned:0,Total:12,Categories:[]},{Year:2027,Earned:0,Total:48,Categories:[]},{Year:0,Earned:1,Total:1,Categories:[secretGroup]}];
 selectedCollection=2027;renderPins();
 const tabs=document.querySelector('.glassCollectionTabs'),tabsStyle=getComputedStyle(tabs);
 assert(tabsStyle.boxShadow==='none'&&tabsStyle.backdropFilter==='none'&&tabsStyle.borderTopWidth==='0px'&&parseFloat(tabsStyle.borderTopLeftRadius)>=28,'rounded collection bar without rectangular shadow or backdrop');
 assert(tabs.querySelectorAll('button').length===3&&tabs.querySelector('.selected').textContent==='Jahreskollektion','collection tabs and selection');
 assert(getComputedStyle(tabs.querySelector('.selected')).boxShadow==='none','selected pill has no clipped outer shadow');
 tabs.querySelectorAll('button')[2].click();
 assert(selectedCollection===0,'lifetime tab selection');
 document.querySelector('.pinCell').click();
 assert(document.querySelector('.pinRule').textContent==='Einen erfolgreichen Druck eines beliebigen Modells von itzdruckt abschließen.','Vitamin Itz detail without internal rule');
 assert(!document.querySelector('.pinDetail').textContent.includes('DesignerUserId'),'technical metadata not rendered');
 assert(pinRule(secretGroup,{...legacyPin,Date:0})==='Wie du diesen Pin freischaltest, bleibt ein Geheimnis.','locked rule stays secret');
 assert(!pinRule(secretGroup,{Goal:30,Name:'Bankrott',Date:testNow,Rule:'internal formula'}).includes('formula'),'Bankrott legacy rule');
 assert(!pinRule(secretGroup,{Goal:31,Name:'Die Antwort auf alles',Date:testNow,Rule:'internal formula'}).includes('formula'),'42-minute legacy rule');
 $('modal').close();loadPinSheets=originalLoadPinSheets;
 pinCollections=[];selectedCollection=null;
 await maintenanceView();
 assert(!$('modal').open,'maintenance must not open modal');
 assert($('dashboardScreen').hidden&&!$('maintenanceScreen').hidden,'screen swap');
 assert($('maintenancePrinter').value===''&&$('maintenancePrinter').options.length===4,'all and saved printers');
 assert(document.querySelectorAll('.maint-device-card').length===3,'all printers counted');
 assert(!document.getElementById('maintenanceProfile'),'no model picker');
 document.querySelector('[data-maint-printer="0"]').click();
 assert($('maintenancePrinter').value==='one','card navigation');
 assert(document.querySelectorAll('.maint-item').length===5,'five independent checks');
 assert(document.querySelectorAll('.maint-chip.late').length>=1,'due check visible');
 window.confirm=()=>true;
 document.querySelector('[data-maint-done="0"]').click();
 await Promise.resolve();await Promise.resolve();await Promise.resolve();await Promise.resolve();
 assert(saved===1,'confirmation writes correct task');
 assert(payload.Entries[0].Marks.guides.Seconds===3600*260,'confirmation baseline');
 assert(!$('modal').open,'confirm does not return to modal');
 assert(document.querySelector('.maint-back').getAttribute('aria-label')==='Zu allen Druckern','back label in single view');
 document.querySelector('.maint-back').click();
 assert($('dashboardScreen').hidden&&!$('maintenanceScreen').hidden,'first back stays in maintenance');
 assert($('maintenancePrinter').value===''&&document.querySelectorAll('.maint-device-card').length===3,'first back restores all printers');
 assert(document.querySelector('[data-nav="maintenance"]').classList.contains('active'),'maintenance remains active');
 assert(document.querySelector('.maint-back').getAttribute('aria-label')==='Zur Übersicht','back label in all view');
 $('maintenancePrinter').value='two';$('maintenancePrinter').dispatchEvent(new Event('change'));
 assert($('maintenancePrinter').value==='two'&&document.querySelectorAll('.maint-item').length===8,'dropdown selection');
 const texts=[...document.querySelectorAll('.maint-item')].map(x=>x.querySelector('b').textContent+'|'+x.querySelector('small').textContent+'|'+(x.querySelector('.maint-state')?.textContent||''));
 assert(texts.includes('Filamentmesser prüfen|alle 3 kg Filament|noch 0,9 kg')&&texts.includes('Lüfter reinigen|jede Woche|noch 4 Tage')&&texts.includes('Riemen nachspannen|Wenn der Drucker es meldet|'),'each part has its own interval: '+texts.join('; '));
 const before=saved;$('maintStart').click();for(let i=0;i<20;i++)await Promise.resolve();assert(saved===before+3,'start counting for every part without a date');
 document.querySelector('.maint-back').click();
 assert($('maintenancePrinter').value==='','dropdown selection also returns to all printers');
 document.querySelector('.maint-back').click();
 assert(!$('dashboardScreen').hidden&&$('maintenanceScreen').hidden,'second back goes home');
 assert(document.querySelector('[data-nav="home"]').classList.contains('active'),'home navigation');
 maintenancePrinter=${JSON.stringify(mode==='single'?'one':'')};
 await maintenanceView();
 assert(document.querySelector('[data-nav="maintenance"]').classList.contains('active'),'maintenance navigation');
 assert(document.documentElement.scrollWidth <= window.innerWidth+2,'horizontal overflow');
 assert(document.querySelector('.maint-art img')?.naturalWidth>0 || await new Promise(resolve=>{const img=document.querySelector('.maint-art img');if(!img)return resolve(false);img.onload=()=>resolve(true);img.onerror=()=>resolve(false)}),'printer image loaded');
 document.body.dataset.uiTest='passed';
 })().catch(e=>{document.body.dataset.uiTest='failed';document.body.dataset.uiError=e.message});
 `;
 // Strip network startup only; every actual screen and event handler is unchanged.
 let content=html.replace(/\n(?:checkUpdate\(\);setInterval\(\(\)=>checkUpdate\(false\),60000\);[^\n]*\n)?initUIPrefs\(\)\.then\([\s\S]*?(?=<\/script>)/,'\n'+fixture+'\n');
 if(content===html)throw Error(platform+': startup boundary not found');
 // The desktop window has no localStorage.
 if(platform==='windows')content='<script>Object.defineProperty(window,"localStorage",{get(){throw Error("not available")}})</script>'+content;
 const dir=mkdtempSync(join(tmpdir(),'itz-ui-'));
 const file=join(dir,'index.html');writeFileSync(file,content);
 const args=['--headless=new','--no-sandbox','--disable-gpu','--disable-dev-shm-usage','--no-first-run','--disable-background-networking','--virtual-time-budget=3000','--window-size='+width+','+height,'--user-data-dir='+join(dir,'profile')];
 const url=pathToFileURL(file).href,base=platform+'-'+mode+'-'+theme+'-'+width;
 const run=spawnSync(chrome,[...args,'--dump-dom',url],{encoding:'utf8',timeout:45000,maxBuffer:8*1024*1024});
 if(run.status!==0||!run.stdout.includes('data-ui-test="passed"'))throw Error(base+': '+(run.stdout.match(/data-ui-error="[^"]+"/)?.[0]||run.stderr.slice(-1200)||String(run.error)));
 const result=spawnSync(chrome,[...args,'--screenshot='+join(out,base+'.png'),url],{encoding:'utf8',timeout:45000,maxBuffer:1024*1024});
 if(result.status!==0||!existsSync(join(out,base+'.png')))throw Error(base+' screenshot: '+result.stderr.slice(-700));
 console.log(base+': passed');
}
