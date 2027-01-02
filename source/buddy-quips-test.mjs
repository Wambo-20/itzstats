// Checks the shared remarks of Buddy without a browser. Run: node source/buddy-quips-test.mjs
import {existsSync,readFileSync} from 'node:fs'
import assert from 'node:assert/strict'
process.env.TZ='Europe/Berlin'
const core=new URL('./core/index.html',import.meta.url),page=readFileSync(existsSync(core)?core:new URL('./homeassistant/index.html',import.meta.url),'utf8')
const block=page.split('// BEGIN buddy-quips')[1].split('// END buddy-quips')[0]
const {quips,facts,fitting,choose,code}=new Function(block+';return {quips:buddyQuips,facts:buddyFacts,fitting:buddyFitting,choose:buddyChoose,code:buddyCode}')()
const at=(y,mo,d,h,mi=0)=>new Date(y,mo-1,d,h,mi).getTime(),H=3600
const always=new Set(quips.filter(q=>q[1].length===0).flatMap(q=>q[2]));assert(always.size===100)
const say=s=>fitting(s).map(x=>x[1]),has=(s,t)=>say(s).some(x=>!always.has(x)&&x.includes(t))
const run=(now,o={})=>({state:'running',start:now/1000-H,seconds:H,progress:40,left:2*H,types:['PLA'],colors:1,opened:1,printer:'a',...o})
const base=(now,o={})=>({now,running:[],finished:[],printers:{total:1,online:1},prints:10,streak:2,streakStatus:'',medals:[],...o})
const done=(end,o={})=>({ok:true,start:end-H,end,seconds:H,grams:50,progress:100,printer:'a',...o})
const wed=(h,mi)=>at(2027,3,10,h,mi)

// The remark Christopher asked to remove stays away.
assert(!page.includes('unnötigen Scheiß'))
const texts=quips.flatMap(x=>x[2]);assert.equal(texts.length,922);assert.equal(new Set(texts.filter(t=>typeof t==='string').map(code)).size,texts.filter(t=>typeof t==='string').length)

// Going to bed only makes sense in the evening, with enough time left.
let now=wed(22);assert(has(base(now,{running:[run(now)]}),'Geh ruhig schlafen'))
assert(!has(base(now,{running:[run(now,{left:H})]}),'Geh ruhig schlafen'));assert(!has(base(now,{running:[run(now,{left:undefined})]}),'Geh ruhig schlafen'))
now=wed(14);assert(!has(base(now,{running:[run(now)]}),'Geh ruhig schlafen'))
now=wed(7);assert.equal(fitting(base(now,{running:[run(now,{start:wed(1)/1000,left:H})]})).filter(x=>x[1].includes('durchgearbeitet')).length,1)
// With several printers a remark must be true for all of them.
now=wed(14);const two=base(now,{printers:{total:2,online:2},running:[run(now,{types:['TPU'],progress:3}),run(now,{printer:'b'})]})
assert(!has(two,'TPU'));assert(!has(two,'erste Schicht'));assert(has(two,'Alle Drucker laufen'));assert(!has({...two,complete:false},'Alle Drucker laufen'))
// A paused print is not working.
const paused=base(now,{running:[run(now,{state:'paused'})]});assert(has(paused,'Pause.'));assert(!has(paused,'Ich schufte'));assert(!has(paused,'Kein Druck aktiv'))
// Unknown means: claim neither a running nor a missing print. Remarks that always fit make no claim about the printer.
for(let day=1;day<=31;day++)for(const h of [2,7,11,14,19,22])for(const month of [1,4,12]){
 const s=base(at(2027,month,Math.min(day,30),h),{running:null,printers:null,finished:[done(at(2027,month,Math.min(day,30),h)/1000-5*86400)]})
 for(const t of say(s).filter(t=>!always.has(t)&&!/STL läuft nicht|der Woche/.test(t)&&!t.startsWith('Mitten in der Woche')))assert(!/läuft|Kein Druck|Druckbett|So still|Seit Tagen|Funkstille|Alle Drucker|offline|schufte|Restzeit|Prozent|Wochenende und|Wochenende\. Du|hänge? hier|zu produzieren/.test(t),t)
 assert(say(s).length>=7)
}
// Results and medals have the floor to themselves, other printers wait.
now=wed(14);let s=base(now,{running:[run(now,{printer:'b'})],finished:[done(now/1000-60)]});assert(fitting(s).every(x=>x[2]));assert(has(s,'Erst abkühlen'))
s.medals=[now/1000-30];assert(!has(s,'abkühlen'));assert(say(s).some(t=>t.includes('Medaille')))
assert(has(base(now,{finished:[done(now/1000-60,{ok:false,progress:95}),done(now/1000-9000,{ok:false})]}),'Zwei hintereinander'))
assert(!has(base(now,{finished:[done(now/1000-60,{ok:false,progress:null})]}),'Gleich am Anfang'))
assert(has(base(now,{finished:[done(now/1000-5*H)]}),'Miete fällig'));assert(!has(base(now,{finished:[done(now/1000-5*H)],running:[run(now)]}),'Miete fällig'))
assert(has(base(wed(21),{streakStatus:'pending',finished:[done(wed(12)/1000-86400)]}),'Mitternacht kommt'));assert(!has(base(wed(17),{streakStatus:'pending'}),'seidenen'))
assert(has(base(at(2026,12,31,20)),'Raketen'));assert(!has(base(at(2026,12,31,12)),'Raketen'));assert(has(base(at(2027,1,1,12)),'Neues Jahr'))

// Numbers come from the data, and a remark that names one only appears when it is right.
const fails=n=>base(wed(14),{finished:Array.from({length:n},(_,k)=>done(wed(14)/1000-60-k*2*H,{ok:false}))})
assert(has(fails(2),'Zweimal daneben'));assert(!has(fails(3),'Zweimal')&&!has(fails(3),'Zwei '));assert(has(fails(3),'Drei in Folge'));assert(!has(fails(4),'Drei')&&has(fails(4),'mit Absicht'))
const wins=n=>base(wed(23),{finished:Array.from({length:n},(_,k)=>done(wed(23)/1000-60-k*2*H))})
assert(!has(wins(2),'Drucke heute'));assert(has(wins(4),'4 Drucke heute. Hast du eine Wette'))
assert(has(base(wed(14),{streak:41}),'41 Tage Druckserie.'));assert(!has(base(wed(14),{streak:41}),'Andere fasten'));assert(!has(base(wed(14),{streak:29}),'Druckserie. Blinzel'))
assert(has(base(wed(14),{running:[run(wed(14),{types:['PLA-CF']})]}),'geschmirgelt'));assert(!has(base(wed(14),{running:[run(wed(14),{types:['PLA-CF']})]}),'Popcorn'))
assert(has(base(wed(14),{printers:{total:3,online:2}}),'Einer fehlt beim Appell'));assert(!has(base(wed(14),{printers:{total:3,online:1}}),'Einer fehlt beim Appell'))

// Remarks never heard come first, then the ones heard longest ago. Nothing repeats within a week, then he keeps quiet unless asked.
let seed=7;const random=()=>(seed=seed*16807%2147483647)/2147483647
now=wed(14);s=base(now);const all=say(s),said=[]
const hour=Math.floor(now/36e5),seen=new Set()
for(let i=0;i<all.length;i++){const t=choose(s,said,random);assert(t&&!seen.has(t),t);seen.add(t);said.push([code(t),hour])}
assert.equal(seen.size,all.length);assert.equal(choose(s,said,random),'');assert(all.includes(choose(s,said,random,true)))
assert.equal(choose({...s,now:now+6*864e5},said,random),'');assert(choose({...s,now:now+7*864e5+36e5},said,random))
{const first=new Set(all.slice(0,5)),mixed=all.filter(t=>!first.has(t)).map(t=>[code(t),hour-400]);for(let i=0;i<40;i++)assert(first.has(choose(s,mixed,random)))
 assert.equal(choose(s,[[code(all[0]),hour-900],...all.slice(1).map(t=>[code(t),hour-400])],random),all[0])}
assert(quips.filter(q=>String(q[1]).includes("'1-1'")).flatMap(q=>q[2]).includes(choose(base(at(2027,1,1,12)),[],random)))
assert.equal(choose({...base(NaN),running:null},[],random)==='',false)

// On a festive day every text comes once, in turn with normal remarks, and never over a fresh result.
{const festive=['Fest A','Fest B','Fest C','Fest D'],heard=[],out=[];let t=at(2027,2,14,18)
 for(let i=0;i<12;i++,t+=18*6e4){const x=choose({...base(t),festive},heard,random);out.push(x);heard.push([code(x),Math.floor(t/36e5)])}
 assert.deepEqual(out.filter(x=>festive.includes(x)).sort(),festive);assert.deepEqual(out.slice(0,7).map(x=>festive.includes(x)),[true,false,true,false,true,false,true])
 assert(!festive.includes(choose({...base(t,{finished:[done(t/1000-60)]}),festive},[],random)));assert(!festive.includes(choose({...base(t,{medals:[t/1000-30]}),festive},[],random)))
 assert(festive.includes(choose({...base(at(2028,2,14,18)),festive},heard,random)))}

// Every situation can happen.
const reached=new Set(),pick=a=>a[Math.floor(random()*a.length)]
for(let i=0;i<60000;i++){
 const [mo,d]=pick([[3,8],[3,10],[3,12],[3,13],[3,14],[12,24],[12,31],[3,11],[1,1],[4,1]]),n=at(2027,mo,d,Math.floor(random()*24),Math.floor(random()*60)),many=pick([0,0,1,1,1,2,3])
 const running=Array.from({length:many},(_,k)=>{const seconds=pick([300,4000,30000]);return run(n,{seconds,start:n/1000-seconds,progress:pick([2,20,50,92,99]),left:pick([300,5000,30000,60000,90000]),types:pick([['PLA'],['PA6-CF'],['TPU'],['PETG'],['ABS']]),colors:pick([1,4]),opened:pick([1,3]),printer:'p'+k,state:pick(['running','running','running','paused'])})})
 const finished=Array.from({length:pick([0,1,2,2,3])},(_,k)=>done(n/1000-pick([60,1500,20000,5*86400,20*86400])-k*pick([2000,50000]),{ok:random()<.6,seconds:pick([600,50000]),grams:pick([3,60,300]),progress:pick([5,50,95]),printer:'p0'}))
 const x={now:n,running,finished,printers:{total:3,online:pick([0,2,3])},prints:pick([5,200,900]),streak:pick([2,9,35]),streakStatus:pick(['','pending']),medals:pick([[],[],[],[n/1000-60],[n/1000-60,n/1000-90]])},c=facts(x),every=f=>c.moving.length>0&&c.moving.every(f)
 quips.forEach((q,k)=>{if(q[1](c,every))reached.add(k)});assert(choose(x,[],random),JSON.stringify(x))
}
assert.deepEqual(quips.map((_,i)=>i).filter(i=>!reached.has(i)).map(i=>quips[i][2][0]),[])
console.log('buddy quips OK:',texts.length)
