import {GardenScore,PLANTS,SCORE} from './score.mjs';
import {GardenSound} from './sound.mjs';
import {PICTURES,flatScene} from './flat.mjs';
import {songbook} from './songbook.mjs';
import {watchGardenVisibility} from './lifecycle.mjs';

const by=id=>document.getElementById(id);
const game=new GardenScore(),sound=new GardenSound(),params=new URLSearchParams(location.search);
let garden=null,scheduled=[],mistake=false,playingFree=false,xrPossible=false;
const bridge=globalThis.EchoGardenHost;
const pref=(key,otherwise)=>{try{return localStorage.getItem(key)??otherwise;}catch{return otherwise;}};
const save=(key,value)=>{try{localStorage.setItem(key,value);}catch{/* Private browsing can still play the score. */}};
let checkpoint=0;
try {checkpoint=Number(bridge?.readStage?.()??pref('garden.stage.v1','0'))||0;}catch{/* Start a new score until storage is available. */}
checkpoint=Math.max(0,Math.min(SCORE.length,Math.floor(checkpoint)));
let keyboardInput=false,previousPhase='';
document.addEventListener('keydown',()=>{keyboardInput=true;},true);
document.addEventListener('pointerdown',()=>{keyboardInput=false;},true);
function markRound(complete) {
  checkpoint=complete;save('garden.stage.v1',String(complete));bridge?.saveStage?.(complete);
}
let quiet=params.has('quiet')?params.get('quiet')==='1':pref('garden.quiet',String(matchMedia('(prefers-reduced-motion: reduce)').matches))==='true';
sound.mute(params.has('muted')?params.get('muted')==='1':pref('garden.muted','false')==='true');
const keys=[],labels=[],pulses=[];
const book=songbook({bridge,play,changed:render});
if(params.get('play')==='free')game.free();
const cue=new Audio(new URL('./assets/select.ogg',import.meta.url));
cue.volume=.24;
function selectCue() {
  if(sound.muted || sound.interrupted || !visibility.available())return;
  cue.currentTime=0; void cue.play().catch(()=>{});
}
document.addEventListener('click',e=>{
  if(e.target.closest('#songbook button,#songbook summary'))selectCue();
});
const visibility=watchGardenVisibility(document,window,background);
function stopTimers(){scheduled.forEach(clearTimeout);scheduled=[];}
function later(fn,wait){scheduled.push(setTimeout(fn,wait));}
function play(id,level=.8) {
  if(!visibility.available()||sound.interrupted)return;
  sound.note(id,level);garden?.pulse(id);
  clearTimeout(pulses[id]);keys[id].classList.add('playing');labels[id].classList.add('playing');
  pulses[id]=setTimeout(()=>{keys[id].classList.remove('playing');labels[id].classList.remove('playing');},360);
}
function touch(id,explicit=true) {
  if(!visibility.available()||(!explicit&&sound.interrupted)||!['welcome','answer','free'].includes(game.phase))return;
  void sound.resumeByUser();
  if(game.phase==='welcome'){play(id,.65);by('announce').textContent=(id+1)+' '+PLANTS[id].name;return;}
  const result=game.touch(id);
  if(result==='ignore')return;
  mistake=result==='miss';play(id,mistake?.33:.83);
  if(result==='improvise'){
    if(playingFree){stopTimers();playingFree=false;}
    book.append(id);
  }
  if(result==='bloom'||result==='finish'){
    markRound(game.round+1);
    const phrase=game.phrase.notes;
    const notes=phrase.filter((_,i)=>i%2===0);
    later(()=>sound.chord(notes),250);notes.forEach((note,i)=>later(()=>garden?.pulse(note),250+i*105));
  }
  render();
}
PLANTS.forEach((p,i)=>{
  const b=document.createElement('button');b.className='key';b.dataset.note=i;b.title=(i+1)+' · '+p.shape;
  b.setAttribute('aria-label',(i+1)+' '+p.name+'，'+p.shape);
  b.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true">'+PICTURES[i]+'</svg><strong>'+p.name+'</strong><small>'+(i+1)+'</small>';
  b.addEventListener('click',()=>touch(i));by('keys').append(b);keys.push(b);
  const l=document.createElement('span');l.className='plant-label';l.innerHTML='<em>'+(i+1)+'</em>'+p.name;
  by('labels').append(l);labels.push(l);
});
function demo(){
  stopTimers();mistake=false;render();
  const p=game.phrase;
  p.notes.forEach((id,i)=>later(()=>{
    play(id,.75);const line='第 '+(i+1)+' 音 · '+(id+1)+' '+PLANTS[id].name;
    by('progress').textContent=line;by('announce').textContent=line;garden?.prompt('请听花开的顺序',line,{mute:sound.muted?'开声音':'静音',quiet:quiet?'恢复动态':'减弱动态',pause:['listen','answer','bloom','free'].includes(game.phase)?'暂停':'',exit:'回到窗口'});
  },690+i*p.beat));
  later(()=>{game.heard();render();},690+(p.notes.length-1)*p.beat+630);
}
function begin(round=0){if(!visibility.available())return;void sound.resumeByUser();stopTimers();game.start(round);markRound(game.round);demo();}
function explore(){if(!visibility.available())return;void sound.resumeByUser();stopTimers();mistake=false;book.reopen();playingFree=false;game.free();render();}
function act(action) {
  if(!visibility.available()&&action!=='exit')return;
  if (action !== 'mute') selectCue();
  if(action==='mute') {sound.mute(!sound.muted);save('garden.muted',String(sound.muted));void sound.unlock();render();return;}
  if(action==='exit'){void garden?.exit?.();return;}
  if(action==='quiet'){quiet=!quiet;save('garden.quiet',String(quiet));render();return;}
  if(action==='pause'){
    if(game.phase==='paused'){void sound.resumeByUser();game.resume();if(game.phase==='listen')demo();else render();}
    else{background();}
    return;
  }
  if(action==='secondary'){
    if(['welcome','finish'].includes(game.phase)){explore();return;}
    if(game.phase==='answer'||game.phase==='listen'){game.replay();demo();return;}
    if(game.phase==='paused'){explore();return;}
    if(['free','bloom'].includes(game.phase)){game.phase='welcome';stopTimers();render();}
    return;
  }
  if(action!=='main')return;
  if(game.phase==='free'){
    if(!book.notes.length||playingFree)return;
    void sound.unlock();const recorded=[...book.notes];stopTimers();playingFree=true;render();
    let when=180;
    recorded.forEach((note,i)=>{
      if(i)when+=note.gap;
      later(()=>play(note.id,.72),when);
    });
    later(()=>sound.chord(recorded.map(n=>n.id)),when+360);
    later(()=>{playingFree=false;render();},when+1050);
    return;
  }
  if(game.phase==='welcome'||game.phase==='finish'){begin(checkpoint<SCORE.length?checkpoint:0);return;}
  if(game.phase==='bloom'&&game.next()){demo();return;}
  if(game.phase==='paused'){act('pause');}
}
function render(){
  const phase=game.phase,p=game.phrase;
  const c={
    welcome:['九句空间小品','回声花园','听一段花开的声音，再按同样的顺序轻触它们。','入园',checkpoint?'已开 '+checkpoint+' / '+SCORE.length+' 句':'', checkpoint>0&&checkpoint<SCORE.length?'继续第 '+(checkpoint+1)+' 句':'开始合奏','自由演奏'],
    listen:[p.chapter,'听花开','记住亮起的花和顺序，每一株都有自己的形状。','正在示范','准备听音','示范中','重听本句'],
    answer:[p.chapter,'轮到你了',mistake?'前面的音已保留。继续刚才那一个，或重听本句。':'轻触花朵、演奏键，或按对应数字，重现刚才的乐句。',mistake?'再试这个音':'依次演奏',game.matches+' / '+p.notes.length+' 音','','重听本句'],
    bloom:[p.chapter,'它们和鸣了','这一句已经开花。准备好时，翻到下一句。','合鸣',p.notes.map(n=>n+1).join(' · '),'下一句','回到入口'],
    finish:['九句合奏','满园回声','九句小谱已开花。现在可以留下即兴演奏。','全曲完成','9 / 9 句','再奏一遍','自由演奏'],
    free:['即兴','自由演奏','你的小谱会自动保存。打开「我的花谱」可改音、换谱。','即兴谱',book.notes.map(n=>n.id+1).join(' · '),playingFree?'正在回奏':'回奏小谱','回到入口'],
    paused:['休息','花园已暂停','回到花园后，仍可继续刚才的乐句。','暂停','','继续演奏','自由演奏']
  }[phase];
  by('season').textContent=(['listen','answer','bloom'].includes(phase)?(game.round+1)+' / '+SCORE.length+'　':'')+c[0];
  by('title').textContent=c[1];by('detail').textContent=c[2];by('status').textContent=c[3];by('progress').textContent=c[4];
  for(const [key,id] of [[5,'main-action'],[6,'secondary']]){const b=by(id);b.hidden=!c[key];b.textContent=c[key];}
  const main=by('main-action');
  main.disabled=phase==='listen'||(phase==='free'&&!book.notes.length);
  // A keyboard player's focus stays on replay while the current interpretation finishes.
  main.setAttribute('aria-disabled',String(main.disabled||(phase==='free'&&playingFree)));
  by('pause').hidden=!['listen','answer','bloom','free'].includes(phase);
  by('mute').textContent=sound.muted?'已静音':'声音开启';by('mute').setAttribute('aria-pressed',String(sound.muted));
  by('quiet').setAttribute('aria-pressed',String(quiet));document.body.classList.toggle('quiet',quiet);document.body.dataset.phase=phase;
  by('instruction').textContent=phase==='welcome'?'注视一株花或下方琴键，捏合演奏。':phase==='free'?'注视琴键并捏合来写谱，点「我的花谱」可改音。':'注视花朵并捏合回奏，或用数字键 1–6。';
  const count=['welcome','free','finish'].includes(phase)?6:p.pool;
  keys.forEach((k,i)=>{k.disabled=i>=count;k.classList.toggle('unavailable',i>=count);labels[i].classList.toggle('inactive',i>=count);});
  if(previousPhase!==phase&&keyboardInput){
    if(['bloom','finish','paused'].includes(phase))by('main-action').focus({preventScroll:false});
    if(phase==='listen')by('status').focus({preventScroll:false});
    if(phase==='answer')keys[0].focus({preventScroll:false});
  }
  previousPhase=phase;
  book.render(phase==='free');
  garden?.count(count);garden?.quiet(quiet);garden?.prompt(c[1],c[4]||c[2],{main:main.getAttribute('aria-disabled')==='true'?'':c[5],secondary:c[6],mute:sound.muted?'开声音':'静音',quiet:quiet?'恢复动态':'减弱动态',pause:['listen','answer','bloom','free'].includes(game.phase)?'暂停':'',exit:'回到窗口'});
}
for(const [id,action] of [['main-action','main'],['secondary','secondary'],['mute','mute'],['quiet','quiet'],['pause','pause']])by(id).addEventListener('click',()=>act(action));
function background(){
  // Even the final harmony or a welcome-screen preview can have voices scheduled past an interruption.
  cue.pause(); sound.interrupt();stopTimers();playingFree=false;game.pause();
  pulses.forEach((timer,id)=>{clearTimeout(timer);keys[id].classList.remove('playing');labels[id].classList.remove('playing');});
  garden?.stopPulses?.();render();
}
document.addEventListener('keydown',e=>{
  if(e.altKey||e.ctrlKey||e.metaKey||e.repeat||e.target?.matches('input,textarea,[contenteditable=true]'))return;
  if(/^[1-6]$/.test(e.key)){e.preventDefault();touch(Number(e.key)-1);}
  else if(e.key.toLowerCase()==='m'){e.preventDefault();act('mute');}
  else if(e.key.toLowerCase()==='r'&&['listen','answer'].includes(game.phase)){e.preventDefault();act('secondary');}
  else if(e.key==='Escape'&&['listen','answer','bloom','free','paused'].includes(game.phase)){e.preventDefault();act('pause');}
});
function installFlat(){
  by('garden').style.display='none';garden=flatScene(by('flat-art'),labels,touch);by('xr').hidden=true;
  document.body.dataset.renderer='illustrated';render();
}
try{
  const {createScene}=await import('./scene.mjs');
  garden=createScene({canvas:by('garden'),labels,onNote:touch,onAction:act,
    onSession:session=>visibility.watch(session),hasFocus:visibility.available,onPose:(p,d,u)=>sound.pose(p,d,u), onContextLost:installFlat,
    onXR:v=>{if(v&&visibility.available()&&!sound.interrupted&&game.phase==='welcome')params.get('play')==='free'?explore():begin(Number(params.get('stage')||0));}});
  document.body.dataset.renderer='webgl';
  if(navigator.xr)try{xrPossible=await navigator.xr.isSessionSupported('immersive-vr');}catch{/* Window mode remains playable without WebXR. */}
  by('xr').hidden=!bridge&&!xrPossible;
}catch{installFlat();}
by('xr').addEventListener('click',async()=>{
  void sound.unlock();
  if(bridge&&!xrPossible){bridge.openXR(sound.muted,game.phase==='free',game.phase==='welcome'?Math.min(checkpoint,SCORE.length-1):game.round,quiet,book.code());return;}
  try{await garden.enter();}catch{by('instruction').textContent='头显尚未进入沉浸模式。可重试或在窗口继续演奏。';}
});
if(params.get('spatial')==='1')by('instruction').textContent='点击「进入头显」，注视花朵并捏合演奏。';
render();
if(params.get('spatial')==='1'&&xrPossible)by('instruction').textContent='点击「进入头显」，注视花朵并捏合演奏。';
