import { levels, clamp, errorFor, solved, advice, localDate } from './model.mjs';
import { renderScene, drawMotif, postcard } from './scenery.mjs';
const $ = (id) => document.getElementById(id),
  landscape = $('landscape'),
  frame = $('frame'),
  select = $('levels');
const storage = 'perspective-postcards.album.v1';
const progressKey = 'perspective-postcards.progress.v1';
const progress = { current: 0, showingAlbum: false, drafts: {} };
try {
  const saved = JSON.parse(localStorage.getItem(progressKey));
  if (Number.isInteger(saved?.current) && saved.current >= 0 && saved.current < levels.length) {
    progress.current = saved.current;
    progress.showingAlbum = saved.showingAlbum === true;
    for (let i = 0; i < levels.length; i++) {
      const position = saved.drafts?.[i];
      if (
        Array.isArray(position) &&
        position.length === 2 &&
        position.every(Number.isFinite) &&
        Math.abs(position[0]) <= 1.55 &&
        Math.abs(position[1]) <= 1.13
      )
        progress.drafts[i] = position;
    }
  }
} catch {}
let progressTimer = 0;
let album = {};
try {
  const saved = JSON.parse(localStorage.getItem(storage) || '{}') || {};
  for (let i = 0; i < levels.length; i++) {
    const row = saved[i];
    if (
      Array.isArray(row?.eye) &&
      (row.eye.length === 2 || row.eye.length === 3) &&
      row.eye.every(Number.isFinite) &&
      solved(levels[i], row.eye) &&
      typeof row.date === 'string' &&
      /^\d{4}-\d{2}-\d{2}$/.test(row.date)
    )
      album[i] = row;
  }
} catch {}
let current = 0,
  eye = [0, 0],
  turn = 0,
  captured = false,
  showSide = false,
  dirty = 0,
  drag = null,
  inXR = false,
  tween = 0;
const undoStack = [];
const albumDialog = $('album-dialog');
const stage = () => levels[current],
  getRecord = () => album[current];
levels.forEach((lv, i) => {
  const option = document.createElement('option');
  option.value = i;
  option.textContent = lv.name;
  select.append(option);
});
function state(message) {
  $('state').textContent = message;
}
function persistProgress() {
  clearTimeout(progressTimer);
  progressTimer = 0;
  progress.current = current;
  progress.showingAlbum = captured;
  if (!captured) progress.drafts[current] = [...eye];
  try {
    localStorage.setItem(progressKey, JSON.stringify(progress));
  } catch {}
}
function updateReplay() {
  const [startX, startY] = stage().start;
  $('replay').hidden = !captured && eye[0] === startX && eye[1] === startY;
  $('replay').textContent = captured ? '重新取景' : '重置视点';
}
function updateButtons() {
  $('hint').hidden = captured;
  $('undo').hidden = captured || undoStack.length === 0;
  $('shutter').hidden = captured;
  $('side').hidden = !captured;
  $('export').hidden = !captured;
  $('next').hidden = !captured;
  updateReplay();
  $('side').textContent = showSide ? '回到正面' : '看侧面';
  $('next').textContent = current === levels.length - 1 ? '回到第一张' : '下一张';
  $('album').textContent = '已收集 ' + Object.keys(album).length + ' / ' + levels.length;
  $('instructions').textContent = captured
    ? '正面留作明信片，侧面揭晓散件的位置。'
    : '拖动或按方向键移动视点，空格拍摄。';
}
function paint() {
  dirty = 0;
  const rect = frame.getBoundingClientRect();
  const scale = Math.min(window.devicePixelRatio || 1, 1.7, 1740 / Math.max(1, rect.width));
  const w = Math.max(2, Math.round(rect.width * scale)),
    h = Math.max(2, Math.round(rect.height * scale));
  if (landscape.width !== w || landscape.height !== h) {
    landscape.width = w;
    landscape.height = h;
  }
  renderScene(landscape, w, h, stage(), eye, turn);
}
function draw() {
  if (!dirty) dirty = requestAnimationFrame(paint);
}
function remember(position) {
  undoStack.push([...position]);
  if (undoStack.length > 60) undoStack.shift();
  $('undo').hidden = false;
}
function undo() {
  if (captured || !undoStack.length) return;
  const previous = undoStack.pop();
  move(previous[0], previous[1]);
  $('undo').hidden = !undoStack.length;
  state('已撤销。' + advice(stage(), eye));
  frame.focus({ preventScroll: true });
}
function move(x, y, record = false) {
  if (captured || inXR) return;
  const next = [clamp(x, -1.55, 1.55), clamp(y, -1.13, 1.13)];
  if (next[0] === eye[0] && next[1] === eye[1]) return;
  if (record) remember(eye);
  eye = next;
  updateReplay();
  if (record) persistProgress();
  else if (!progressTimer) progressTimer = setTimeout(persistProgress, 160);
  const err = errorFor(stage(), eye);
  if (solved(stage(), eye)) state('轮廓合拢了，可以拍摄。');
  else if (err < 0.17) state('接近了，把边缘再靠拢一点。');
  else state('寻找' + stage().motif + '的轮廓。');
  draw();
}
function load(i, restart = false, openSaved = false) {
  if (progressTimer) persistProgress();
  cancelAnimationFrame(tween);
  undoStack.length = 0;
  current = clamp(i, 0, levels.length - 1);
  select.value = String(current);
  const lv = stage();
  if (restart) delete progress.drafts[current];
  const draft = !openSaved && progress.drafts[current];
  captured = Boolean(getRecord()) && !restart && !draft;
  eye = [...(captured ? getRecord().eye : draft || lv.start)];
  turn = 0;
  showSide = false;
  $('number').textContent = String(current + 1).padStart(2, '0') + ' / 03';
  $('location').textContent = lv.name;
  $('goal').textContent = '寻找' + lv.motif;
  drawMotif($('target'), lv);
  const resumed = draft && (eye[0] !== lv.start[0] || eye[1] !== lv.start[1]);
  state(captured ? '这张明信片已收入相册。' : resumed ? '继续上次的构图。' : '寻找' + lv.motif + '的轮廓。');
  persistProgress();
  updateButtons();
  draw();
}
function snap(position = eye) {
  if (captured) return false;
  if (!solved(stage(), position)) {
    state(advice(stage(), position));
    return false;
  }
  eye = [...position];
  captured = true;
  album[current] = { eye: [...eye], date: localDate() };
  delete progress.drafts[current];
  persistProgress();
  try {
    localStorage.setItem(storage, JSON.stringify(album));
  } catch {}
  state(stage().name + '已收入相册。');
  updateButtons();
  draw();
  return true;
}
function reveal() {
  if (!captured) return;
  showSide = !showSide;
  const from = turn,
    to = showSide ? 0.95 : 0;
  cancelAnimationFrame(tween);
  const start = performance.now(),
    duration = matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 520;
  function tick(now) {
    const n = duration ? Math.min(1, (now - start) / duration) : 1;
    turn = from + (to - from) * n * n * (3 - 2 * n);
    draw();
    if (n < 1) tween = requestAnimationFrame(tick);
  }
  tween = requestAnimationFrame(tick);
  state(showSide ? '侧面看，三件散物前后错开。' : '正面构图。');
  updateButtons();
}
function exportCard() {
  if (!getRecord()) return;
  const place = stage();
  const q = postcard(place, getRecord());
  if (window.PostcardHost) {
    window.PostcardHost.savePostcard(q.toDataURL('image/png').split(',')[1], current);
    return;
  }
  q.toBlob((blob) => {
    if (!blob) {
      state('生成失败，请再试一次。');
      return;
    }
    const url = URL.createObjectURL(blob),
      a = document.createElement('a');
    a.href = url;
    a.download = '借景邮票-' + place.name + '.png';
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 15000);
    state('明信片已生成。');
  }, 'image/png');
}
frame.addEventListener('pointerdown', (e) => {
  if (captured || e.button !== 0 || drag) return;
  frame.focus({ preventScroll: true });
  drag = { id: e.pointerId, x: e.clientX, y: e.clientY, eye: [...eye] };
  frame.setPointerCapture(e.pointerId);
});
frame.addEventListener('pointermove', (e) => {
  if (!drag || e.pointerId !== drag.id) return;
  if (!drag.moved && (e.clientX !== drag.x || e.clientY !== drag.y)) {
    remember(drag.eye);
    drag.moved = true;
  }
  const size = Math.min(frame.clientWidth, frame.clientHeight);
  move(drag.eye[0] + ((e.clientX - drag.x) / size) * 2.5, drag.eye[1] - ((e.clientY - drag.y) / size) * 2.5);
});
const release = (e) => {
  if (drag && e.pointerId === drag.id) {
    drag = null;
    if (!captured) persistProgress();
  }
};
frame.addEventListener('pointerup', release);
frame.addEventListener('pointercancel', release);
frame.addEventListener('lostpointercapture', release);
document.addEventListener('keydown', (e) => {
  if (inXR || albumDialog.open || e.altKey || e.target.closest('select,input')) return;
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && undoStack.length && !captured) {
    e.preventDefault();
    undo();
    return;
  }
  if (e.ctrlKey || e.metaKey) return;
  const v = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] }[e.key];
  if (v) {
    e.preventDefault();
    const step = e.shiftKey ? 0.21 : 0.085;
    move(eye[0] + v[0] * step, eye[1] + v[1] * step, true);
  } else if (e.code === 'Space' && !e.target.closest('button')) {
    e.preventDefault();
    if (captured) reveal();
    else snap();
  }
});
function openAlbum() {
  const grid = $('album-grid');
  grid.replaceChildren();
  $('album-empty').hidden = Object.keys(album).length > 0;
  for (const [index, record] of Object.entries(album)) {
    const level = levels[Number(index)];
    const card = document.createElement('button');
    const thumbnail = document.createElement('canvas');
    thumbnail.width = 300;
    thumbnail.height = 168;
    thumbnail.setAttribute('aria-hidden', 'true');
    renderScene(thumbnail, thumbnail.width, thumbnail.height, level, record.eye, 0);
    const name = document.createElement('strong');
    name.textContent = level.name;
    const date = document.createElement('time');
    date.dateTime = record.date;
    date.textContent = record.date;
    card.append(thumbnail, name, date);
    card.onclick = () => {
      albumDialog.close();
      load(Number(index), false, true);
      $('export').focus({ preventScroll: true });
    };
    grid.append(card);
  }
  albumDialog.showModal();
}
$('undo').onclick = undo;
$('open-album').onclick = openAlbum;
$('close-album').onclick = () => albumDialog.close();
$('hint').onclick = () => state(advice(stage(), eye));
$('shutter').onclick = () => snap();
$('side').onclick = reveal;
$('export').onclick = exportCard;
$('next').onclick = () => {
  load((current + 1) % levels.length);
  frame.focus();
};
$('replay').onclick = () => {
  load(current, true);
  frame.focus();
};
select.onchange = () => load(Number(select.value));
new ResizeObserver(draw).observe(frame);
const rawLevel = new URLSearchParams(location.search).get('level');
const requested = rawLevel !== null ? Number(rawLevel) : -1;
if (Number.isInteger(requested) && requested >= 0 && requested < levels.length) load(requested);
else load(progress.current, false, progress.showingAlbum);
window.addEventListener('pagehide', persistProgress);
document.addEventListener('visibilitychange', () => {
  if (document.hidden) persistProgress();
});
const xrButton = $('enter-xr');
async function setupXR() {
  let supported = false;
  try {
    supported = Boolean(await navigator.xr?.isSessionSupported('immersive-vr'));
  } catch {}
  if (!supported && !window.PostcardHost) return;
  xrButton.hidden = false;
  xrButton.textContent = supported ? '空间取景' : '用空间浏览器打开';
  xrButton.onclick = async () => {
    if (!supported) {
      window.PostcardHost?.openInBrowser(current);
      return;
    }
    xrButton.disabled = true;
    try {
      const session = await navigator.xr.requestSession('immersive-vr', {
        optionalFeatures: ['local-floor'],
      });
      try {
        const { runXR } = await import('./xr.mjs');
        inXR = true;
        await runXR(session, {
          level: stage,
          eye: () => [...eye],
          captured: () => captured,
          turn: () => (showSide ? 0.95 : 0),
          hint: (p) => (solved(stage(), p) ? '轮廓合拢 · 选择拍摄' : advice(stage(), p)),
          act: (p) => {
            if (!captured) {
              return snap(p) ? 'saved' : 'miss';
            }
            if (!showSide) {
              reveal();
              return 'side';
            }
            load((current + 1) % levels.length);
            return 'next';
          },
          end: (lastHeadPosition) => {
            if (!captured && lastHeadPosition) {
              eye = lastHeadPosition.slice(0, 2);
              persistProgress();
              updateReplay();
            }
            inXR = false;
            xrButton.disabled = false;
            draw();
          },
        });
      } catch (err) {
        await session.end().catch(() => {});
        throw err;
      }
    } catch {
      inXR = false;
      xrButton.disabled = false;
      state('空间取景未启动，可继续在窗口取景。');
    }
  };
}
setupXR();
if ('serviceWorker' in navigator && window.isSecureContext && !window.PostcardHost)
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('./sw.js').catch(() => {});
  });
