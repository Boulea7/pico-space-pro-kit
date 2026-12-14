(function () {
  'use strict';
  const F = window.OrbitFlight, A = window.OrbitArt;
  const $ = id => document.getElementById(id);
  const canvas = $('board'), ctx = canvas.getContext('2d', {alpha: false});
  const {width: W, height: H, step} = F;
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)');
  const captions = {ready:'等待投递',flight:'邮船在途',paused:'已暂停',docked:'邮件已签收',impact:'邮船碰撞',lost:'与收件站错过',replay:'航迹回放'};
  const placeNames = {selene:'月华',nix:'冰轮',ember:'余烬',lyra:'天琴',mira:'刍蒿',io:'金乌'};
  let storage;
  try { storage=window.localStorage; } catch { /* Browsers can disallow persistent storage. */ }
  const archive=window.OrbitLogbook, book=archive.open(storage);
  const completed=()=>book.state.charts.flatMap((chart,i)=>chart.done?[i]:[]);
  let friend=archive.parseChallenge(book.state.challenge);
  const target=()=>friend?.index===current?friend:null;
  const hydrate=run=>run?{...run,points:archive.decode(run)}:null;
  const previous=book.state.charts.map(chart=>hydrate(chart.runs[0]));
  const seconds=tick=>(tick*step).toFixed(2);
  function compareFriend(tick,goal){
    const gap=tick-goal;
    if(gap===0)return '已追平好友目标。';
    return gap<0?'比好友目标快 '+seconds(-gap)+' 秒。':'距好友目标还差 '+seconds(gap)+' 秒。';
  }
  const resultName={docked:'签收',impact:'碰撞',lost:'错过'};
  let current=0,route,aim,forecast,phase='ready',shot,activeTrace,replayRecord,replayTick=0;
  let compare=null,selectedRun='',activeAttempt=0,recordDelta=null,continuing=false,draftTimer=null,saveWarning=false;
  let pausedPhase = '', accumulator = 0, lastFrame = null, lastPaint = -1, drag = null, xr = false, xrCursor = null;
  let sound = false, audio = null, viewTime = 0;
  const clamp = (x,l,h) => Math.max(l,Math.min(h,x));
  const selectCue = new Audio(new URL('assets/select.ogg', document.currentScript.src));
  selectCue.volume = .3;
  function playSelection() {
    if (!sound || document.hidden) return;
    selectCue.currentTime = 0;
    void selectCue.play().catch(() => {});
  }
  document.addEventListener('click', event => {
    if (event.target.closest('button:not(#sound), summary')) playSelection();
  });
  function chime(frequencies) {
    if (!sound || !audio || audio.state !== 'running') return;
    const at = audio.currentTime;
    frequencies.forEach((f,i) => {
      const osc = audio.createOscillator(), gain = audio.createGain();
      const t = at + i*.11;
      osc.type = 'sine'; osc.frequency.value = f;
      gain.gain.setValueAtTime(.0001,t); gain.gain.exponentialRampToValueAtTime(.055,t+.012);
      gain.gain.exponentialRampToValueAtTime(.0001,t+.28);
      osc.connect(gain); gain.connect(audio.destination); osc.start(t); osc.stop(t+.3);
    });
  }
  $('sound').addEventListener('click', async () => {
    if (sound) sound = false;
    else {
      try {
        const Audio = window.AudioContext || window.webkitAudioContext;
        if (!Audio) throw Error();
        audio ||= new Audio(); await audio.resume(); sound = true; chime([490]);
      } catch { showNotice('此设备暂时无法播放提示音。'); }
    }
    $('sound').setAttribute('aria-pressed', String(sound)); $('sound-label').textContent = sound ? '音效开' : '音效关';
  });
  function showNotice(message) {
    $('notice').textContent = message; $('notice').hidden = !message;
  }
  function put(id,value) {
    const node=$(id);if(node.textContent!==value)node.textContent=value;
  }
  function storageStatus() {
    if(!book.writable&&!saveWarning){saveWarning=true;showNotice('此窗口暂时无法保存投递记录。本次仍可飞行和回放。');}
  }
  function flushDraft() {
    if(draftTimer===null)return;
    clearTimeout(draftTimer);draftTimer=null;book.save();storageStatus();
  }
  function rememberAim() {
    book.remember(current,aim);clearTimeout(draftTimer);draftTimer=setTimeout(flushDraft,180);
  }
  function choose(index,resetAim=true,seed=null,returnVisit=false) {
    if(index<0||index>=F.routes.length)return;
    flushDraft();current=index;route=F.routes[index];
    const chart=book.state.charts[index];
    if(resetAim)aim={...(seed||chart.draft)};
    previous[index]=hydrate(chart.runs[0]);compare=resetAim?(hydrate(book.best(index))||previous[index]):previous[index];selectedRun=chart.runs[0]?.id||'';
    continuing=returnVisit||chart.attempts>0||chart.editedAt>0||chart.done;
    phase='ready';shot=null;activeTrace=[];replayRecord=null;drag=null;accumulator=0;recordDelta=null;
    forecast=F.predict(route,aim);rememberAim();sync();
  }
  function restoreDrag() {
    if(!drag)return;
    aim=drag.old;drag=null;forecast=F.predict(route,aim);sync();
  }
  function setAim(a,save=true) {
    if(phase!=='ready')return;
    const next={angle:clamp(Math.round(a.angle),-180,180),speed:clamp(Math.round(a.speed),55,240)};
    if(aim.angle===next.angle&&aim.speed===next.speed)return;
    aim=next;forecast=F.predict(route,aim);if(save)rememberAim();sync();
  }
  function startDrag(point) {
    if (phase !== 'ready' || !point || drag) return false;
    drag = {start:point, old:{...aim}, moved:false}; return true;
  }
  function moveDrag(point) {
    if (!drag || !point || phase !== 'ready') return;
    const dx = point.x-drag.start.x, dy = point.y-drag.start.y;
    if (Math.hypot(dx,dy) < 9) return;
    drag.moved = true; setAim(F.aimFromPull(dx,dy),false);
  }
  function endDrag(point) {
    if (!drag) return;
    if (!point) { restoreDrag(); return; }
    moveDrag(point); const fire = drag.moved; drag = null;
    if (fire) launch();
  }
  function launch() {
    if (phase !== 'ready') return;
    drag = null; shot = F.start(route,aim); activeTrace = [{x:shot.x,y:shot.y,tick:0}]; phase = 'flight';
    flushDraft();activeAttempt=book.begin(current,aim);storageStatus();accumulator=0;lastFrame=null;chime([330,465]);sync();
  }
  function finishFlight() {
    phase=shot.state;
    const oldBest=book.best(current);
    recordDelta=oldBest?shot.tick-oldBest.tick:null;
    const saved=book.finish(current,activeAttempt,aim,phase,shot.tick,activeTrace);
    previous[current]=saved?{...saved,points:activeTrace.slice()}:{points:activeTrace.slice(),outcome:phase,tick:shot.tick,attempt:activeAttempt,aim:{...aim}};
    selectedRun=saved?.id||'';storageStatus();
    chime(phase==='docked'?[523.25,659.25,783.99]:[245,196]);sync();
  }
  function replay(record=previous[current]) {
    if(!record||phase==='flight')return;
    if(phase==='ready')flushDraft();
    replayRecord=record;replayTick=0;accumulator=0;lastFrame=null;phase='replay';sync();
  }
  function selectedHistory() {
    return book.state.charts[current].runs.find(r=>r.id===selectedRun)||book.state.charts[current].runs[0];
  }
  function useHistory() {
    const chosen=selectedHistory();if(!chosen||phase==='flight')return;
    const record=hydrate(chosen);
    choose(current,true,record.aim,true);compare=record;selectedRun=chosen.id;sync();
    $('logbook').open=false;$('primary').focus({preventScroll:true});
  }
  function suspend() {
    restoreDrag();
    if (phase !== 'flight' && phase !== 'replay') return;
    pausedPhase = phase; phase = 'paused'; lastFrame = null; accumulator = 0; sync();
  }
  function resume() { if (phase === 'paused') { phase = pausedPhase; lastFrame = null; accumulator = 0; sync(); } }
  function primary() {
    if (phase === 'ready') launch();
    else if (phase === 'flight' || phase === 'replay') suspend();
    else if (phase === 'paused') resume();
    else if(phase==='docked'){const next=target()?null:nextRoute();choose(next===null?current:next,next!==null);}
    else choose(current,false);
  }
  function secondary() {
    if (phase === 'flight' || phase === 'paused' || phase === 'replay') { choose(current,false); return; }
    if (phase !== 'ready') replay();
    else if (target()) replay(target());
    else if (previous[current]) replay();
  }
  function spatialReplay(){
    if(phase==='flight')return null;
    return (phase==='ready'&&target())||previous[current];
  }
  function spatialControls() {
    const controls = [
      { id: 'reset', label: '重置', x: 35, y: 522, w: 137 },
      { id: 'primary', label: $('primary').textContent, x: 425, y: 522, w: 200 },
      { id: 'route', label: '换邮路', x: 650, y: 522, w: 145 },
      { id: 'exit', label: '窗口与记录', x: 844, y: 522, w: 156 },
    ];
    if (spatialReplay()) controls.push({ id: 'replay', label: '回放', x: 190, y: 522, w: 150 });
    if (phase === 'ready') {
      for (const [i, [id, label]] of [
        ['angleDown', '航向 −1°'], ['angleUp', '航向 +1°'],
        ['speedDown', '推力 −1'], ['speedUp', '推力 +1'],
      ].entries()) controls.push({ id, label, x: 394 + i * 154, y: 16, w: 142 });
    }
    return controls;
  }
  function spatialControl(point) {
    if (!point) return null;
    return spatialControls().find(({x, y, w}) =>
      point.x >= x && point.x <= x + w && point.y >= y && point.y <= y + 64)?.id ?? null;
  }
  function nextRoute() {
    for(let n=1;n<F.routes.length;n++) {
      const i=(current+n)%F.routes.length;if(!book.state.charts[i].done)return i;
    }
    return null;
  }
  function updateHistory() {
    const chart=book.state.charts[current],record=book.best(current);
    const available=chart.runs.length>0,locked=phase==='flight'||phase==='paused'||phase==='replay';
    $('logbook').hidden=locked;$('saved-runs').hidden=!available;$('load-challenge').hidden=locked;
    $('leave-challenge').hidden=!target()||locked;
    put('log-title',available?'投递记录与挑战':'输入好友挑战码');
    put('best-line',record?'最快 '+seconds(record.tick)+' 秒':available?chart.runs.length+' 趟':'');
    if(!available)return;
    const selector=$('history-choice'),signature=chart.runs.map(r=>r.id).join('/');
    if(selector.dataset.runs!==signature){
      selector.replaceChildren(...chart.runs.map((run,i)=>{
        const option=document.createElement('option');option.value=run.id;
        option.textContent=(i===0?'最近 · ':'')+'第 '+run.attempt+' 次 · '+resultName[run.outcome]+' '+seconds(run.tick)+' 秒'+(run.id===record?.id?' · 最快':'');
        return option;
      }));selector.dataset.runs=signature;
    }
    const chosen=selectedHistory();selectedRun=chosen.id;selector.value=chosen.id;
    put('record-note','航向 '+chosen.aim.angle+'°  ·  推力 '+chosen.aim.speed);
    const share=archive.challengeCode(current,chosen);$('outgoing').hidden=!share||locked;$('out-code').value=share;
    $('copy-link').hidden=!share||!archive.shareLink(location.href,share);
    selector.disabled=$('replay-record').disabled=$('use-record').disabled=locked;
  }
  function sync() {
    const chart=book.state.charts[current],record=book.best(current),latest=previous[current];
    put('chart-name',route.name[0]);put('chart-sub',route.name[1]);put('chart-code','L0'+(current+1)+' / 03');
    put('status',phase==='ready'&&continuing?'继续'+route.name[0]:captions[phase]);
    const replaying=phase==='replay'||phase==='paused'&&pausedPhase==='replay';
    const friendReplay=replaying&&replayRecord===target();
    const count=replaying?replayRecord.attempt:phase==='ready'?Math.min(chart.attempts+1,9999999):activeAttempt;
    put('tally',friendReplay?'好友航迹':'第 '+count+' 次');
    let tip=route.tip[0];
    if(phase==='ready'&&current===0&&!continuing)tip='这封邮件已瞄准。注视「投递」并捏合，或用加减键微调。';
    if(phase==='ready'&&record)tip='个人最快 '+seconds(record.tick)+' 秒。改动航向或推力，试着更早签收。';
    else if(phase==='ready'&&latest)tip='上趟'+resultName[latest.outcome]+'。灰色虚线保留了当时的实际航迹。';
    else if(phase==='ready'&&chart.done)tip='你已签收过这条邮路。下一趟将保存可回放的航迹。';
    if(phase==='ready'&&target()){
      tip='好友目标 '+seconds(target().tick)+' 秒。';
      tip+=record?'个人最快 '+seconds(record.tick)+' 秒，'+compareFriend(record.tick,target().tick):'长虚线是好友航迹，可调航向或推力。';
    }
    if(phase==='flight')tip='浅色实线是本次航迹，薄荷色虚线是出发前的预报。';
    if(phase==='docked'){
      tip='飞行 '+seconds(shot.tick)+' 秒。';
      if(recordDelta===null)tip+='首次建立本线纪录。';
      else if(recordDelta<0)tip+='比原纪录快 '+seconds(-recordDelta)+' 秒。';
      else if(recordDelta===0)tip+='追平个人最快纪录。';
      else tip+='比个人最快慢 '+seconds(recordDelta)+' 秒。';
      if(target())tip+=' '+compareFriend(shot.tick,target().tick);
      else if(completed().length===3)tip+=' 三条邮路已全部签收。';
    }
    if(phase==='impact')tip='邮船撞上星体。试着从星球更外侧掠过。';
    if(phase==='lost')tip='最近相距 '+Math.round(shot.minRange)+' 个星图单位。可以调整后再投。';
    if(phase==='paused')tip='继续后，邮船会从同一位置前进。';
    if(phase==='replay')tip=friendReplay?'按好友的航向和推力重飞，签收用时 '+seconds(replayRecord.tick)+' 秒。':'正重放第 '+replayRecord.attempt+' 次的真实航迹，'+resultName[replayRecord.outcome]+'用时 '+seconds(replayRecord.tick)+' 秒。';
    put('hint',tip);
    const actions={ready:[target()?'挑战好友 ↗':record?'挑战纪录 ↗':'投递 ↗',target()?'看好友航迹':''],flight:['暂停','重新瞄准'],paused:['继续','重新瞄准'],replay:['暂停回放','返回瞄准'],docked:[target()?'再挑战好友':nextRoute()===null?'再挑战一次':'下一封 →','回放'],impact:['调整再投','回放'],lost:['调整再投','回放']};
    const [main,other]=actions[phase];put('primary',main);$('secondary').hidden=!other;put('secondary',other);
    $('angle').value=aim.angle;put('angle-out',(aim.angle>0?'+':'')+aim.angle+'°');
    $('speed').value=aim.speed;put('speed-out',String(aim.speed));
    $('angle').setAttribute('aria-valuetext',aim.angle+' 度');$('speed').setAttribute('aria-valuetext','推力 '+aim.speed);
    $('angle').disabled=$('speed').disabled=phase!=='ready';
    for(const control of $('adjust').querySelectorAll('button'))control.disabled=phase!=='ready'||(control.dataset.adjust==='angle'?aim.angle:aim.speed)===(control.dataset.adjust==='angle'?(+control.dataset.step<0?-180:180):(+control.dataset.step<0?55:240));
    $('adjust').hidden=phase!=='ready';$('forecast-result').hidden=phase!=='ready';
    let predicted=resultName[forecast.end.state];
    if(forecast.end.state==='lost')predicted+='，最近相距 '+Math.round(forecast.end.minRange)+' 单位';
    else predicted+=' · '+seconds(forecast.end.tick)+' 秒';
    put('forecast-result','预报 '+predicted);
    for(const button of $('routes').querySelectorAll('button')) {const i=Number(button.dataset.route);button.setAttribute('aria-current',String(i===current));button.dataset.done=String(book.state.charts[i].done);}
    updateHistory();
  }
  function advanceClock(seconds) {
    accumulator += Math.min(seconds,.12);
    while (accumulator >= step && (phase === 'flight' || phase === 'replay')) {
      accumulator -= step;
      if (phase === 'flight') {
        F.advance(route,shot);
        if (shot.tick%5 === 0 || shot.state !== 'flight') activeTrace.push({x:shot.x,y:shot.y,tick:shot.tick});
        if (shot.state !== 'flight') finishFlight();
      } else {
        replayTick++;
        if (replayTick >= replayRecord.tick) { choose(current,false); break; }
      }
    }
  }
  function strokePath(points,color,dash,lineWidth=2) {
    if (!points || points.length < 2) return;
    ctx.save(); ctx.strokeStyle = color; ctx.lineWidth = lineWidth; ctx.lineJoin = 'round'; ctx.lineCap = 'round'; ctx.setLineDash(dash);
    ctx.beginPath(); ctx.moveTo(points[0].x,points[0].y);
    for (let i=1;i<points.length;i++) ctx.lineTo(points[i].x,points[i].y);
    ctx.stroke(); ctx.restore();
  }
  function circle(x,y,r,color,lineWidth=1,dash=[]) {
    ctx.save(); ctx.strokeStyle = color; ctx.lineWidth = lineWidth; ctx.setLineDash(dash);
    ctx.beginPath(); ctx.arc(x,y,r,0,Math.PI*2); ctx.stroke(); ctx.restore();
  }
  function diagramLabel(x,y,string,align='center',color='#375868') {
    ctx.save(); ctx.font = '600 13px -apple-system, sans-serif';ctx.textAlign=align;
    ctx.strokeStyle='rgba(255,255,255,.85)';ctx.fillStyle=color;ctx.lineWidth=3;ctx.lineJoin='round';ctx.strokeText(string,x,y);ctx.fillText(string,x,y);ctx.restore();
  }
  function recordAt(record,tick) {
    const points=record.points, i=Math.min(points.length-2,Math.floor(tick/5));
    const a=points[Math.max(0,i)],b=points[Math.min(points.length-1,i+1)], t=clamp((tick-a.tick)/Math.max(1,b.tick-a.tick),0,1);
    return {x:a.x+(b.x-a.x)*t,y:a.y+(b.y-a.y)*t,angle:Math.atan2(b.y-a.y,b.x-a.x),index:i+1};
  }
  function draw() {
    ctx.setTransform(canvas.width/W,0,0,canvas.height/H,0,0);
    A.drawBoard(ctx,W,H,current,viewTime,reduced.matches);
    const replaying = phase === 'replay' || phase === 'paused' && pausedPhase === 'replay';
    const activeTime = replaying ? replayTick*step : shot ? shot.tick*step : 0;
    for (const body of route.bodies) {
      const bright = body.mu >= 300000;
      circle(body.x,body.y,body.radius*1.65,bright?'rgba(158,222,204,.33)':'rgba(173,195,182,.32)',1.2,bright?[]:[2,7]);
      A.planet(ctx,body.x,body.y,body.radius,body,viewTime);
      diagramLabel(body.x,body.y+body.radius+22,placeNames[body.id], 'center', '#46636a');
    }
    const opponent=target(),reference=opponent||compare;
    if (reference && (phase === 'ready' || phase === 'flight' || phase==='paused'&&!replaying)) strokePath(reference.points,'rgba(92,105,128,.66)',[12,8],2.1);
    if(opponent&&shot&&(phase==='flight'||phase==='paused'&&!replaying)){
      const mark=recordAt(opponent,Math.min(shot.tick,opponent.tick));
      circle(mark.x,mark.y,10,'#e9e1cd',2,[4,3]);
    }
    if (phase === 'ready' || phase === 'flight' || phase === 'paused' && !replaying) {
      strokePath(forecast.points,'#26755f',[2,8],2.4);
      if (route.to.omega) circle(forecast.target.x,forecast.target.y,route.to.radius+7,'#d2c4a5',1.7,[2,5]);
    }
    const base = route.from, station = F.station(route,activeTime);
    A.dock(ctx,base.x,base.y,1,viewTime);
    A.station(ctx,station.x,station.y,0,1.25,viewTime);
    circle(station.x,station.y,route.to.radius,'#397458',2.2,[8,5]);
    diagramLabel(base.x,base.y+52,'发射台');
    diagramLabel(station.x,station.y+57,'收件站');
    let pos = base, heading = aim.angle*Math.PI/180;
    if (replaying) {
      const p = recordAt(replayRecord,replayTick); pos = p; heading = p.angle;
      strokePath([...replayRecord.points.slice(0,p.index),p],'#ac612c',[],3);
    } else if (shot) {
      pos=shot; heading=Math.atan2(shot.vy,shot.vx); strokePath(activeTrace,'#ac612c',[],3.2);
    }
    A.ship(ctx,pos.x,pos.y,heading,1.14,phase==='flight'||replaying);
    if (phase==='docked') { circle(pos.x,pos.y,30,'#e7f0bc',2); diagramLabel(pos.x,pos.y-43,'已签收','center','#326244'); }
    if (phase==='lost'||phase==='impact') {
      const px=clamp(pos.x,28,W-28),py=clamp(pos.y,28,H-28);circle(px,py,15,'#ffb49a',2.2,[3,3]);
    }
    if (drag) { circle(drag.start.x,drag.start.y,8,'#edf2db',1.7); }
    if (!xr) {
      strokePath([{x:850,y:550},{x:850,y:555},{x:950,y:555},{x:950,y:550}],'#869e93',[],1);
      diagramLabel(900,577,'100 星图单位','center','#536d74');
    }
    if (xr) {
      diagramLabel(40,43,'L0'+(current+1)+'   '+route.name[0],'left','#365466');
      diagramLabel(40,69,captions[phase],'left');
      diagramLabel(40,91,aim.angle+'°  ·  推力 '+aim.speed,'left');
      const hover = spatialControl(xrCursor);
      for (const {id, label, x, y, w} of spatialControls()) {
        ctx.fillStyle = id === hover ? '#ffffff' : 'rgba(255,255,255,.80)';
        ctx.beginPath(); ctx.roundRect(x,y,w,64,24); ctx.fill();
        ctx.lineWidth = id === hover ? 3 : 1;
        ctx.strokeStyle = id === hover ? '#56849c' : '#b6c8ce'; ctx.stroke();
        diagramLabel(x+w/2,y+38,label);
      }
      if (xrCursor) { circle(xrCursor.x,xrCursor.y,8,'#fff4e2',2.2); circle(xrCursor.x,xrCursor.y,3,'#49778c',1.4); }
    }
  }
  function frame(time) {
    const delta = lastFrame === null ? 0 : Math.max(0,(time-lastFrame)/1000);
    lastFrame=time;
    if (phase === 'flight' || phase === 'replay') advanceClock(delta);
    if (!reduced.matches && phase !== 'paused') viewTime += Math.min(delta,.12);
    const busy = phase==='flight'||phase==='replay'||drag||xr;
    if (time-lastPaint >= (busy?1000/60-1:1000/24-1) || lastPaint<0) { lastPaint=time; draw(); return true; }
    return false;
  }
  function desktopFrame(t) { if(!xr && !document.hidden) frame(t); requestAnimationFrame(desktopFrame); }
  function screenPoint(e) {
    const r=canvas.getBoundingClientRect();return {x:(e.clientX-r.left)*W/r.width,y:(e.clientY-r.top)*H/r.height};
  }
  let pointer=null;
  canvas.addEventListener('pointerdown',e=>{
    if(!e.isPrimary||e.button!==0||!startDrag(screenPoint(e))) return;
    pointer=e.pointerId;canvas.setPointerCapture(pointer);canvas.focus({preventScroll:true});e.preventDefault();
  });
  canvas.addEventListener('pointermove',e=>{if(e.pointerId===pointer)moveDrag(screenPoint(e));});
  canvas.addEventListener('pointerup',e=>{if(e.pointerId!==pointer)return;pointer=null;endDrag(screenPoint(e));});
  function cancelPointer(e){if(e.pointerId===pointer){pointer=null;restoreDrag();}}
  canvas.addEventListener('pointercancel',cancelPointer);canvas.addEventListener('lostpointercapture',cancelPointer);
  $('angle').addEventListener('input',e=>setAim({...aim,angle:+e.target.value}));
  $('speed').addEventListener('input',e=>setAim({...aim,speed:+e.target.value}));
  $('adjust').addEventListener('click',e=>{
    const button=e.target.closest('[data-adjust]');if(!button)return;
    const field=button.dataset.adjust;setAim({...aim,[field]:aim[field]+Number(button.dataset.step)});
  });
  function codeFeedback(message){
    put('code-feedback',message);$('code-feedback').hidden=!message;
  }
  async function copyChallenge(asLink){
    const input=$('out-code'),chosen=selectedHistory();
    if(!chosen)return;
    const code=archive.challengeCode(current,chosen),text=asLink?archive.shareLink(location.href,code):code;
    if(!text)return;
    const label=asLink?'挑战链接':'挑战码';
    try{await navigator.clipboard.writeText(text);codeFeedback('已复制'+label+'，可以发给朋友。');}
    catch{input.value=text;input.focus();input.select();codeFeedback(label+'已选中，可以使用系统复制。');}
  }
  $('copy-code').addEventListener('click',()=>copyChallenge(false));
  $('copy-link').addEventListener('click',()=>copyChallenge(true));
  function acceptChallenge(challenge,seed=challenge.aim){
    friend=challenge;book.setChallenge(friend.code);choose(friend.index,true,seed,true);
    $('in-code').value='';codeFeedback('');$('logbook').open=false;$('primary').focus({preventScroll:true});
  }
  $('load-challenge').addEventListener('submit',e=>{
    e.preventDefault();
    const challenge=archive.sharedChallenge($('in-code').value);
    if(!challenge){codeFeedback('挑战码无效，请核对整段字符或链接。');$('in-code').focus();return;}
    acceptChallenge(challenge);
  });
  $('leave-challenge').addEventListener('click',()=>{
    book.setChallenge('');friend=null;codeFeedback('已结束好友挑战。');sync();
  });
  $('history-choice').addEventListener('change',e=>{selectedRun=e.target.value;updateHistory();});
  $('replay-record').addEventListener('click',()=>{const chosen=selectedHistory();if(chosen){replay(hydrate(chosen));$('logbook').open=false;$('primary').focus({preventScroll:true});}});
  $('use-record').addEventListener('click',useHistory);
  $('primary').addEventListener('click',primary);$('secondary').addEventListener('click',secondary);
  $('routes').addEventListener('click',e=>{const b=e.target.closest('button');if(b)choose(+b.dataset.route);});
  window.addEventListener('keydown',e=>{
    if(e.ctrlKey||e.metaKey||e.altKey||e.target.closest('textarea,[contenteditable="true"],input:not([type="range"]),select'))return;
    const local=e.target.closest('input,button,summary,a');
    const key=e.key.toLowerCase();
    if(['p','r','escape'].includes(key)){
      e.preventDefault();if(e.repeat)return;
      if(key==='r')choose(current,false);
      else if(drag)restoreDrag();else if(phase==='paused')resume();else suspend();
      return;
    }
    if(local)return;
    if(!['ArrowUp','ArrowDown','ArrowLeft','ArrowRight',' ','Enter'].includes(e.key))return;
    e.preventDefault();if(e.repeat&&!e.key.startsWith('Arrow'))return;
    if(e.key===' '||e.key==='Enter')primary();
    else if(e.key==='ArrowUp'||e.key==='ArrowDown')setAim({...aim,speed:aim.speed+(e.key==='ArrowUp'?2:-2)});
    else setAim({...aim,angle:aim.angle+(e.key==='ArrowRight'?1:-1)});
  });
  function resize() {
    const r=canvas.getBoundingClientRect(), scale=Math.min(1.6,Math.max(.8,(r.width||W)/W * (window.devicePixelRatio||1)));
    const nextWidth=Math.round(W*scale),nextHeight=Math.round(H*scale);
    if (canvas.width!==nextWidth || canvas.height!==nextHeight) {canvas.width=nextWidth;canvas.height=nextHeight;lastPaint=-1;}
  }
  if (window.ResizeObserver) new ResizeObserver(resize).observe(canvas); else window.addEventListener('resize',resize);
  document.addEventListener('visibilitychange',()=>{if(document.hidden){flushDraft();if(!xr)suspend();}lastFrame=null;});
  window.addEventListener('pagehide',flushDraft);
  window.addEventListener('blur',()=>{if(!xr)restoreDrag();});
  window.OrbitGame = {
    state:()=>({route:current,phase,tick:shot?.tick??0,attempts:book.state.charts[current].attempts,completed:completed(),bestTick:book.best(current)?.tick??0,challengeTick:target()?.tick??0,challengeCode:target()?.code||'',recordCount:book.state.charts[current].runs.length,angle:aim.angle,speed:aim.speed,forecast:forecast.end.state,forecastTick:forecast.end.tick,previousTick:previous[current]?.tick??0,aiming:!!drag}),
    suspend,frame,showNotice, canvas,
    setXR(on){restoreDrag();xr=on;xrCursor=null;lastFrame=null;lastPaint=-1;},
    cursor(point){xrCursor=point;}, dragStart:startDrag, dragMove:moveDrag, dragEnd:endDrag, dragCancel:restoreDrag,
    spatialControl,
    xrAction(point) {
      const control=spatialControl(point);
      if (control) playSelection();
      if (control === 'route') choose((current + 1) % F.routes.length);
      else if (control === 'angleDown' || control === 'angleUp')
        setAim({...aim, angle: aim.angle + (control === 'angleUp' ? 1 : -1)});
      else if (control === 'speedDown' || control === 'speedUp')
        setAim({...aim, speed: aim.speed + (control === 'speedUp' ? 1 : -1)});
      else if(control==='reset')choose(current,false);
      else if(control==='replay')replay(spatialReplay());
      else if(control==='primary')primary();
      else if(control==='exit')window.OrbitXR?.exit();
      return control!==null;
    },
  };
  function consumeLaunchParameters(clearChallenge){
    if(!book.writable)return;
    const url=new URL(location.href);
    if(clearChallenge)url.hash='';
    for(const name of ['route','angle','speed'])url.searchParams.delete(name);
    try{history.replaceState(history.state,'',url);}catch{/* File viewers may not allow replacing their URL. */}
  }
  function followChallengeLink(){
    const challenge=archive.challengeFromHash(location.hash);
    if(!challenge)return false;
    const entry=archive.launchParams(location.search);
    acceptChallenge(challenge,entry.index===challenge.index&&entry.aim?entry.aim:challenge.aim);
    // Consume the invitation after saving it so reload resumes the player's edits or their decision to leave.
    flushDraft();
    consumeLaunchParameters(true);
    return true;
  }
  if(!followChallengeLink()){
    const entry=archive.launchParams(location.search);
    const index=entry.explicit?(entry.index??0):book.state.current;
    const seed=entry.explicit?(entry.aim||F.routes[index].aim):book.state.charts[index].draft;
    const ordinaryHandoff=entry.aim&&new URLSearchParams(location.search).get('xr')==='1'&&!location.hash;
    if(ordinaryHandoff&&friend){friend=null;book.setChallenge('');}
    choose(index,true,seed,!entry.explicit&&book.state.selectedAt>0);
    if(ordinaryHandoff){flushDraft();consumeLaunchParameters(false);}
  }
  window.addEventListener('hashchange',followChallengeLink);
  resize(); draw(); requestAnimationFrame(desktopFrame);
})();
