// Several open windows on the same data: one shows a message, and closing it once clears it everywhere.
// Run on a staged build: node buddy-shared-test.cjs homeassistant/index.html
const {chromium}=require('playwright'),assert=require('node:assert/strict'),{resolve}=require('node:path')
;(async()=>{
 const browser=await chromium.launch(),file='file://'+resolve(process.argv[2]),at=Math.floor(Date.now()/1000)
 const server={log:[],marks:{shown:[],read:[],gone:[]},old:false}
 const answer=(op,d)=>{
  if(op==='notificationLog')return server.log
  if(op==='buddyMarks'){if(server.old)throw Error('unbekannt');const list=server.marks[d.Name],fresh=(d.Secret||'').split(',').filter(k=>k&&list&&!list.includes(k));list?.push(...fresh);return {Fresh:fresh.length>0,Read:server.marks.read,Gone:server.marks.gone}}
  if(op==='achievements')return []
  if(op==='status')return {devices:[],jobs:[],cur:0,best:0}
  return null
 }
 // Separate contexts behave like separate devices. "front" and "hidden" stand for the real window state.
 const open=async(front,hidden=false)=>{
  const page=await (await browser.newContext({viewport:{width:1200,height:800}})).newPage()
  await page.exposeFunction('hub',(op,d)=>{try{return {v:answer(op,d||{})}}catch(e){return {e:e.message}}})
  await page.goto(file)
  await page.evaluate(([f,h])=>{rpc=async(op,d)=>{const r=await hub(op,d);if(r.e)throw Error(r.e);return r.v};document.hasFocus=()=>window.front;window.front=f;window.away=h;Object.defineProperty(document,'hidden',{get:()=>window.away});uiReady=true;$('modal').open&&$('modal').close()},[front,hidden])
  await page.evaluate(()=>pollBuddy());return page
 }
 const poll=p=>p.evaluate(()=>pollBuddy()),shows=p=>p.evaluate(()=>$('buddy').hidden?'':buddyTitle),count=p=>p.evaluate(()=>$('buddyCount').hidden?0:+$('buddyCount').textContent)
 const say=t=>server.log.unshift({Title:t,Text:'Test',At:at+server.log.length})
 const a=await open(false),b=await open(true),c=await open(false,true)
 say('Serie gerettet!');for(const p of [a,b,c])await poll(p)
 assert.deepEqual([await shows(a),await shows(b),await shows(c)],['','Serie gerettet!',''],'only the window in front')
 assert.deepEqual([await count(a),await count(b),await count(c)],[1,1,1])
 await b.click('.buddyClose');await b.waitForTimeout(100);for(const p of [a,c])await poll(p)
 assert.deepEqual([await count(a),await count(b),await count(c)],[0,0,0],'closed once, read everywhere')
 await c.evaluate(()=>{window.away=false;window.front=true});await poll(c);assert.equal(await shows(c),'','not again when another window comes to the front')
 await c.evaluate(()=>{window.away=true;window.front=false})
 // Nobody in front: a visible window takes over after half a minute. Shown there, closed elsewhere.
 await b.evaluate(()=>{window.front=false});say('Druckserie unterbrochen');await poll(a);assert.equal(await shows(a),'')
 await a.evaluate(()=>{for(const q of webBuddyQueue)q.at-=31000});await poll(a);assert.equal(await shows(a),'Druckserie unterbrochen')
 await b.evaluate(async()=>{noticeList=await rpc('notificationLog');markRead(noticeList)});await b.waitForTimeout(100);await poll(a)
 assert.equal(await shows(a),'','disappears when read elsewhere');assert.equal(await count(a),0)
 // A server without shared marks: every window keeps working on its own.
 server.old=true;say('Deine Druckserie');await b.evaluate(()=>{window.front=true});await poll(b);assert.equal(await shows(b),'Deine Druckserie')
 await b.click('.buddyClose');assert.equal(await count(b),0)
 await browser.close();console.log('buddy shared OK')
})().catch(e=>{console.error(e);process.exit(1)})
