import { contourPath, worldPoint, project, levels } from './model.mjs';
const backgrounds = new Map();
const paper = typeof Image === 'undefined' ? null : new Image();
export const paperReady = paper ? new Promise(resolve => {
  paper.onload = () => { backgrounds.clear(); resolve(); };
  paper.onerror = resolve;
  paper.src = new URL('./assets/paper-grain.webp', import.meta.url);
}) : Promise.resolve();
function printGrain(ctx, width, height, opacity) {
  if (!paper?.naturalWidth) return;
  ctx.save();
  ctx.globalCompositeOperation = 'multiply';
  ctx.globalAlpha = opacity;
  ctx.fillStyle = ctx.createPattern(paper, 'repeat');
  ctx.fillRect(0, 0, width, height);
  ctx.restore();
}

const palette = (c, k) => {
  const n = parseInt(c.slice(1), 16);
  return (
    'rgb(' +
    [n >> 16, (n >> 8) & 255, n & 255].map((v) => Math.round(Math.max(0, Math.min(255, v * k)))).join(',') +
    ')'
  );
};
function random(seed) {
  return () => {
    seed = (1664525 * seed + 1013904223) >>> 0;
    return seed / 4294967296;
  };
}
function shape(ctx, points, fill) {
  contourPath(ctx, points);
  ctx.fillStyle = fill;
  ctx.fill();
}
function stroke(ctx, points, color, width = 1) {
  ctx.beginPath();
  points.forEach(([x, y], i) => (i ? ctx.lineTo(x, y) : ctx.moveTo(x, y)));
  ctx.strokeStyle = color;
  ctx.lineWidth = width;
  ctx.stroke();
}
function landscape(lv) {
  if (backgrounds.has(lv)) return backgrounds.get(lv);
  const canvas = document.createElement('canvas');
  canvas.width = 1440;
  canvas.height = 880;
  const c = canvas.getContext('2d'),
    w = canvas.width,
    h = canvas.height,
    p = lv.palette,
    rand = random(87931 + levels.indexOf(lv) * 927);
  const horizon = lv.scene === 'sea' ? 470 : lv.scene === 'port' ? 491 : 570;
  const sky = c.createLinearGradient(0, 0, 0, horizon + 170);
  sky.addColorStop(0, p[0]);
  sky.addColorStop(0.75, p[1]);
  sky.addColorStop(1, p[2]);
  c.fillStyle = sky;
  c.fillRect(0, 0, w, h);
  const sx = lv.scene === 'sea' ? 1105 : lv.scene === 'port' ? 346 : 993,
    sy = lv.scene === 'forest' ? 258 : 240;
  c.fillStyle = lv.sun;
  c.beginPath();
  c.arc(sx, sy, 58, 0, Math.PI * 2);
  c.fill();
  for (let i = 0; i < 34; i++) {
    let x = rand() * w,
      y = 90 + rand() * 220;
    c.strokeStyle = 'rgba(255,246,208,.17)';
    c.lineWidth = 0.8 + rand() * 2;
    c.beginPath();
    c.moveTo(x, y);
    c.bezierCurveTo(x + 25, y - 2, x + 40, y + 3, x + 40 + rand() * 90, y);
    c.stroke();
  }
  function ridge(base, height, color, phase, rough) {
    const points = [];
    for (let x = -10; x <= w + 20; x += 11) {
      const y =
        base +
        Math.sin(x * 0.005 + phase) * height * 0.48 +
        Math.sin(x * 0.012 + phase * 0.36) * height * 0.26 +
        Math.cos(x * 0.025 + phase * 0.7) * height * 0.11 +
        (rand() - 0.5) * rough;
      points.push([x, y]);
    }
    shape(c, [...points, [w + 20, h + 2], [-10, h + 2]], color);
    return points;
  }
  ridge(horizon - 76, 109, p[2], 1.4, 4);
  ridge(horizon - 35, 90, p[3], 4.9, 5);
  if (lv.scene !== 'forest') {
    const water = c.createLinearGradient(0, horizon, 0, h);
    water.addColorStop(0, p[2]);
    water.addColorStop(1, p[5]);
    c.fillStyle = water;
    c.fillRect(0, horizon, w, h - horizon);
    for (let i = 0; i < 365; i++) {
      const y = horizon + rand() * (h - horizon),
        x = rand() * w,
        len = 2 + rand() * 33 * ((y - horizon) / (h - horizon) + 0.2);
      stroke(
        c,
        [
          [x, y],
          [x + len, y + 0.2],
        ],
        i % 8 === 0 ? 'rgba(34,69,72,.17)' : 'rgba(248,238,198,.27)',
        0.5 + rand() * 1.3,
      );
    }
    for (let i = 0; i < 50; i++) {
      let y = horizon + i * 2.7,
        x = sx + Math.sin(i * 1.9) * i * 0.9;
      stroke(
        c,
        [
          [x - 3 - i * 0.24, y],
          [x + 8 + i * 0.38, y],
        ],
        'rgba(255,220,163,.37)',
        1 + rand() * 1.3,
      );
    }
    if (lv.scene === 'sea') {
      shape(
        c,
        [
          [0, 481],
          [98, 469],
          [146, 453],
          [183, 464],
          [257, 445],
          [309, 458],
          [377, 483],
          [449, 494],
          [0, 505],
        ],
        p[5],
      );
      shape(
        c,
        [
          [1110, 491],
          [1181, 472],
          [1210, 456],
          [1240, 466],
          [1270, 441],
          [1305, 433],
          [1365, 460],
          [1440, 451],
          [1440, 494],
        ],
        p[4],
      );
      for (let i = 0; i < 7; i++) {
        const x = 345 + i * 20 + (rand() - 0.5) * 22,
          y = 260 + (rand() - 0.5) * 32;
        c.beginPath();
        c.moveTo(x - 6, y);
        c.quadraticCurveTo(x - 3, y - 3, x, y + 1);
        c.quadraticCurveTo(x + 4, y - 4, x + 8, y - 2);
        c.strokeStyle = p[4];
        c.lineWidth = 1.4;
        c.stroke();
      }
    } else {
      for (const start of [0, 1190]) {
        c.fillStyle = p[6];
        c.fillRect(start, horizon - 7, 245, 8);
        for (let j = 0; j < 6; j++) {
          const x = start + j * 35,
            y = horizon - 9,
            r = 10 + rand() * 13;
          c.fillStyle = p[j % 2 ? 4 : 5];
          c.fillRect(x, y - r, 22, r);
          shape(
            c,
            [
              [x - 2, y - r],
              [x + 10, y - r - 8],
              [x + 24, y - r],
            ],
            p[6],
          );
        }
      }
      stroke(
        c,
        [
          [1225, horizon - 47],
          [1225, horizon - 122],
          [1294, horizon - 99],
          [1242, horizon - 100],
        ],
        p[5],
        3,
      );
      stroke(
        c,
        [
          [1280, horizon - 100],
          [1280, horizon - 72],
        ],
        p[5],
        1,
      );
    }
  } else {
    ridge(horizon + 17, 105, p[4], 8, 6);
    ridge(horizon + 68, 89, p[5], 1, 6);
    for (let i = 0; i < 100; i++) {
      const x = rand() * w,
        base = horizon + 44 + Math.sin(x * 0.012) * 19 + rand() * 34,
        ht = 7 + rand() * 23;
      shape(
        c,
        [
          [x, base - ht],
          [x + ht * 0.3, base],
          [x - ht * 0.3, base],
        ],
        p[5],
      );
    }
    ridge(horizon + 115, 98, p[6], 4, 5);
    for (let i = 0; i < 140; i++) {
      const x = rand() * w,
        y = horizon + 140 + rand() * 130;
      stroke(
        c,
        [
          [x, y],
          [x + 2, y - 2 - rand() * 9],
        ],
        'rgba(226,225,177,.17)',
        1,
      );
    }
  }
  printGrain(c, w, h, .40);
  backgrounds.set(lv, canvas);
  return canvas;
}
export function background(lv) {
  return landscape(lv);
}
export function metrics(w, h) {
  return { x: w * 0.5, y: h * 0.54, k: Math.min(w * 0.245, h * 0.395) };
}
export function renderScene(c, w, h, lv, eye, turn = 0) {
  const ctx = c.getContext('2d'),
    bg = landscape(lv);
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.clearRect(0, 0, w, h);
  const fill = Math.max(w / bg.width, h / bg.height) * 1.065,
    bw = bg.width * fill,
    bh = bg.height * fill;
  ctx.drawImage(
    bg,
    (w - bw) / 2 - eye[0] * w * 0.009 - Math.sin(turn) * w * 0.014,
    (h - bh) / 2 + eye[1] * h * 0.01,
    bw,
    bh,
  );
  const m = metrics(w, h);
  const screen = (p) => {
    const a = project(p, eye, turn);
    return [m.x + a[0] * m.k, m.y - a[1] * m.k, a[2]];
  };
  const faces = [];
  lv.pieces.forEach((outline, i) => {
    const z = lv.depths[i],
      face = outline.map((pt) => worldPoint(lv, pt, z)),
      back = face.map(([x, y, d]) => [x + 0.023, y - 0.022, d - 0.16]);
    for (let j = 0; j < face.length; j++) {
      const a = face[j],
        b = face[(j + 1) % face.length];
      const f = [a, b, back[(j + 1) % back.length], back[j]].map(screen);
      faces.push({
        p: f,
        depth: f.reduce((n, q) => n + q[2], 0) / 4,
        col: palette(lv.inks[i], 0.7),
        edge: false,
      });
    }
    const pts = face.map(screen);
    faces.push({
      p: pts,
      depth: pts.reduce((n, q) => n + q[2], 0) / pts.length - 0.002,
      col: lv.inks[i],
      edge: true,
      i,
    });
  });
  faces.sort((a, b) => b.depth - a.depth);
  for (const f of faces) {
    shape(ctx, f.p, f.col);
    if (!f.edge) continue;
    ctx.save();
    ctx.clip();
    const xy = f.p;
    const minx = Math.min(...xy.map((p) => p[0])),
      maxx = Math.max(...xy.map((p) => p[0])),
      miny = Math.min(...xy.map((p) => p[1])),
      maxy = Math.max(...xy.map((p) => p[1]));
    const gr = ctx.createLinearGradient(minx, miny, maxx, maxy + 1);
    gr.addColorStop(0, 'rgba(255,250,198,.17)');
    gr.addColorStop(0.59, 'rgba(255,250,198,0)');
    gr.addColorStop(1, 'rgba(12,32,29,.11)');
    ctx.fillStyle = gr;
    ctx.fillRect(minx - 1, miny - 1, maxx - minx + 2, maxy - miny + 2);
    const step = Math.max(5, m.k * 0.035);
    for (let n = miny - maxx; n < maxy - minx; n += step) {
      stroke(
        ctx,
        [
          [minx, n + minx],
          [maxx, n + maxx],
        ],
        'rgba(249,239,190,.095)',
        Math.max(0.8, m.k * 0.003),
      );
    }
    ctx.restore();
    ctx.lineWidth = Math.max(0.7, m.k * 0.004);
    ctx.strokeStyle = 'rgba(241,228,174,.44)';
    contourPath(ctx, f.p);
    ctx.stroke();
  }
}
export function drawMotif(canvas, lv) {
  const c = canvas.getContext('2d'),
    w = canvas.width,
    h = canvas.height;
  c.setTransform(1, 0, 0, 1, 0, 0);
  c.clearRect(0, 0, w, h);
  const k = Math.min(w * 0.34, h * 0.49);
  for (const p of lv.pieces)
    shape(
      c,
      p.map(([x, y]) => [w * 0.5 + x * k, h * 0.53 - y * k]),
      lv.color,
    );
}
export function postcard(lv, record) {
  const card = document.createElement('canvas');
  card.width = 1600;
  card.height = 1000;
  const ctx = card.getContext('2d');
  ctx.fillStyle = '#ffffff';
  ctx.fillRect(0, 0, 1600, 1000);
  printGrain(ctx, 1600, 1000, .55);
  const art = document.createElement('canvas');
  art.width = 1504;
  art.height = 774;
  renderScene(art, art.width, art.height, lv, record.eye);
  ctx.drawImage(art, 48, 48);
  ctx.fillStyle = '#243934';
  ctx.font = '600 56px "Songti SC","Noto Serif CJK SC",serif';
  ctx.fillText(lv.name, 52, 900);
  ctx.font = '27px Georgia,serif';
  ctx.fillText(lv.en, 54, 946);
  ctx.textAlign = 'right';
  ctx.font = '26px system-ui,sans-serif';
  ctx.fillText('借景邮票　' + record.date, 1546, 925);
  return card;
}
