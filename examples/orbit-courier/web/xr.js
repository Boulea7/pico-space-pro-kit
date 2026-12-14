(function () {
  'use strict';
  const game = window.OrbitGame, button = document.getElementById('spatial'), F = window.OrbitFlight;
  const tableWidth = .96, tableHeight = tableWidth*F.height/F.width;
  const dot = (a,b) => a[0]*b[0]+a[1]*b[1]+a[2]*b[2];
  const minus = (a,b) => a.map((v,i)=>v-b[i]);
  const cross = (a,b) => [a[1]*b[2]-a[2]*b[1],a[2]*b[0]-a[0]*b[2],a[0]*b[1]-a[1]*b[0]];
  let session = null, mode = null, opening = false;
  function tableFrom(matrix) {
    const x = -matrix[8], z = -matrix[10], length = Math.hypot(x,z);
    const forward = length > .001 ? [x/length,0,z/length] : [0,0,-1];
    const right = [-forward[2],0,forward[0]];
    const up = [forward[0]*.60,.8,forward[2]*.60];
    const center = [matrix[12]+forward[0]*.91,matrix[13]-.26,matrix[14]+forward[2]*.91];
    return {center,right,up,normal:cross(right,up)};
  }
  function hit(table,matrix) {
    if (!table || !matrix) return null;
    const origin = [matrix[12],matrix[13],matrix[14]], ray = [-matrix[8],-matrix[9],-matrix[10]];
    const denominator = dot(ray,table.normal);
    if (Math.abs(denominator)<.00001) return null;
    const distance = dot(minus(table.center,origin),table.normal)/denominator;
    if (!(distance > 0 && distance < 4)) return null;
    const local = minus(origin.map((v,i)=>v+ray[i]*distance),table.center);
    const u = dot(local,table.right)/tableWidth+.5, v = .5-dot(local,table.up)/tableHeight;
    return u>=0&&u<=1&&v>=0&&v<=1 ? {x:u*F.width,y:v*F.height} : null;
  }
  function makeRenderer(gl) {
    const program=gl.createProgram();
    const shaders = [
      [gl.VERTEX_SHADER,`attribute vec2 corner;
        uniform vec3 center, across, up, normal, bodies[3];
        uniform mat4 projection, view;
        varying vec2 uv;
        void main(){
          uv=corner+0.5;
          vec2 meters=corner*vec2(length(across),length(up));
          float relief=0.0;
          for(int i=0;i<3;i++) {
            float r=bodies[i].z;
            vec2 delta=meters-bodies[i].xy;
            float dome=max(0.0,1.0-dot(delta,delta)/max(r*r,0.000001));
            relief=max(relief,r*0.74*dome);
          }
          vec3 position=center+across*corner.x+up*corner.y+normal*relief;
          gl_Position=projection*view*vec4(position,1.0);
        }`],
      [gl.FRAGMENT_SHADER,'precision mediump float; varying vec2 uv; uniform sampler2D chart; void main(){gl_FragColor=texture2D(chart,uv);}'],
    ];
    for(const [type,source] of shaders){
      const shader=gl.createShader(type);gl.shaderSource(shader,source);gl.compileShader(shader);
      if(!gl.getShaderParameter(shader,gl.COMPILE_STATUS))throw Error('Shader');
      gl.attachShader(program,shader);gl.deleteShader(shader);
    }
    gl.linkProgram(program);
    if(!gl.getProgramParameter(program,gl.LINK_STATUS))throw Error('Program');
    gl.useProgram(program);
    const corner=gl.getAttribLocation(program,'corner'), uniforms={};
    for(const key of ['center','across','up','normal','bodies[0]','projection','view','chart']) uniforms[key]=gl.getUniformLocation(program,key);
    // A shared grid raises just the planetary discs. Each eye sees the same fixed relief
    // from its own viewpoint; the station, course, ring and instrument face stay planar.
    const cols=96, rows=56, corners=new Float32Array((cols+1)*(rows+1)*2);
    const indices=new Uint16Array(cols*rows*6);
    for(let y=0;y<=rows;y++) for(let x=0;x<=cols;x++) {
      const v=(y*(cols+1)+x)*2; corners[v]=x/cols-.5; corners[v+1]=y/rows-.5;
    }
    for(let y=0;y<rows;y++) for(let x=0;x<cols;x++) {
      const i=(y*cols+x)*6, a=y*(cols+1)+x, b=a+cols+1;
      indices.set([a,a+1,b,b,a+1,b+1],i);
    }
    const vertices=gl.createBuffer(),triangles=gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER,vertices);gl.bufferData(gl.ARRAY_BUFFER,corners,gl.STATIC_DRAW);
    gl.enableVertexAttribArray(corner);gl.vertexAttribPointer(corner,2,gl.FLOAT,false,0,0);
    gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER,triangles);gl.bufferData(gl.ELEMENT_ARRAY_BUFFER,indices,gl.STATIC_DRAW);
    const tex=gl.createTexture();gl.activeTexture(gl.TEXTURE0);gl.bindTexture(gl.TEXTURE_2D,tex);
    for(const p of [gl.TEXTURE_WRAP_S,gl.TEXTURE_WRAP_T])gl.texParameteri(gl.TEXTURE_2D,p,gl.CLAMP_TO_EDGE);
    for(const p of [gl.TEXTURE_MIN_FILTER,gl.TEXTURE_MAG_FILTER])gl.texParameteri(gl.TEXTURE_2D,p,gl.LINEAR);
    gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL,true);gl.uniform1i(uniforms.chart,0);
    let textureWidth=0, textureHeight=0;
    return {
      place(table){
        gl.uniform3fv(uniforms.center,table.center);gl.uniform3fv(uniforms.normal,table.normal);
        gl.uniform3fv(uniforms.across,table.right.map(v=>v*tableWidth));
        gl.uniform3fv(uniforms.up,table.up.map(v=>v*tableHeight));
      },
      route(index){
        const bodies=new Float32Array(9);
        F.routes[index].bodies.forEach((body,i)=>bodies.set([(body.x/F.width-.5)*tableWidth,(.5-body.y/F.height)*tableHeight,body.radius/F.width*tableWidth],i*3));
        gl.uniform3fv(uniforms['bodies[0]'],bodies);
      },
      upload(){
        if(game.canvas.width!==textureWidth||game.canvas.height!==textureHeight) {
          gl.texImage2D(gl.TEXTURE_2D,0,gl.RGBA,gl.RGBA,gl.UNSIGNED_BYTE,game.canvas);
          textureWidth=game.canvas.width; textureHeight=game.canvas.height;
        } else gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,gl.RGBA,gl.UNSIGNED_BYTE,game.canvas);
      },
      eye(view,viewport){
        gl.viewport(viewport.x,viewport.y,viewport.width,viewport.height);
        gl.uniformMatrix4fv(uniforms.projection,false,view.projectionMatrix);
        gl.uniformMatrix4fv(uniforms.view,false,view.transform.inverse.matrix);
        gl.drawElements(gl.TRIANGLES,indices.length,gl.UNSIGNED_SHORT,0);
      },
      close(){gl.deleteBuffer(vertices);gl.deleteBuffer(triangles);gl.deleteTexture(tex);gl.deleteProgram(program);}
    };
  }
  async function present(active) {
    const surface=document.createElement('canvas');
    const gl=surface.getContext('webgl',{alpha:true,antialias:false,xrCompatible:true,depth:false});
    if(!gl)throw Error('WebGL');
    if(gl.makeXRCompatible)await gl.makeXRCompatible();
    const space=await active.requestReferenceSpace('local');
    const layer=new XRWebGLLayer(active,gl,{alpha:true,depth:false,antialias:false});
    active.updateRenderState({baseLayer:layer,depthNear:.04,depthFar:8});
    const graphics=makeRenderer(gl);
    let table=null, held=null,lastUpload=-Infinity,lastRoute=-1;
    game.setXR(true); game.showNotice('');
    function cancel(){held=null;game.dragCancel();game.cursor(null);}
    function pointAt(frame,source) {
      const pose=frame.getPose(source.targetRaySpace,space);return pose ? hit(table,pose.transform.matrix) : undefined;
    }
    active.addEventListener('selectstart',e=>{
      if(held || active.visibilityState!=='visible')return;
      const p=pointAt(e.frame,e.inputSource); if(!p)return;
      const target=game.spatialControl(p);
      // Transient gaze is fixed at pinch onset. Hand motion after that is not an aiming drag.
      const indirect = ['gaze', 'transient-pointer'].includes(e.inputSource.targetRayMode);
      if (target || (!indirect && game.dragStart(p))) held = {source:e.inputSource,target,indirect,start:p};
      game.cursor(p);
    });
    // A cancelled press emits selectend alone. Commit only the successful select event.
    active.addEventListener('select',e=>{
      if(!held||held.source!==e.inputSource)return;
      const p=active.visibilityState==='visible'?pointAt(e.frame,e.inputSource):undefined, target=held.target;
      const gesture = held;
      held=null;
      if(p === undefined || (!p && !gesture.indirect)){cancel();return;}
      if(target){if(gesture.indirect || target===game.spatialControl(p))game.xrAction(gesture.indirect ? gesture.start : p);}
      else game.dragEnd(p);
    });
    active.addEventListener('selectend',e=>{if(held?.source===e.inputSource)cancel();});
    active.addEventListener('inputsourceschange',e=>{if(held && [...e.removed].includes(held.source))cancel();});
    active.addEventListener('visibilitychange',()=>{if(active.visibilityState!=='visible'){cancel();game.suspend();}});
    space.addEventListener('reset',()=>{cancel();table=null;});
    active.addEventListener('end',()=>{cancel();game.suspend();game.setXR(false);graphics.close();session=null;button.disabled=false;},{once:true});
    const ar=active.environmentBlendMode!=='opaque';
    function render(t,frame) {
      if(session!==active)return;active.requestAnimationFrame(render);
      const pose=frame.getViewerPose(space);if(!pose || active.visibilityState !== 'visible'){cancel();return;}
      if(!table){table=tableFrom(pose.transform.matrix);graphics.place(table);}
      let point=null;
      if(held) {
        point=pointAt(frame,held.source);
        if (point === undefined || (!point && !held.indirect)) cancel();
        else if (held.indirect) point=held.start;
        else if (!held.target) game.dragMove(point);
      } else {
        const sources = Array.from(active.inputSources);
        const gaze = sources.find(source => ['gaze','transient-pointer'].includes(source.targetRayMode));
        if (gaze) point = pointAt(frame,gaze);
        else for (const source of sources) { point=pointAt(frame,source); if(point) break; }
      }
      game.cursor(point);game.frame(t);
      const index=game.state().route;
      if(index!==lastRoute){graphics.route(index);lastRoute=index;}
      if(t-lastUpload>=1000/45-1){
        try{graphics.upload();lastUpload=t;}catch{active.end().catch(()=>{});game.showNotice('星图纹理无法载入空间视图。请从本机地址或 HTTPS 打开。');return;}
      }
      gl.bindFramebuffer(gl.FRAMEBUFFER,layer.framebuffer);
      gl.clearColor(ar?0:.91,ar?0:.94,ar?0:.95,ar?0:1);
      gl.clear(gl.COLOR_BUFFER_BIT);
      for(const view of pose.views)graphics.eye(view,layer.getViewport(view));
    }
    active.requestAnimationFrame(render);
  }
  button.addEventListener('click',async()=>{
    if(opening || session)return;opening=true;button.disabled=true;
    try {
      if(!mode && window.OrbitHost?.openSpatial){window.OrbitHost.openSpatial();return;}
      if(!mode)return;
      const active=await navigator.xr.requestSession(mode,{optionalFeatures:['hand-tracking']});
      session=active;
      try{await present(active);}catch(error){await active.end().catch(()=>{});session=null;game.setXR(false);throw error;}
    } catch(error){game.showNotice(error.name==='NotAllowedError'?'空间模式未获许可，你可以继续在窗口投递。':'当前环境无法开启空间桌面，你可以继续在窗口投递。');}
    finally{opening=false;button.disabled=!!session;}
  });
  window.OrbitXR={exit(){return session?.end();}};
  (async()=>{
    if(navigator.xr) {
      for(const candidate of ['immersive-ar','immersive-vr']){
        try{if(await navigator.xr.isSessionSupported(candidate)){mode=candidate;break;}}catch{/* The host may offer 2D only. */}
      }
    }
    button.hidden=!(mode||window.OrbitHost?.openSpatial);
    if(new URLSearchParams(location.search).get('xr')==='1') {
      game.showNotice(mode?'点击「空间桌面」进入当前邮路。':'此浏览器可在普通窗口操作星图。');
    }
  })();
})();
