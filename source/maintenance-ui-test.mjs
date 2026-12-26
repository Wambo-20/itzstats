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
 const data={Catalog:catalog,Entries:[{SN:'one',Profile:'generic-fdm',Marks:{guides:{At:now-86400*100,Seconds:0},belts:{At:now-86400*60,Seconds:3600*80},fans:{At:now-86400*10,Seconds:3600*230}}},{SN:'two',Profile:'generic-fdm',Marks:{}}]};
 const fixtures={devices:[{SN:'one',Name:'X1 Carbon',Online:true},{SN:'two',Name:'A1 links',Online:true},{SN:'three',Name:'P3C',Online:false}],jobs:[{SN:'one',Seconds:3600*260},{SN:'two',Seconds:3600*24}]};
 const fixture=`
 (async()=>{
 const assert=(x,m)=>{if(!x)throw Error(m)};
 state=${JSON.stringify(fixtures)};
 let payload=${JSON.stringify(data)},saved=0;
 ${platform==='windows'?'sourceMode="local";':''}
 rpc=async(op,d={})=>{if(op==='maintenanceState')return payload;if(op==='maintenanceDone'){saved++;payload.Entries[0].Marks[d.Name]={At:Math.floor(Date.now()/1000),Seconds:3600*260};return true}throw Error(op)};
 document.documentElement.dataset.theme=${JSON.stringify(theme)};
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
 assert($('maintenancePrinter').value==='two'&&document.querySelectorAll('.maint-item').length===5,'dropdown selection');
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
