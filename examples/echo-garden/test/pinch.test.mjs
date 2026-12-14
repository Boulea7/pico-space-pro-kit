import {test} from 'node:test';
import assert from 'node:assert/strict';
import {gardenPinch} from '../web/pinch.mjs';

function garden(mode='transient-pointer') {
  const session=new EventTarget(), source={targetRayMode:mode}, first={object:'lily'}, second={object:'bell'};
  const played=[], hover=[]; let visible=true;
  const pinch=gardenPinch({available:()=>visible, pick:(frame,s)=>frame.get(s), activate:h=>played.push(h.object),hover:h=>hover.push(h?.object)});
  pinch.bind(session);
  const frame=(value)=>new Map([[source,value]]);
  const send=(type,value,extra={})=>session.dispatchEvent(Object.assign(new Event(type),{frame:frame(value),inputSource:source,...extra}));
  return {source,first,second,played,hover,pinch,frame,send,cover(){visible=false;send('visibilitychange');}};
}
test('a transient gaze pinch plays the note at onset exactly once',()=>{
  const g=garden();g.send('selectstart',g.first);g.pinch.update(g.frame(null),[g.source],true);g.send('select',null);g.send('selectend');g.send('select',g.second);
  assert.deepEqual(g.played,['lily']);
});
test('the controller must release over the same flower',()=>{
  const g=garden('tracked-pointer');g.send('selectstart',g.first);g.send('select',g.second);
  g.send('selectstart',g.first);g.send('select',g.first);assert.deepEqual(g.played,['lily']);
});
test('cancelled, disconnected, obscured and untracked pinches stay silent',()=>{
  for (const stop of [g=>g.send('selectend'),g=>g.send('inputsourceschange',null,{removed:[g.source]}),g=>g.cover(),g=>g.pinch.update(g.frame(null),[g.source],false)]) {
    const g=garden();g.send('selectstart',g.first);stop(g);g.send('select',g.first);assert.deepEqual(g.played,[]);
  }
});
test('a gaze source wins hover when a controller is also present',()=>{
  const g=garden('gaze'),left={targetRayMode:'tracked-pointer'};
  g.pinch.update(new Map([[left,g.second],[g.source,g.first]]),[left,g.source],true);
  assert.deepEqual(g.hover,['lily']);
});
