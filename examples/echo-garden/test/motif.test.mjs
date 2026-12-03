import {test} from 'node:test';
import assert from 'node:assert/strict';
import {appendNote,decodeMotif,encodeMotif} from '../web/motif.mjs';
test('short codes keep pitch and 50 ms timing across save and import',()=>{
  let notes=[];
  for(const [n,d] of [[1,0],[0,340],[2,850],[5,989]])notes=appendNote(notes,n,d);
  assert.deepEqual(decodeMotif(encodeMotif(notes)),notes);
  assert.deepEqual(notes.map(n=>n.gap),[0,350,850,1000]);
  assert.deepEqual(decodeMotif('花谱： ＥＧ１－２１３－７Ｈ').map(n=>n.id),[1,0,2]);
});
test('numeric shorthand is playable; malformed, truncated, and overlong codes never replace a song',()=>{
  assert.deepEqual(decodeMotif(' ２１３ ').map(n=>n.gap),[0,450,450]);
  for(const bad of ['','EG1-127','EG1-21','EG1-21-0','EG1-21-Z','123456123','<code>',null])assert.equal(decodeMotif(bad),null);
});
test('rolling past eight notes removes the gap belonging to the discarded first note',()=>{
  let notes=[];for(let i=0;i<10;i++)notes=appendNote(notes,i%6,200+i*20);
  assert.equal(notes.length,8);assert.equal(notes[0].gap,0);assert.deepEqual(decodeMotif(encodeMotif(notes)),notes);
});
