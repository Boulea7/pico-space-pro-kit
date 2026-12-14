/* Three recent completed flights per route, plus the fastest signed delivery. */
(function (root) {
  'use strict';
  const F = root.OrbitFlight || (typeof require === 'function' && require('./flight.js'));
  const key='orbit-courier.logbook.v2', legacyKey='orbit-courier.completed.v1';
  const maxAttempts=9999999, maxBytes=32768, recentLimit=3, maxTick=1440;
  const integer=(n,min,max)=>Number.isInteger(n)&&n>=min&&n<=max;
  const validAim=a=>!!a&&integer(a.angle,-180,180)&&integer(a.speed,55,240);
  const countPoints=tick=>Math.ceil(tick/5)+1;
  const blank=()=>({version:2,current:0,selectedAt:0,challenge:'',challengeAt:0,charts:F.routes.map(r=>({draft:{...r.aim},editedAt:0,attempts:0,done:false,runs:[]}))});
  function encode(points) {
    let bytes='';
    for(const p of points) for(const v of [p.x,p.y]){
      const n=Math.round(v*8)+512;
      bytes+=String.fromCharCode(n>>>8,n&255);
    }
    return btoa(bytes);
  }
  function decode(run) {
    const bytes=atob(run.trail),points=[];
    for(let i=0;i<bytes.length;i+=4){
      const coord=offset=>((bytes.charCodeAt(offset)*256+bytes.charCodeAt(offset+1))-512)/8;
      points.push({x:coord(i),y:coord(i+2),tick:Math.min(run.tick,i/4*5)});
    }
    return points;
  }
  function fingerprint(r) {
    let hash=2166136261;
    const bits=[r.outcome,r.tick,r.aim.angle,r.aim.speed,r.trail].join('|');
    for(let i=0;i<bits.length;i++)hash=Math.imul(hash^bits.charCodeAt(i),16777619);
    return (hash>>>0).toString(36);
  }
  function validRun(r,index) {
    if(!r||typeof r!=='object'||!validAim(r.aim)||!integer(r.tick,1,maxTick)||!integer(r.attempt,1,maxAttempts)||
       !integer(r.at,0,Number.MAX_SAFE_INTEGER)||typeof r.id!=='string'||!/^[a-z0-9-]{1,40}$/.test(r.id)||
       !['docked','lost','impact'].includes(r.outcome)||typeof r.trail!=='string'||
       r.trail.length!==4*Math.ceil(countPoints(r.tick)*4/3)||r.check!==fingerprint(r))return null;
    let points;
    try{points=decode(r);}catch{return null;}
    const start=F.routes[index].from;
    if(points.length!==countPoints(r.tick)||points[0].x!==start.x||points[0].y!==start.y||
       points.some(p=>p.x < -64 || p.x>1088 || p.y < -64 || p.y>664))return null;
    return {id:r.id,at:r.at,attempt:r.attempt,aim:{angle:r.aim.angle,speed:r.aim.speed},tick:r.tick,outcome:r.outcome,trail:r.trail,check:r.check};
  }
  function best(runs) {
    let result=null;
    for(const run of runs)if(run.outcome==='docked'&&(!result||run.tick<result.tick||run.tick===result.tick&&run.at<result.at))result=run;
    return result;
  }
  function shortlist(runs) {
    const sorted=[...new Map(runs.map(r=>[r.id,r])).values()].sort((a,b)=>b.at-a.at||b.attempt-a.attempt||b.id.localeCompare(a.id));
    const selected=sorted.slice(0,recentLimit),record=best(sorted);
    if(record&&!selected.some(r=>r.id===record.id))selected.push(record);
    return selected;
  }
  function codeCheck(text){
    let value=17;for(const c of text)value=(value*31+c.charCodeAt(0))%1296;
    return value.toString(36).toUpperCase().padStart(2,'0');
  }
  function challengeCode(index,run){
    if(!integer(index,0,2)||!run||run.outcome!=='docked'||!validAim(run.aim)||!integer(run.tick,1,maxTick))return '';
    const body=['OC1',index+1,run.aim.angle,run.aim.speed,run.tick].join('.');
    return body+'.'+codeCheck(body);
  }
  function parseChallenge(value){
    if(typeof value!=='string'||value.length>64)return null;
    const text=value.trim().toUpperCase();
    const match=/^(OC1\.([123])\.(-?(?:0|[1-9]\d{0,2}))\.([1-9]\d{1,2})\.([1-9]\d{0,3}))\.([0-9A-Z]{2})$/.exec(text);
    if(!match||codeCheck(match[1])!==match[6])return null;
    const index=Number(match[2])-1,aim={angle:Number(match[3]),speed:Number(match[4])},tick=Number(match[5]);
    if(!validAim(aim)||!integer(tick,1,maxTick))return null;
    const flight=F.predict(F.routes[index],aim);
    if(flight.end.state!=='docked'||flight.end.tick!==tick)return null;
    // Codes contain a launch, never another player's local records. The same fixed steps reconstruct the trail.
    const points=flight.points.map((p,i)=>({...p,tick:Math.min(i*5,tick)}));
    return {code:text,index,aim,tick,points};
  }
  function challengeFromHash(hash){
    if(!hash.startsWith('#')||hash.length>128)return null;
    const codes=new URLSearchParams(hash.slice(1)).getAll('challenge');
    return codes.length===1?parseChallenge(codes[0]):null;
  }
  function sharedChallenge(text){
    if(typeof text!=='string'||text.length>2048)return null;
    const code=parseChallenge(text);
    if(code)return code;
    try{
      const link=new URL(text.trim());
      return ['https:','http:'].includes(link.protocol)?challengeFromHash(link.hash):null;
    }catch{return null;}
  }
  function shareLink(address,code){
    const link=new URL(address),host=link.hostname;
    // Local files, app loopback addresses and private hosts cannot be opened on a friend's device.
    if(link.protocol!=='https:'||link.username||link.password||!host.includes('.')||/^\d[\d.]*$/.test(host)||host.includes(':')||/\.(?:local|localhost|lan|internal|home|test)$/.test(host))return '';
    link.search='';link.hash=new URLSearchParams({challenge:code}).toString();
    return link.href;
  }
  function read(storage) {
    const state=blank();let old=null,raw=null;
    try{old=storage?.getItem(legacyKey);raw=storage?.getItem(key);}catch{return state;}
    if(old&&old.length<128){
      try{const ids=JSON.parse(old);if(Array.isArray(ids))for(const i of ids)if(integer(i,0,2))state.charts[i].done=true;}catch{/* Unknown legacy entries are skipped. */}
    }
    if(!raw||raw.length>maxBytes)return state;
    let data;
    try{data=JSON.parse(raw);}catch{return state;}
    if(!data||data.version!==2||!Array.isArray(data.charts)||data.charts.length!==F.routes.length)return state;
    if(integer(data.current,0,2)&&integer(data.selectedAt,0,Number.MAX_SAFE_INTEGER)){state.current=data.current;state.selectedAt=data.selectedAt;}
    if(integer(data.challengeAt,0,Number.MAX_SAFE_INTEGER)&&(data.challenge===''||parseChallenge(data.challenge))){
      state.challenge=data.challenge;state.challengeAt=data.challengeAt;
    }
    data.charts.forEach((raw,i)=>{
      if(!raw||typeof raw!=='object')return;
      const chart=state.charts[i];
      if(validAim(raw.draft)&&integer(raw.editedAt,0,Number.MAX_SAFE_INTEGER)){chart.draft={angle:raw.draft.angle,speed:raw.draft.speed};chart.editedAt=raw.editedAt;}
      if(integer(raw.attempts,0,maxAttempts))chart.attempts=raw.attempts;
      if(Array.isArray(raw.runs)&&raw.runs.length<=recentLimit+1)chart.runs=shortlist(raw.runs.map(r=>validRun(r,i)).filter(Boolean));
      chart.attempts=Math.max(chart.attempts,...chart.runs.map(r=>r.attempt));
      chart.done ||= raw.done===true||!!best(chart.runs);
    });
    return state;
  }
  function open(storage) {
    const state=read(storage);
    let writable=!!storage;
    function merge() {
      const other=read(storage);
      if(other.selectedAt>state.selectedAt){state.current=other.current;state.selectedAt=other.selectedAt;}
      if(other.challengeAt>state.challengeAt){state.challenge=other.challenge;state.challengeAt=other.challengeAt;}
      for(const [i,local] of state.charts.entries()){
        const saved=other.charts[i];
        local.attempts=Math.max(local.attempts,saved.attempts);
        local.done ||= saved.done;
        local.runs=shortlist([...saved.runs,...local.runs]);
        if(saved.editedAt>local.editedAt){local.draft={...saved.draft};local.editedAt=saved.editedAt;}
      }
    }
    function save(){
      merge();
      try{
        if(!storage)throw Error();
        const data=JSON.stringify(state);
        if(data.length>maxBytes)throw Error();
        storage.setItem(key,data);writable=true;return true;
      }catch{writable=false;return false;}
    }
    function remember(index,aim) {
      const now=Date.now(),chart=state.charts[index];
      state.current=index;state.selectedAt=Math.max(now,state.selectedAt+1);
      if(validAim(aim)&&(chart.draft.angle!==aim.angle||chart.draft.speed!==aim.speed)){
        chart.draft={...aim};chart.editedAt=Math.max(now,chart.editedAt+1);
      }
    }
    function begin(index,aim){
      merge();remember(index,aim);const chart=state.charts[index];
      chart.attempts=Math.min(maxAttempts,chart.attempts+1);save();return chart.attempts;
    }
    function finish(index,attempt,aim,outcome,tick,points){
      const chart=state.charts[index];
      const now=Date.now(),id=now.toString(36)+'-'+Math.random().toString(36).slice(2,10);
      const run={id,at:now,attempt,aim:{...aim},outcome,tick,trail:encode(points)};
      run.check=fingerprint(run);
      if(!validRun(run,index))return null;
      chart.runs=shortlist([run,...chart.runs]);chart.done ||= outcome==='docked';save();return run;
    }
    function setChallenge(code){
      if(code!==''&&!parseChallenge(code))return false;
      state.challenge=code;state.challengeAt=Math.max(Date.now(),state.challengeAt+1);return save();
    }
    return {state,remember,save,begin,finish,setChallenge,best:index=>best(state.charts[index].runs),get writable(){return writable;}};
  }
  function launchParams(search) {
    const p=new URLSearchParams(search);
    const get=(name,min,max)=>{
      if(p.getAll(name).length!==1)return null;
      const raw=p.get(name);if(!/^-?\d{1,3}$/.test(raw))return null;
      const n=Number(raw);return integer(n,min,max)?n:null;
    };
    const index=get('route',0,2),angle=get('angle',-180,180),speed=get('speed',55,240);
    return {explicit:p.has('route')||p.has('angle')||p.has('speed'),index,aim:index!==null&&angle!==null&&speed!==null?{angle,speed}:null};
  }
  const api={open,decode,launchParams,challengeCode,parseChallenge,challengeFromHash,sharedChallenge,shareLink,maxBytes,key};
  if(typeof module!=='undefined'&&module.exports)module.exports=api;
  root.OrbitLogbook=api;
})(globalThis);
