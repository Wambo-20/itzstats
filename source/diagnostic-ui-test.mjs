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
 console.log(module+' diagnostic privacy and fields OK');
}
