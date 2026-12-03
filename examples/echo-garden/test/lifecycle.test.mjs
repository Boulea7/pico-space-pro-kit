import {test} from 'node:test';
import assert from 'node:assert/strict';
import {watchGardenVisibility} from '../web/lifecycle.mjs';
import {GardenSound} from '../web/sound.mjs';

function session(initial='visible') {
  const target=new EventTarget();target.visibilityState=initial;
  target.show=value=>{target.visibilityState=value;target.dispatchEvent(new Event('visibilitychange'));};
  return target;
}

test('the compositor, page and host independently revoke play, with no automatic resume',()=>{
  const page=new EventTarget(),host=new EventTarget(),stops=[];
  page.hidden=false;
  const lifecycle=watchGardenVisibility(page,host,()=>stops.push('pause')),one=session(),two=session('visible-blurred');
  lifecycle.watch(one);
  one.show('visible-blurred');assert.equal(lifecycle.available(),false);
  one.show('visible');assert.deepEqual(stops,['pause']);
  page.hidden=true;page.dispatchEvent(new Event('visibilitychange'));assert.equal(lifecycle.available(),false);
  one.show('visible');assert.equal(lifecycle.available(),false);
  page.hidden=false;page.dispatchEvent(new Event('visibilitychange'));
  host.dispatchEvent(new Event('garden-background'));assert.equal(lifecycle.available(),false);
  one.show('visible');assert.equal(lifecycle.available(),false);
  host.dispatchEvent(new Event('garden-foreground'));
  one.dispatchEvent(new Event('end'));assert.equal(lifecycle.available(),true);
  const endedCount=stops.length;one.show('hidden');assert.equal(stops.length,endedCount);
  lifecycle.watch(two);assert.equal(lifecycle.available(),false);
  two.show('hidden');two.show('visible');assert.equal(lifecycle.available(),true);
  host.dispatchEvent(new Event('pagehide'));assert.equal(lifecycle.available(),false);
  host.dispatchEvent(new Event('pageshow'));assert.equal(lifecycle.available(),true);
});

test('interruption silences active and future-scheduled partials without changing the mute setting',async()=>{
  const voices=[],levels=[];
  const gain=()=>({value:0,cancelScheduledValues(){},setValueAtTime(v){levels.push(v);},setTargetAtTime(v){levels.push(v);},exponentialRampToValueAtTime(){}});
  const context={state:'running',currentTime:2,destination:{},
    createGain(){return {gain:gain(),connect(){},disconnect(){}};},
    createPanner(){return {connect(){},setPosition(){}};},
    createOscillator(){const v={frequency:{},stops:[],connect(){},disconnect(){this.detached=true;},start(at){this.at=at;},stop(at){this.stops.push(at);}};voices.push(v);return v;},
    async resume(){this.state='running';},async suspend(){this.state='suspended';},
  };
  const previous=globalThis.AudioContext;
  globalThis.AudioContext=class {constructor(){return context;}};
  try {
    const sound=new GardenSound();await sound.unlock();sound.chord([0,1,2]);
    assert.equal(voices.length,9);assert(voices.some(v=>v.at>context.currentTime));
    sound.interrupt();assert.equal(sound.muted,false);assert.equal(sound.interrupted,true);assert.equal(levels.at(-1),0);
    assert(voices.every(v=>v.detached&&v.stops.at(-1)===2));assert.equal(sound.voices.size,0);
    await sound.unlock();sound.note(1);assert.equal(voices.length,9);assert.equal(context.state,'suspended');
    sound.mute(true);await sound.resumeByUser();sound.note(1);assert.equal(voices.length,9);
    sound.mute(false);sound.note(1);assert.equal(voices.length,12);
  }finally{if(previous)globalThis.AudioContext=previous;else delete globalThis.AudioContext;}
});
