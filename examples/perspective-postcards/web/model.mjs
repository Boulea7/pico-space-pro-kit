export const distance = 4;
const curve = (start, segments) => {
  const points = [start];
  for (const [a, b, end] of segments) {
    const from = points.at(-1);
    for (let i = 1; i <= 9; i++) {
      const t = i / 9,
        u = 1 - t;
      points.push(
        [0, 1].map((k) => u ** 3 * from[k] + 3 * u * u * t * a[k] + 3 * u * t * t * b[k] + t ** 3 * end[k]),
      );
    }
  }
  return points;
};
const fin = curve(
  [-0.04, 0.04],
  [
    [
      [-0.34, 0.48],
      [-0.72, 0.68],
      [-1.2, 0.67],
    ],
    [
      [-1.1, 0.36],
      [-0.96, 0.1],
      [-0.71, -0.02],
    ],
    [
      [-0.43, -0.13],
      [-0.24, -0.14],
      [-0.1, -0.26],
    ],
  ],
);
const stalk = curve(
  [-0.13, -0.15],
  [
    [
      [-0.11, -0.37],
      [-0.19, -0.55],
      [-0.36, -0.69],
    ],
    [
      [-0.17, -0.71],
      [0.11, -0.67],
      [0.28, -0.6],
    ],
    [
      [0.19, -0.43],
      [0.13, -0.24],
      [0.12, -0.13],
    ],
    [
      [0.05, -0.04],
      [-0.04, -0.04],
      [-0.13, -0.15],
    ],
  ],
);
const polygon = (...points) => points;
export const levels = [
  {
    name: '鲸落湾',
    motif: '鲸尾',
    en: 'Whalefall Bay',
    scene: 'sea',
    goal: [0.79, 0.36],
    start: [-0.54, -0.15],
    palette: ['#e7c5a1', '#c8d8cf', '#9bbcb9', '#739999', '#557f83', '#426d75', '#355d67', '#2a515c'],
    sun: '#ffdea0',
    color: '#245263',
    accent: '#a4d3cd',
    inks: ['#396978', '#3f7681', '#2d5b69'],
    pieces: [fin, fin.map(([x, y]) => [-x, y]), stalk],
    depths: [-0.93, 0.49, 1.18],
  },
  {
    name: '橘帆港',
    motif: '帆船',
    en: 'Saffron Quay',
    scene: 'port',
    goal: [-0.8, -0.4],
    start: [0.53, 0.48],
    palette: ['#e6af88', '#f1d6ab', '#bdaaa1', '#a08b8a', '#8c7875', '#786967', '#63595a', '#534e57'],
    sun: '#ffe8a9',
    color: '#844737',
    accent: '#ffc994',
    inks: ['#a1543e', '#be7450', '#753f39'],
    pieces: [
      polygon([-0.08, 0.94], [-0.08, -0.13], [-1.04, -0.13]),
      polygon([0.06, 0.67], [0.88, -0.13], [0.06, -0.13]),
      polygon([-1.18, -0.22], [1.13, -0.22], [0.7, -0.62], [-0.76, -0.62]),
    ],
    depths: [0.92, -1.04, 0.09],
  },
  {
    name: '苔原谷',
    motif: '狐狸',
    en: 'Juniper Vale',
    scene: 'forest',
    goal: [0.55, -0.61],
    start: [-0.56, 0.39],
    palette: ['#abbdc3', '#eedbc0', '#b6c3ab', '#8fa799', '#718f7c', '#5c7b6a', '#496959', '#355849'],
    sun: '#f8e3af',
    color: '#92512f',
    accent: '#f1c99a',
    inks: ['#b76e3d', '#a05d39', '#c5824d'],
    pieces: [
      polygon([-1.01, 0.85], [-0.27, 0.48], [-0.67, 0.13]),
      polygon([1.01, 0.85], [0.67, 0.13], [0.27, 0.48]),
      polygon(
        [-0.65, 0.13],
        [-0.24, 0.43],
        [0.24, 0.43],
        [0.65, 0.13],
        [0.52, -0.28],
        [0, -0.75],
        [-0.52, -0.28],
      ),
    ],
    depths: [-0.85, 1.04, 0.01],
  },
];
export const clamp = (n, lo, hi) => Math.max(lo, Math.min(hi, n));
export function worldPoint(level, point, z) {
  return [
    point[0] * (1 - z / distance) + (level.goal[0] * z) / distance,
    point[1] * (1 - z / distance) + (level.goal[1] * z) / distance,
    z,
  ];
}
export function project(point, eye, turn = 0) {
  const c = Math.cos(turn),
    s = Math.sin(turn),
    cameraDistance = clamp(distance + (eye[2] || 0), 2.65, 5.45);
  const x = point[0] - eye[0] - cameraDistance * s,
    y = point[1] - eye[1],
    z = point[2] - cameraDistance * c;
  const depth = Math.max(0.25, -x * s - z * c);
  return [
    ((x * c - z * s) * cameraDistance) / depth + eye[0] * c,
    (y * cameraDistance) / depth + eye[1],
    depth,
  ];
}
// A movable landmark on each independently placed piece must register in the same framing plane.
export function errorFor(level, eye) {
  let squared = 0;
  level.pieces.forEach((outline, i) => {
    const ref = outline[0],
      actual = project(worldPoint(level, ref, level.depths[i]), eye);
    squared += (ref[0] - actual[0]) ** 2 + (ref[1] - actual[1]) ** 2;
  });
  return Math.sqrt(squared / level.pieces.length);
}
export const solved = (lv, eye) => errorFor(lv, eye) <= 0.071;
export function advice(lv, eye) {
  const d = lv.goal.map((value, i) => value - eye[i]);
  if (solved(lv, eye)) return '轮廓已合拢，可以拍摄。';
  if (Math.abs(eye[2] || 0) > 0.28 && Math.max(Math.abs(d[0]), Math.abs(d[1])) < 0.18)
    return eye[2] > 0 ? '稍微靠近景台。' : '稍微离景台远一点。';
  return Math.abs(d[0]) > Math.abs(d[1])
    ? d[0] > 0
      ? '视点向右移一点。'
      : '视点向左移一点。'
    : d[1] > 0
      ? '视点向上移一点。'
      : '视点向下移一点。';
}
export function contourPath(ctx, points) {
  ctx.beginPath();
  points.forEach(([x, y], i) => (i ? ctx.lineTo(x, y) : ctx.moveTo(x, y)));
  ctx.closePath();
}
export function localDate(date = new Date()) {
  const pad = (value) => String(value).padStart(2, '0');
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

// One pinch and one unmodified arrow press move the same distance.
export const nudges = {left: [-.085, 0], right: [.085, 0], up: [0, .085], down: [0, -.085]};
