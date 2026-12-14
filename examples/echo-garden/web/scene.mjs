import * as T from './vendor/three.module.min.js';
import {PLANTS} from './score.mjs';
import {plantModel} from './botany.mjs';
import {gardenPinch} from './pinch.mjs';
import {landscape} from './landscape.mjs';

function textPanel(width,height,w,h) {
  const canvas=document.createElement('canvas');canvas.width=width;canvas.height=height;
  const c=canvas.getContext('2d'),map=new T.CanvasTexture(canvas);
  map.colorSpace=T.SRGBColorSpace;
  const mesh=new T.Mesh(new T.PlaneGeometry(w,h),new T.MeshBasicMaterial({map,transparent:true,side:T.DoubleSide,depthWrite:false}));
  return {mesh,write(text,small='') {
    c.clearRect(0,0,width,height);c.fillStyle='rgba(255,255,255,.94)';c.beginPath();c.roundRect(0,0,width,height,height*.28);c.fill();
    c.textAlign='center';c.textBaseline='middle';c.fillStyle='#36525e';
    c.font='600 '+(small?height*.37:height*.48)+'px sans-serif';
    c.fillText(text,width/2,height*(small?.33:.52),width*.94);
    if(small){c.fillStyle='#506974';c.font=height*.225+'px sans-serif';c.fillText(small,width/2,height*.73,width*.95);}
    map.needsUpdate=true;
  }};
}

export function createScene({canvas,labels,onNote,onAction,onXR,onSession,hasFocus,onPose,onContextLost}) {
  const renderer=new T.WebGLRenderer({canvas,antialias:true,powerPreference:'high-performance',alpha:false});
  renderer.outputColorSpace=T.SRGBColorSpace;renderer.setPixelRatio(Math.min(devicePixelRatio,1.45));
  renderer.xr.enabled=true;renderer.xr.setReferenceSpaceType('local');renderer.xr.setFramebufferScaleFactor(.92);
  const scene=new T.Scene(),rig=new T.Group(),camera=new T.PerspectiveCamera(45,1,.07,80);
  scene.add(rig);rig.add(camera);const updateLandscape=landscape(scene);
  const models=PLANTS.map((_,id)=>plantModel(id));models.forEach(({group,crown},id)=>{
    scene.add(group);
    const reflection=crown.clone(true),shade=new T.MeshBasicMaterial({color:new T.Color(PLANTS[id].color).lerp(new T.Color('#335f65'),.45)});
    reflection.traverse(o=>{if(o.isMesh||o.isLineSegments)o.material=shade;});
    reflection.position.set(group.position.x,.40-(group.position.y-.40)*.68,group.position.z);
    reflection.scale.y=-.68;scene.add(reflection);
  });
  const controls=new T.Group(),status=textPanel(768,128,1.35,.225);controls.add(status.mesh);
  status.mesh.position.set(0,2.08,-2.45);
  const ids=['main','secondary','pause','quiet','mute','tap','exit'];
  const buttons=ids.map((id,i)=>{
    const b=textPanel(288,112,.36,.15);b.mesh.userData.action=id;
    b.mesh.position.set((i % 4 - (i < 4 ? 1.5 : 1)) * .40, i < 4 ? 1.88 : 1.68, -2.43);controls.add(b.mesh);return b;
  });
  const numbers=models.map((m,i)=>{
    const p=textPanel(220,90,.30,.13);p.mesh.userData.note=i;p.write((i+1)+'  '+PLANTS[i].name);
    p.mesh.position.copy(m.group.position);p.mesh.position.y-=.35;controls.add(p.mesh);return p.mesh;
  });
  // A second, hand-sized set of keys lets seated players tap without reaching for distant flowers.
  const nearPads=models.map((m,i)=>{
    const x=(i%3-1)*.142,back=i>=3;
    const g=new T.Group();g.position.set(x,back?1.19:1.115,back?-.53:-.34);
    const mini=m.crown.clone(true);mini.scale.setScalar(.16);mini.position.y=.027;g.add(mini);
    const disc=new T.Mesh(new T.CylinderGeometry(.057,.061,.016,20),new T.MeshStandardMaterial({color:PLANTS[i].color,roughness:.64}));
    g.add(disc);const number=textPanel(128,64,.084,.040);number.write((i+1)+' '+PLANTS[i].name);
    number.mesh.position.set(0,-.013,.055);number.mesh.rotation.x=-.48;g.add(number.mesh);controls.add(g);
    const center=g.position.clone();center.y+=.045;return {g,center,disc};
  });
  const held=new Map(),lastTouches=Array(6).fill(-Infinity),tip=new T.Vector3(),tipDirection=new T.Vector3();
  function nearTouch(source,position,now){
    const current=held.get(source);
    if(current!==undefined){
      if(position.distanceTo(nearPads[current].center)>.09)held.delete(source);
      return;
    }
    const id=nearPads.findIndex((pad,i)=>i<count&&position.distanceTo(pad.center)<.055);
    if(id>=0){held.set(source,id);if(now-lastTouches[id]>125){lastTouches[id]=now;onNote(id,false);}}
  }
  controls.visible=false;scene.add(controls);
  const beamGeo=new T.BufferGeometry().setFromPoints([new T.Vector3(),new T.Vector3(0,0,-1)]);
  const beamMat=new T.LineBasicMaterial({color:'#f3e4c4',transparent:true,opacity:.6});
  const ray=new T.Raycaster(),pointer=new T.Vector2(),dir=new T.Vector3(),eye=new T.Vector3(),up=new T.Vector3(),q=new T.Quaternion(),base=new T.Vector3(),projected=new T.Vector3();
  let count=6,quiet=false,landTime=0,previous=0,centerNext=false;
  const allTargets=models.map(m=>m.target).concat(numbers,buttons.map(b=>b.mesh));
  let nearEnabled=false, hovered=null;
  function setHover(next) {
    const target = next?.object?.userData;
    if (hovered?.note === target?.note && hovered?.action === target?.action) return;
    hovered = target;
    buttons.forEach(({mesh}) => mesh.material.color.set(mesh.userData.action === target?.action ? '#c3e4ef' : '#ffffff'));
    labels.forEach((label,i) => label.classList.toggle('aimed', i === target?.note));
  }
  function eventHit(frame,source) {
    const pose = frame.getPose(source.targetRaySpace,renderer.xr.getReferenceSpace());
    if (!pose) return undefined;
    const p=pose.transform.position, o=pose.transform.orientation;
    ray.ray.origin.set(p.x,p.y,p.z); rig.localToWorld(ray.ray.origin);
    ray.ray.direction.set(0,0,-1).applyQuaternion(q.set(o.x,o.y,o.z,o.w)).applyQuaternion(rig.quaternion);
    return hit() ?? null;
  }
  const pinch = gardenPinch({available:hasFocus, pick:eventHit, activate, hover:setHover});
  function hit() {
    return ray.intersectObjects(allTargets,false).find(h=>{
      const d=h.object.userData;return typeof d.note==='number'?d.note<count && (!numbers.includes(h.object) || controls.visible):controls.visible&&h.object.visible;
    });
  }
  function activate(intersection) {
    if(!intersection)return;
    const data=intersection.object.userData;
    if (data.action === 'tap') {
      nearEnabled=!nearEnabled; held.clear();
      buttons[ids.indexOf('tap')].write(nearEnabled?'关闭轻敲':'开启轻敲');
      return;
    }
    if(typeof data.note==='number'){const now=performance.now();if(now-lastTouches[data.note]>125){lastTouches[data.note]=now;onNote(data.note);}}else onAction(data.action);
  }
  const controllers=[0,1].map(index=>{
    const controller=renderer.xr.getController(index),line=new T.Line(beamGeo,beamMat);line.scale.z=2.4;controller.add(line);rig.add(controller);
    const dot=new T.Mesh(new T.SphereGeometry(.009,8,5),new T.MeshBasicMaterial({color:0xffefd5}));scene.add(dot);dot.visible=false;
    function aim() {
      controller.getWorldPosition(ray.ray.origin);controller.getWorldQuaternion(q);ray.ray.direction.set(0,0,-1).applyQuaternion(q);return hit();
    }
    controller.addEventListener('connected',e=>{controller.userData.source=e.data;});
    controller.addEventListener('disconnected',()=>{held.delete(controller);controller.userData.source=null;dot.visible=false;});
    return {controller,line,dot,aim};
  });
  function desktopCamera() {
    const rect=canvas.getBoundingClientRect();camera.aspect=Math.max(.1,rect.width/rect.height);
    // On a narrow stage move the eye back and preserve the complete arrangement.
    const d=Math.max(0,1.56/camera.aspect-.85);
    camera.position.set(0,1.78+d*.13,.98+d*1.6);camera.fov=41;
    camera.lookAt(0,1.27,-2.12);camera.updateProjectionMatrix();camera.updateMatrixWorld();
    renderer.setSize(Math.max(1,rect.width),Math.max(1,rect.height),false);
  }
  const size=new ResizeObserver(()=>{if(!renderer.xr.isPresenting)desktopCamera();});
  size.observe(canvas);desktopCamera();
  function canvasHit(e) {
    const r=canvas.getBoundingClientRect();
    pointer.set((e.clientX-r.left)/r.width*2-1,-(e.clientY-r.top)/r.height*2+1);
    ray.setFromCamera(pointer,camera);return hit();
  }
  canvas.addEventListener('pointermove',e=>{ if(!renderer.xr.isPresenting) setHover(canvasHit(e)); });
  canvas.addEventListener('pointerleave',()=>setHover(null));
  let pointerId=null;
  canvas.addEventListener('pointerdown',e=>{ if(!renderer.xr.isPresenting && e.button===0) pointerId=e.pointerId; });
  canvas.addEventListener('pointercancel',()=>{pointerId=null;setHover(null);});
  canvas.addEventListener('pointerup',e=>{
    if(renderer.xr.isPresenting || e.button!==0 || e.pointerId!==pointerId)return;
    pointerId=null; activate(canvasHit(e));
  });
  canvas.addEventListener('webglcontextlost',event=>{event.preventDefault();onContextLost();});
  renderer.xr.addEventListener('sessionstart',()=>{
    camera.position.set(0,0,0);camera.rotation.set(0,0,0);centerNext=true;
    controls.visible=true;onXR(true);
  });
  renderer.xr.addEventListener('sessionend',()=>{
    held.clear(); nearEnabled=false; pinch.clear(); controls.visible=false;rig.rotation.set(0,0,0);rig.position.set(0,0,0);
    controllers.forEach(c=>c.dot.visible=false);desktopCamera();onXR(false);
  });
  function syncLabels() {
    models.forEach((m,i)=>{
      projected.copy(m.group.position);projected.y-=.33;projected.project(camera);
      labels[i].style.left=((projected.x+1)*50).toFixed(2)+'%';labels[i].style.top=((1-projected.y)*50).toFixed(2)+'%';
    });
  }
  let lastWidth=0,lastHeight=0;
  renderer.setAnimationLoop((ms,frame)=>{
    if(!hasFocus()){previous=ms;return;}
    const dt=Math.min(.05,(ms-previous)*.001||0);previous=ms;
    if(!quiet)landTime+=dt;
    updateLandscape(landTime);
    models.forEach((m,i)=>{
      m.hit=Math.max(0,m.hit-dt*2.0);const active=i<count;
      if(!quiet)m.crown.position.y=.008*Math.sin(landTime*.72+i*.9)+m.hit*.019;
      else m.crown.position.y=0;
      m.material.emissiveIntensity=(active?.055:.01)+m.hit*.33;
      const haloOpacity = hovered?.note === i ? .94 : (active ? .34 : .13);
      m.halo.material.opacity=Math.min(1, haloOpacity+m.hit*.60);
      m.halo.scale.setScalar(quiet?1:1+m.hit*.29);
      numbers[i].visible=active;nearPads[i].g.visible=active;nearPads[i].disc.material.emissive.set(m.hit>.2?'#5a6657':'#000000');
    });
    if(renderer.xr.isPresenting&&frame) {
      const pose=frame.getViewerPose(renderer.xr.getReferenceSpace());
      if(centerNext&&pose){
        // Align the composed garden with the player's current seated or standing pose once at entry.
        const p=pose.transform.position,o=pose.transform.orientation;
        dir.set(0,0,-1).applyQuaternion(q.set(o.x,o.y,o.z,o.w));
        rig.rotation.y=Math.atan2(dir.x,-dir.z);base.set(p.x,p.y,p.z).applyQuaternion(rig.quaternion);
        rig.position.set(-base.x,1.48-base.y,-base.z);rig.updateMatrixWorld(true);centerNext=false;
      }
      for(const source of renderer.xr.getSession().inputSources){
        const joint=source.hand?.get('index-finger-tip');
        if(nearEnabled&&joint&&frame.getJointPose){
          const pose=frame.getJointPose(joint,renderer.xr.getReferenceSpace());
          if(pose){const p=pose.transform.position;tip.set(p.x,p.y,p.z);rig.localToWorld(tip);nearTouch(source,tip,ms);}
          else held.delete(source);
        }
      }
      const sources=Array.from(renderer.xr.getSession().inputSources);
      pinch.update(frame,sources,Boolean(pose));
      controllers.forEach(({controller,line,dot,aim})=>{
        if(!controller.visible){dot.visible=false;return;}
        const h=aim();dot.visible=Boolean(h);
        if(nearEnabled && controller.userData.source?.gamepad){
          controller.getWorldPosition(tip);controller.getWorldQuaternion(q);tipDirection.set(0,0,-.075).applyQuaternion(q);
          nearTouch(controller,tip.add(tipDirection),ms);
        }
        if(h){dot.position.copy(h.point);line.scale.z=h.distance;}else line.scale.z=2.55;
      });
    } else if(lastWidth!==canvas.clientWidth||lastHeight!==canvas.clientHeight) {
      syncLabels();lastWidth=canvas.clientWidth;lastHeight=canvas.clientHeight;
    }
    renderer.render(scene,camera);
    const listener=renderer.xr.isPresenting?renderer.xr.getCamera():camera;
    listener.getWorldPosition(eye);listener.getWorldQuaternion(q);
    dir.set(0,0,-1).applyQuaternion(q);up.set(0,1,0).applyQuaternion(q);onPose(eye,dir,up);
  });
  return {
    pulse(id){models[id].hit=1;},
    stopPulses(){models.forEach(m=>{m.hit=0;});held.clear();pinch.clear();},
    count(n){count=n;},quiet(value){quiet=value;},
    prompt(a,b,actions){
      status.write(a,b);buttons.forEach((btn,i)=>{const title=ids[i]==='tap'?(nearEnabled?'关闭轻敲':'开启轻敲'):actions[ids[i]];btn.mesh.visible=Boolean(title);if(title)btn.write(title);});
    },
    async enter() {
      const session=await navigator.xr.requestSession('immersive-vr',{optionalFeatures:['hand-tracking']});
      pinch.bind(session); onSession(session);
      session.addEventListener('inputsourceschange', e => { for (const source of e.removed) held.delete(source); });
      session.addEventListener('visibilitychange', () => held.clear());
      try{await renderer.xr.setSession(session);}catch(error){await session.end();throw error;}
    },
    async exit(){await renderer.xr.getSession()?.end();},
  };
}
