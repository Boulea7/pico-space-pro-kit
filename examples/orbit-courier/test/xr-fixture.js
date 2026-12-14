/* Isolated browser test fixture. Load before web/xr.js in a test tab only.
 * It supplies tracking and select events while leaving the browser's WebGL renderer intact.
 */
(() => {
  'use strict';
  // A hardware fixture must never change the host player's real local records.
  const volatile=new Map();
  Object.defineProperty(window,'localStorage',{configurable:true,value:{
    getItem:key=>volatile.get(key)??null,setItem:(key,value)=>volatile.set(key,String(value))
  }});
  const identity=()=>new Float32Array([1,0,0,0,0,1,0,0,0,0,1,0,0,0,0,1]);
  const width=1280,height=640,tableWidth=.96,tableHeight=.96*600/1024;
  const reference=new EventTarget(), source={targetRaySpace:{},targetRayMode:'tracked-pointer'};
  let active=null,tracking=true,ray=identity(),surface=null;
  let eyeDrawCount=0,uploadCount=0,graphicsError=0;
  const originalDraw=WebGLRenderingContext.prototype.drawElements;
  const originalUpload=WebGLRenderingContext.prototype.texSubImage2D;
  WebGLRenderingContext.prototype.makeXRCompatible=async()=>{};
  WebGLRenderingContext.prototype.drawElements=function(...args){
    const result=originalDraw.apply(this,args);
    eyeDrawCount++; graphicsError=this.getError()||graphicsError;
    return result;
  };
  WebGLRenderingContext.prototype.texSubImage2D=function(...args){
    const result=originalUpload.apply(this,args);uploadCount++;return result;
  };
  function projection() {
    const near=.04,far=8,f=1/Math.tan(63*Math.PI/360),m=new Float32Array(16);
    m[0]=f/(width/2/height);m[5]=f;m[10]=-(far+near)/(far-near);
    m[11]=-1;m[14]=-2*far*near/(far-near);return m;
  }
  function frame() {
    const views=[-.032,.032].map((eye,i)=>{
      const v=identity();v[12]=-eye;
      return {eye:i?'right':'left',projectionMatrix:projection(),transform:{inverse:{matrix:v}}};
    });
    return {getViewerPose:()=>({transform:{matrix:identity()},views}),getPose:()=>tracking?{transform:{matrix:ray}}:null};
  }
  function point(x,y) {
    const m=identity(),u=(x/1024-.5)*tableWidth,v=(.5-y/600)*tableHeight;
    const vector=[u,-.26+.8*v,-.91-.6*v], norm=Math.hypot(...vector);
    for(let i=0;i<3;i++)m[8+i]=-vector[i]/norm;ray=m;
  }
  function event(type,extra={}) {
    if(!active)throw Error('Test session is not running');
    active.dispatchEvent(Object.assign(new Event(type),{frame:frame(),inputSource:source},extra));
  }
  class Session extends EventTarget {
    constructor(){super();this.visibilityState='visible';this.environmentBlendMode='opaque';this.inputSources=[source];this.running=true;}
    requestReferenceSpace(){return Promise.resolve(reference);}
    updateRenderState(state){this.renderState=state;}
    requestAnimationFrame(callback){return requestAnimationFrame(now=>{if(this.running)callback(now,frame());});}
    async end(){if(!this.running)return;this.running=false;event('end');surface?.remove();active=null;}
  }
  Object.defineProperty(navigator,'xr',{configurable:true,value:{
    isSessionSupported:async mode=>mode==='immersive-vr',
    requestSession:async()=>{active=new Session();return active;},
  }});
  window.XRWebGLLayer=class {
    constructor(session,gl){
      this.framebuffer=null;surface=gl.canvas;surface.width=width;surface.height=height;
      surface.style.cssText='position:fixed;inset:0;width:100%;height:100%;z-index:50;background:#0b1518';
      document.body.append(surface);
    }
    getViewport(view){return {x:view.eye==='left'?0:width/2,y:0,width:width/2,height};}
  };
  window.orbitXRFixture={
    mode(value){source.targetRayMode=value;},
    press(x,y){tracking=true;point(x,y);event('selectstart');},
    move(x,y){point(x,y);},
    release(x,y){point(x,y);event('select');if(active)event('selectend');},
    cancel(){event('selectend');},
    disconnect(){active.inputSources=[];event('inputsourceschange',{removed:[source],added:[]});},
    reconnect(){active.inputSources=[source];event('inputsourceschange',{removed:[],added:[source]});},
    track(value){tracking=value;},
    readings(){return {session:!!active,eyeDrawCount,uploadCount,graphicsError};},
  };
})();
