const canvas = document.querySelector('#xr-canvas')
const status = document.querySelector('#status')
const matrix = document.querySelector('#matrix')
const logEl = document.querySelector('#log')
const exit = document.querySelector('#btn-exit')
const retry = document.querySelector('#btn-probe')
const modes = [
  { key: 'immersive-ar', label: '透视模式', button: document.querySelector('#btn-ar') },
  { key: 'immersive-vr', label: '虚拟现实', button: document.querySelector('#btn-vr') },
  { key: 'inline', label: '页面内显示' },
]
let activeSession
let exitSession
let busy = false
let supported = new Set()

function report(message) {
  status.textContent = message
  const stamp = new Date().toLocaleTimeString('zh-CN')
  logEl.textContent = ('[' + stamp + '] ' + message + '\n' + logEl.textContent).slice(0, 4096)
}

function updateButtons() {
  retry.disabled = busy || Boolean(activeSession)
  for (const { key, button } of modes) {
    if (button) button.disabled = busy || Boolean(activeSession) || !supported.has(key)
  }
  exit.hidden = !activeSession
}

async function probe() {
  if (busy || activeSession) return
  busy = true
  supported.clear()
  updateButtons()
  matrix.replaceChildren()
  try {
    if (!window.isSecureContext || !navigator.xr) {
      report(window.isSecureContext
        ? '此浏览器未提供 WebXR。请用支持 WebXR 的头显浏览器打开。'
        : '请用 HTTPS 或 localhost 打开此页面，再检测空间模式。')
      return
    }
    for (const mode of modes) {
      const available = await navigator.xr.isSessionSupported(mode.key).catch(() => false)
      if (available) supported.add(mode.key)
      const row = document.createElement('div')
      const label = document.createElement('dt')
      const value = document.createElement('dd')
      label.textContent = mode.label
      value.textContent = available ? '支持' : '未提供'
      row.append(label, value)
      matrix.append(row)
    }
    report(supported.has('immersive-ar') || supported.has('immersive-vr')
      ? '可进入支持的空间模式。' : '当前设备没有可用的沉浸模式。')
  } finally {
    busy = false
    updateButtons()
  }
}

// Each face has its own luminance so the untextured cube is legible in passthrough.
function cubeRenderer(gl) {
  const faces = [
    [[0,1,3,2], .38], [[4,6,7,5], .62], [[0,4,5,1], .45],
    [[2,3,7,6], .91], [[0,2,6,4], .53], [[1,5,7,3], .76],
  ]
  const corners = Array.from({ length: 8 }, (_, i) =>
    [(i & 1) ? .09 : -.09, (i & 2) ? .09 : -.09, (i & 4) ? .09 : -.09])
  const vertices = []
  for (const [indices, shade] of faces) {
    for (const i of [0,1,2,0,2,3]) vertices.push(...corners[indices[i]], shade)
  }
  const shaders = []
  const program = gl.createProgram()
  const buffer = gl.createBuffer()
  function dispose() {
    gl.deleteBuffer(buffer)
    gl.deleteProgram(program)
    for (const shader of shaders) gl.deleteShader(shader)
  }
  function attach(type, code) {
    const shader = gl.createShader(type)
    shaders.push(shader)
    gl.shaderSource(shader, code)
    gl.compileShader(shader)
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) throw Error(gl.getShaderInfoLog(shader))
    gl.attachShader(program, shader)
  }

  try {
    attach(gl.VERTEX_SHADER, `
      attribute vec3 point; attribute float shade;
      uniform mat4 projection, view, model; varying float light;
      void main() { light = shade; gl_Position = projection * view * model * vec4(point, 1.0); }
    `)
    attach(gl.FRAGMENT_SHADER, `
      precision mediump float; varying float light;
      void main() { gl_FragColor = vec4(vec3(0.78, 0.86, 0.84) * light, 1.0); }
    `)
    gl.linkProgram(program)
    if (!gl.getProgramParameter(program, gl.LINK_STATUS)) throw Error(gl.getProgramInfoLog(program))
    gl.useProgram(program)
    gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(vertices), gl.STATIC_DRAW)
    const point = gl.getAttribLocation(program, 'point')
    const shade = gl.getAttribLocation(program, 'shade')
    gl.enableVertexAttribArray(point)
    gl.enableVertexAttribArray(shade)
    gl.vertexAttribPointer(point, 3, gl.FLOAT, false, 16, 0)
    gl.vertexAttribPointer(shade, 1, gl.FLOAT, false, 16, 12)
    gl.enable(gl.DEPTH_TEST)

    const projection = gl.getUniformLocation(program, 'projection')
    const view = gl.getUniformLocation(program, 'view')
    const model = gl.getUniformLocation(program, 'model')
    let placed = false
    function draw(pose, layer, opaque) {
      gl.bindFramebuffer(gl.FRAMEBUFFER, layer.framebuffer)
      gl.clearColor(opaque ? .12 : 0, opaque ? .14 : 0, opaque ? .13 : 0, opaque ? 1 : 0)
      gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
      if (!pose) return
      if (!placed) {
        // Place the cube once in front of the initial viewer, keeping it fixed as the head moves.
        const m = pose.transform.matrix
        const { x, y, z } = pose.transform.position
        const angle = .48
        const c = Math.cos(angle), s = Math.sin(angle)
        gl.uniformMatrix4fv(model, false, new Float32Array([
          c,0,-s,0, 0,1,0,0, s,0,c,0, x-m[8],y-m[9]-.08,z-m[10],1,
        ]))
        placed = true
      }
      for (const eye of pose.views) {
        const rect = layer.getViewport(eye)
        gl.viewport(rect.x, rect.y, rect.width, rect.height)
        gl.uniformMatrix4fv(projection, false, eye.projectionMatrix)
        gl.uniformMatrix4fv(view, false, eye.transform.inverse.matrix)
        gl.drawArrays(gl.TRIANGLES, 0, 36)
      }
    }
    return { draw, dispose }
  } catch (error) {
    dispose()
    throw error
  }
}

async function start(mode) {
  if (busy || activeSession || !supported.has(mode.key)) return
  busy = true
  updateButtons()
  let session
  try {
    session = await navigator.xr.requestSession(mode.key, { optionalFeatures: ['local-floor', 'bounded-floor'] })
  } catch (error) {
    busy = false
    updateButtons()
    report('未能进入' + mode.label + '。' + (error.name === 'NotAllowedError' ? '请允许浏览器启动空间会话，然后重试。' : error.message))
    return
  }

  let renderer
  let ending = false
  let failure = ''
  const running = () => activeSession === session && !ending && !failure
  function release() {
    if (activeSession !== session) return
    canvas.removeEventListener('webglcontextlost', contextLost)
    renderer?.dispose()
    activeSession = undefined
    exitSession = undefined
    updateButtons()
    if (!failure) report('已退出空间模式。')
  }
  async function end() {
    if (activeSession !== session || ending) return
    ending = true
    try {
      await session.end()
      release()
    } catch (error) {
      if (activeSession !== session) return
      ending = false
      report((failure || '退出空间模式失败。') + '请再次选择退出。' + error.message)
    }
  }
  function fail(message) {
    if (!running()) return
    failure = message
    report(failure)
    void end()
  }
  function contextLost(event) {
    event.preventDefault()
    fail('空间渲染中断。图形上下文已丢失。')
  }

  activeSession = session
  busy = false
  exitSession = end
  session.addEventListener('end', release, { once: true })
  updateButtons()
  try {
    const gl = canvas.getContext('webgl', { alpha: true, xrCompatible: true })
    if (!gl) throw Error('WebGL 不可用')
    await gl.makeXRCompatible()
    if (!running()) return
    canvas.addEventListener('webglcontextlost', contextLost)
    const layer = new XRWebGLLayer(session, gl)
    session.updateRenderState({ baseLayer: layer })
    const reference = await session.requestReferenceSpace('bounded-floor')
      .catch(error => { if (!running()) throw error; return session.requestReferenceSpace('local-floor') })
      .catch(error => { if (!running()) throw error; return session.requestReferenceSpace('local') })
    if (!running()) return
    renderer = cubeRenderer(gl)
    const bounds = reference.boundsGeometry?.length
    report('已进入' + mode.label + (bounds ? '，安全区有 ' + bounds + ' 个顶点。' : '。'))
    const frame = (_, xrFrame) => {
      if (!running()) return
      try {
        renderer.draw(xrFrame.getViewerPose(reference), layer, session.environmentBlendMode === 'opaque')
        session.requestAnimationFrame(frame)
      } catch (error) {
        fail('空间渲染中断。' + error.message)
      }
    }
    session.requestAnimationFrame(frame)
  } catch (error) {
    fail('未能进入' + mode.label + '。' + error.message)
  }
}

for (const mode of modes) mode.button?.addEventListener('click', () => start(mode))
retry.addEventListener('click', probe)
exit.addEventListener('click', () => exitSession?.())
probe()
