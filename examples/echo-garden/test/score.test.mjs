import {test} from 'node:test';
import assert from 'node:assert/strict';
import {GardenScore,PLANTS,SCORE} from '../web/score.mjs';

test('one fixed score opens three plants, then six and ends in harmony',()=>{
  const g=new GardenScore();g.start();assert.equal(g.phrase.pool,3);
  let total=0;
  for(const [i,phrase] of SCORE.entries()){
    assert.equal(g.round,i); assert.equal(g.touch(0),'ignore');g.heard();
    assert(phrase.notes.every(n=>n>=0&&n<phrase.pool));
    phrase.notes.forEach((id,j)=>{
      total++;const hit=g.touch(id);
      assert.equal(hit,j<phrase.notes.length-1?'note':i===8?'finish':'bloom');
    });
    if(i<8)assert.equal(g.next(),true);
  }
  assert.equal(g.phase,'finish');assert.equal(g.next(),false);assert.equal(g.phrase.pool,6);assert.equal(total,42);
});
test('wrong pitch keeps the prior correct prefix; replay resets only that phrase',()=>{
  const g=new GardenScore();g.start();g.heard();g.touch(1);assert.equal(g.touch(2),'miss');
  assert.equal(g.matches,1);assert.equal(g.touch(4),'ignore');assert.equal(g.missing,1);
  g.pause();assert.equal(g.touch(0),'ignore');g.resume();assert.equal(g.touch(0),'note');
  g.replay();assert.equal(g.matches,0);assert.equal(g.phase,'listen');
});
test('backgrounding a demonstration restarts it, while free play resumes',()=>{
  const g=new GardenScore();g.start(3);g.pause();g.resume();assert.equal(g.phase,'listen');assert.equal(g.round,3);
  g.free();assert.equal(g.touch(5),'improvise');g.pause();g.resume();assert.equal(g.phase,'free');
});
test('every instrument is distinguishable by shape, position and voice',()=>{
  for(const key of ['name','shape','voice','note','pos'])assert.equal(new Set(PLANTS.map(p=>String(p[key]))).size,6);
});
