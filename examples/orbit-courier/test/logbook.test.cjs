const {test}=require('node:test');
const assert=require('node:assert/strict');
const F=require('../web/flight.js');
const L=require('../web/logbook.js');

function memory(values={}) {
  const data=new Map(Object.entries(values));
  return {getItem:k=>data.get(k)??null,setItem:(k,v)=>data.set(k,String(v))};
}
function play(book,index,aim) {
  const route=F.routes[index],ship=F.start(route,aim),attempt=book.begin(index,aim);
  const points=[{x:ship.x,y:ship.y,tick:0}];
  while(ship.state==='flight'){
    F.advance(route,ship);
    if(ship.tick%5===0||ship.state!=='flight')points.push({x:ship.x,y:ship.y,tick:ship.tick});
  }
  const run=book.finish(index,attempt,aim,ship.state,ship.tick,points);
  assert.ok(run);
  return {run,points,ship};
}
test('old completion flags migrate without fabricated times or attempts',()=>{
  const book=L.open(memory({'orbit-courier.completed.v1':'[0,0,"1",-1,2,5,null]'}));
  assert.deepEqual(book.state.charts.map(c=>[c.done,c.attempts,c.runs.length]),[[true,0,0],[false,0,0],[true,0,0]]);
});
test('an unlaunched draft restores separately from started and completed flights',()=>{
  const store=memory(),a=L.open(store);
  a.remember(1,{angle:-15,speed:112});a.save();
  const b=L.open(store);assert.equal(b.state.current,1);
  assert.deepEqual(b.state.charts[1].draft,{angle:-15,speed:112});assert.equal(b.state.charts[1].attempts,0);
  b.begin(1,{angle:-13,speed:111});const c=L.open(store);
  assert.equal(c.state.charts[1].attempts,1);assert.equal(c.state.charts[1].runs.length,0);
});
test('reopened archive contains the sampled real trip at eighth-unit precision',()=>{
  const store=memory(),b=L.open(store);
  const samples=play(b,2,{angle:-6,speed:110});
  const reloaded=L.open(store),run=reloaded.state.charts[2].runs[0],trail=L.decode(run);
  assert.equal(run.id,samples.run.id);assert.equal(run.tick,743);assert.equal(run.outcome,'docked');
  assert.equal(run.attempt,1);assert.equal(trail.length,samples.points.length);assert.equal(reloaded.best(2).id,run.id);
  for(const [i,p] of samples.points.entries()){
    assert.equal(trail[i].tick,p.tick);assert.ok(Math.abs(trail[i].x-p.x)<=1/16);assert.ok(Math.abs(trail[i].y-p.y)<=1/16);
  }
});
test('each route retains three recent receipts plus an older fastest signed flight',()=>{
  const store=memory(),b=L.open(store);
  for(const [i,speed] of [160,111,110].entries()){
    const {run:best}=play(b,i,{angle:[-28,-13,-6][i],speed});
    for(let n=0;n<9;n++)play(b,i,{angle:180,speed:78+n});
    const chart=L.open(store).state.charts[i];assert.equal(chart.attempts,10);
    assert.equal(chart.runs.length,4);assert.equal(chart.runs[3].id,best.id);
    assert.deepEqual(chart.runs.slice(0,3).map(r=>r.attempt),[10,9,8]);
  }
  assert.ok(store.getItem(L.key).length<=L.maxBytes);
});
test('nine full twelve-second traces and three wins fit the offline storage ceiling',()=>{
  const store=memory(),book=L.open(store);
  for(const [i,start] of [-59,-57,-83].entries()){
    play(book,i,{angle:[-28,-13,-6][i],speed:[160,111,110][i]});
    for(let j=0;j<3;j++)assert.equal(play(book,i,{angle:start+j,speed:55}).run.tick,1440);
  }
  const data=store.getItem(L.key);
  assert.ok(data.length<=L.maxBytes);assert.equal(L.open(store).state.charts.flatMap(c=>c.runs).length,12);
});
test('a faster true delivery replaces the benchmark; a later miss cannot replace it',()=>{
  const b=L.open(memory());
  const original=play(b,0,{angle:-28,speed:159}).run;
  const faster=play(b,0,{angle:-28,speed:160}).run;
  play(b,0,{angle:180,speed:100});assert.ok(faster.tick<original.tick);assert.equal(b.best(0).id,faster.id);
});
test('bad envelopes, oversized strings and bad samples do not prevent starting another flight',()=>{
  for(const payload of ['{',JSON.stringify({version:2,charts:{}}),'x'.repeat(L.maxBytes+1)]){
    const b=L.open(memory({[L.key]:payload,'orbit-courier.completed.v1':'[1]'}));
    assert.equal(b.state.charts[1].done,true);assert.equal(play(b,0,{angle:-28,speed:160}).run.tick,573);
  }
  const store=memory(),valid=L.open(store);play(valid,0,{angle:-28,speed:160});play(valid,2,{angle:-6,speed:110});
  const raw=JSON.parse(store.getItem(L.key));raw.charts[0].runs[0].trail='!'.repeat(raw.charts[0].runs[0].trail.length);
  raw.charts[0].draft={angle:100000,speed:500};store.setItem(L.key,JSON.stringify(raw));
  const repaired=L.open(store);assert.equal(repaired.state.charts[0].runs.length,0);assert.equal(repaired.best(2).tick,743);
  assert.equal(play(repaired,0,{angle:-28,speed:160}).run.tick,573);
});
test('blocked storage or a quota failure still permits a complete in-memory game',()=>{
  for(const store of [null,{getItem(){throw Error('denied')},setItem(){throw Error('quota')}}]){
    const b=L.open(store);assert.equal(play(b,0,{angle:-28,speed:160}).run.tick,573);
    assert.equal(b.writable,false);assert.equal(b.state.charts[0].attempts,1);assert.equal(b.best(0).tick,573);
  }
});
test('independent already-open ledgers merge receipts from different tabs',()=>{
  const store=memory(),a=L.open(store),b=L.open(store);
  play(a,0,{angle:-28,speed:160});play(b,2,{angle:-6,speed:110});
  a.remember(1,{angle:-15,speed:112});a.save();
  const final=L.open(store);assert.equal(final.best(0).tick,573);assert.equal(final.best(2).tick,743);
  assert.deepEqual(final.state.charts[1].draft,{angle:-15,speed:112});
});
test('cross-host parameters accept one complete bounded integer triple',()=>{
  assert.deepEqual(L.launchParams('?route=2&angle=-6&speed=110&xr=1'),{explicit:true,index:2,aim:{angle:-6,speed:110}});
  for(const text of ['?route=2&angle=-6','?route=2&speed=110','?route=2&angle=-6.5&speed=110','?route=9&angle=-6&speed=110','?angle=-6&speed=110','?route=2&angle=-6&speed=99&speed=110','?route=2&angle=-181&speed=110','?route=2&angle=-6&speed=54'])assert.equal(L.launchParams(text).aim,null);
  assert.equal(L.launchParams('?xr=1').explicit,false);
});
test('a friend code is portable, checks actual reachability and never creates a local score',()=>{
  const store=memory(),source=L.open(memory()),run=play(source,2,{angle:-6,speed:110}).run;
  const code=L.challengeCode(2,run);assert.equal(code,'OC1.3.-6.110.743.J4');
  assert.equal(L.parseChallenge(code.toLowerCase()).tick,743);assert.equal(L.parseChallenge(code.replace('743','572')),null);
  assert.equal(L.challengeCode(1,{...run,outcome:'lost'}),'');assert.equal(L.parseChallenge('a'.repeat(100)),null);
  const recipient=L.open(store);recipient.setChallenge(code);
  const resumed=L.open(store);assert.equal(resumed.state.challenge,code);
  assert.equal(resumed.best(2),null);assert.equal(resumed.state.charts[2].attempts,0);assert.equal(resumed.state.charts[2].done,false);
  resumed.setChallenge('');assert.equal(L.open(store).state.challenge,'');
});

test('a shared flight reconstructs the sender’s path through the moving station without awarding a local delivery',()=>{
  const sender=L.open(memory()),recipient=L.open(memory());
  const {run,points}=play(sender,2,{angle:-6,speed:110});
  const code=L.challengeCode(2,run);
  const link=L.shareLink('https://orbit.example.org/play/?route=0#other',code);
  assert.equal(link,'https://orbit.example.org/play/#challenge='+code);
  for(const value of [code,link]){
    const friend=L.sharedChallenge(value);
    assert.deepEqual(friend.points,points);
    assert.equal(friend.tick,743);
    assert.equal(recipient.state.charts[2].attempts,0);
    assert.equal(recipient.best(2),null);
  }
  for(const value of [link+'&challenge='+code,link.replace('743','744'),'javascript:x#challenge='+code,'x'.repeat(2049)]){
    assert.equal(L.sharedChallenge(value),null);
  }
  const withUser = new URL('https://example.org/private');
  withUser.username = 'reader';
  for(const address of ['file:///demo/index.html','http://localhost:9000/','https://test.localhost/','https://192.0.2.1/',withUser.href]){
    assert.equal(L.shareLink(address,code),'');
  }
});
