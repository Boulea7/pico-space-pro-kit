import { renderScene, drawMotif, metrics } from './scenery.mjs';
import { clamp, nudges } from './model.mjs';
// Each eye sees its own off-axis projection on the fixed diorama window.
// The XR compositor applies that eye's real view and projection matrices to the window corners.
const vs =
  'attribute vec3 aPos;attribute vec2 aUV;uniform mat4 uView,uProj;varying vec2 uv;void main(){uv=aUV;gl_Position=uProj*uView*vec4(aPos,1.0);}';
const fs =
  'precision mediump float;uniform sampler2D tex;varying vec2 uv;void main(){gl_FragColor=texture2D(tex,uv);}';
function shader(gl, type, source) {
  const obj = gl.createShader(type);
  gl.shaderSource(obj, source);
  gl.compileShader(obj);
  if (!gl.getShaderParameter(obj, gl.COMPILE_STATUS)) {
    gl.deleteShader(obj);
    throw new Error('Could not prepare diorama');
  }
  return obj;
}
export async function runXR(session, game) {
  const surface = document.createElement('canvas'),
    gl = surface.getContext('webgl', { xrCompatible: true, alpha: false, antialias: false });
  if (!gl) throw new Error('WebGL unavailable');
  await gl.makeXRCompatible();
  const layer = new XRWebGLLayer(session, gl, { antialias: false, framebufferScaleFactor: 0.8 });
  session.updateRenderState({ baseLayer: layer, depthNear: 0.05, depthFar: 12 });
  const ref = await session.requestReferenceSpace('local');
  const program = gl.createProgram(),
    shaders = [shader(gl, gl.VERTEX_SHADER, vs), shader(gl, gl.FRAGMENT_SHADER, fs)];
  shaders.forEach((s) => gl.attachShader(program, s));
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) throw new Error('Program unavailable');
  gl.useProgram(program);
  const buffer = gl.createBuffer(),
    pos = gl.getAttribLocation(program, 'aPos'),
    uv = gl.getAttribLocation(program, 'aUV'),
    uView = gl.getUniformLocation(program, 'uView'),
    uProj = gl.getUniformLocation(program, 'uProj');
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.enableVertexAttribArray(pos);
  gl.enableVertexAttribArray(uv);
  gl.vertexAttribPointer(pos, 3, gl.FLOAT, false, 20, 0);
  gl.vertexAttribPointer(uv, 2, gl.FLOAT, false, 20, 12);
  gl.uniform1i(gl.getUniformLocation(program, 'tex'), 0);
  gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
  const w = 840,
    h = 480,
    unit = 0.205,
    boardDistance = 4 * unit;
  const motifs = new Map();
  const m = metrics(w, h);
  const samples = new Map();
  const barY = h - 74;
  const cells = [
    {id:'left', label:'←'}, {id:'right', label:'→'}, {id:'up', label:'↑'}, {id:'down', label:'↓'},
    {id:'act', label:'拍摄'}, {id:'album', label:'窗口相册'},
  ];
  const cellWidth = w / cells.length;
  let barBounds, pressed = null, hover = '', albumRequested = false;
  let center,
    anchor,
    initial,
    latest,
    feedback = '',
    feedbackUntil = 0,
    ended = false;
  function place(t) {
    const mat = t.matrix;
    const yaw = Math.atan2(mat[8], mat[10]),
      right = [Math.cos(yaw), 0, -Math.sin(yaw)],
      back = [Math.sin(yaw), 0, Math.cos(yaw)],
      p = t.position;
    center = [p.x, p.y, p.z];
    anchor = { right, back };
    initial = game.eye();
    const physical = (x, y) =>
      [0, 1, 2].map((k) => center[k] + right[k] * x + (k === 1 ? y : 0) - back[k] * boardDistance);
    const cx = ((w / 2 - m.x) * unit) / m.k,
      cy = ((m.y - h / 2) * unit) / m.k;
    const left = cx - ((w / 2) * unit) / m.k,
      rightX = cx + ((w / 2) * unit) / m.k,
      bottom = cy - ((h / 2) * unit) / m.k,
      top = cy + ((h / 2) * unit) / m.k;
    barBounds = {left, top, width:rightX-left, height:top-bottom};
    const verts = [
      [left, bottom, 0, 0],
      [rightX, bottom, 1, 0],
      [left, top, 0, 1],
      [rightX, top, 1, 1],
    ].flatMap(([x, y, u, v]) => [...physical(x, y), u, v]);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(verts), gl.STATIC_DRAW);
  }
  function headEye(t) {
    const p = t.position,
      dx = p.x - center[0],
      dy = p.y - center[1],
      dz = p.z - center[2],
      init = initial;
    return [
      clamp(init[0] + (dx * anchor.right[0] + dz * anchor.right[2]) / unit, -1.55, 1.55),
      clamp(init[1] + dy / unit, -1.13, 1.13),
      clamp((init[2] || 0) + (dx * anchor.back[0] + dz * anchor.back[2]) / unit, -1.25, 1.25),
    ];
  }
  function makeSample() {
    const c = document.createElement('canvas');
    c.width = w;
    c.height = h;
    const tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
    return { c, tex, key: '' };
  }
  // Intersect the event's own pose with the same physical plane used to draw both eyes.
  function target(frame, source) {
    if (!center || !latest || session.visibilityState !== 'visible') return null;
    const pose = frame.getPose(source.targetRaySpace, ref);
    if (!pose) return null;
    const m = pose.transform.matrix;
    const origin = [m[12]-center[0], m[13]-center[1], m[14]-center[2]];
    const ray = [-m[8],-m[9],-m[10]];
    const dot = (a,b) => a[0]*b[0]+a[1]*b[1]+a[2]*b[2];
    const dz = dot(ray,anchor.back);
    if (dz >= -.0001) return '';
    const t = (-boardDistance-dot(origin,anchor.back))/dz;
    if (t <= 0) return '';
    const x = (dot(origin,anchor.right) + t*dot(ray,anchor.right) - barBounds.left) / barBounds.width * w;
    const y = (barBounds.top-origin[1]-t*ray[1]) / barBounds.height * h;
    if (x < 0 || x >= w || y < 0 || y > h) return '';
    const id = y >= barY ? cells[Math.floor(x/cellWidth)].id : 'act';
    return game.captured() && nudges[id] ? '' : id;
  }
  function select(event) {
    const gesture = pressed;
    if (!gesture || gesture.source !== event.inputSource) return;
    pressed = null;
    const id = target(event.frame,event.inputSource);
    if (id === null || (gesture.id !== id && !['transient-pointer','gaze'].includes(event.inputSource.targetRayMode))) return;
    game.cue();
    if (gesture.id === 'album') { albumRequested = true; void session.end(); return; }
    const nudge = nudges[gesture.id];
    if (nudge) {
      const next = [clamp(latest[0]+nudge[0], -1.55, 1.55), clamp(latest[1]+nudge[1], -1.13, 1.13), latest[2]];
      initial[0] += next[0]-latest[0];
      initial[1] += next[1]-latest[1];
      latest = next;
      feedbackUntil = 0;
      return;
    }
    const action = game.act(latest);
    if (action === 'saved') feedback = '已收进相册 · 再选择看侧面';
    else if (action === 'miss') feedback = game.hint(latest);
    else if (action === 'side') feedback = '三件散物 · 再选择换景';
    else {
      feedback = '';
      center = null;
    }
    feedbackUntil = performance.now() + 2200;
  }
  session.addEventListener('selectstart', event => {
    if (pressed) return;
    const id = target(event.frame,event.inputSource);
    if (id) pressed = {id, source:event.inputSource};
  });
  session.addEventListener('selectend', event => { if (pressed?.source === event.inputSource) pressed = null; });
  session.addEventListener('inputsourceschange', event => { if (event.removed.includes(pressed?.source)) pressed = null; });
  session.addEventListener('visibilitychange', () => { pressed = null; hover = ''; latest = null; });
  ref.addEventListener('reset', () => { center = null; latest = null; pressed = null; });
  session.addEventListener('select', select);
  session.addEventListener(
    'end',
    () => {
      ended = true;
      session.removeEventListener('select', select);
      for (const s of samples.values()) gl.deleteTexture(s.tex);
      gl.deleteBuffer(buffer);
      gl.deleteProgram(program);
      shaders.forEach((s) => gl.deleteShader(s));
      game.end(latest, albumRequested);
    },
    { once: true },
  );
  function onFrame(time, frame) {
    if (ended) return;
    session.requestAnimationFrame(onFrame);
    const pose = frame.getViewerPose(ref);
    if (!pose || session.visibilityState !== 'visible') {
      hover = ''; pressed = null;
      latest = null;
      return;
    }
    if (!center) place(pose.transform);
    latest = headEye(pose.transform);
    const sources = Array.from(session.inputSources);
    const source = pressed?.source || sources.find(s => ['gaze','transient-pointer'].includes(s.targetRayMode)) || sources[0];
    const hit = source ? target(frame,source) : null;
    if (hit === null) pressed = null;
    hover = pressed?.id || hit || '';
    gl.bindFramebuffer(gl.FRAMEBUFFER, layer.framebuffer);
    gl.clearColor(0.93, 0.95, 0.96, 1);
    gl.clear(gl.COLOR_BUFFER_BIT);
    const lv = game.level(),
      captured = game.captured(),
      side = game.turn(),
      hint =
        time < feedbackUntil
          ? feedback
          : captured
            ? side
              ? '再选择前往下一景'
              : '选择查看侧面'
            : '注视方向键微调 · 捏合拍摄';
    for (const view of pose.views) {
      if (!samples.has(view.eye)) samples.set(view.eye, makeSample());
      const sample = samples.get(view.eye),
        p = headEye(view.transform);
      const key = [
        lv.name,
        Math.round(p[0] * 130),
        Math.round(p[1] * 130),
        Math.round(p[2] * 100),
        side, captured, hover,
        hint,
      ].join('|');
      gl.activeTexture(gl.TEXTURE0);
      gl.bindTexture(gl.TEXTURE_2D, sample.tex);
      if (key !== sample.key) {
        renderScene(sample.c, w, h, lv, p, side);
        const c = sample.c.getContext('2d');
        c.fillStyle = 'rgba(255,255,255,.92)';
        c.fillRect(0, barY-34, w, h-barY+34);
        c.textBaseline = 'middle';
        c.font = '17px sans-serif';
        c.fillStyle = '#385663'; c.textAlign = 'left';
        c.fillText(lv.name + ' · ' + hint, 16, barY-17);
        cells.forEach(({id,label},index) => {
          if (captured && nudges[id]) return;
          const x = index*cellWidth+4;
          c.fillStyle = hover === id ? '#dfedf1' : '#fff';
          c.beginPath(); c.roundRect(x, barY+3, cellWidth-8, 66, 18); c.fill();
          c.strokeStyle = hover === id ? '#547f92' : '#c1d1d6'; c.lineWidth = hover === id ? 3 : 1; c.stroke();
          c.fillStyle = '#36525f'; c.textAlign = 'center'; c.font = '600 21px sans-serif';
          c.fillText(id === 'act' && captured ? (side ? '下一景' : '看侧面') : label, x+(cellWidth-8)/2, barY+37);
        });
        c.textAlign = 'left';
        if (!motifs.has(lv)) {
          const target = document.createElement('canvas');
          target.width = 78;
          target.height = 46;
          drawMotif(target, lv);
          motifs.set(lv, target);
        }
        c.fillStyle = '#eee9d2';
        c.fillRect(w - 102, 16, 84, 50);
        c.drawImage(motifs.get(lv), w - 100, 18);
        gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, sample.c);
        sample.key = key;
      }
      const vp = layer.getViewport(view);
      gl.viewport(vp.x, vp.y, vp.width, vp.height);
      gl.uniformMatrix4fv(uView, false, view.transform.inverse.matrix);
      gl.uniformMatrix4fv(uProj, false, view.projectionMatrix);
      gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
    }
  }
  session.requestAnimationFrame(onFrame);
}
