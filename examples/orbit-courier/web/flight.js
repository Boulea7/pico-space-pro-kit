/* The preview, replay records and live flight all use this fixed-step model. */
(function (root) {
  'use strict';
  const width = 1024, height = 600, step = 1 / 120;
  const routes = [
    {
      name: ['潮汐港', 'Tide Harbour'], legend: ['近月邮线', 'Lunar post'],
      tip: ['拖动校准航线，让虚线穿过空间站的接收环。', 'Drag to aim. Thread the dotted course through the receiving ring.'],
      from: { x: 133, y: 404 }, to: { x: 890, y: 121, radius: 25 }, aim: { angle: -28, speed: 160 },
      bodies: [{ id: 'selene', kind: 'moon', x: 475, y: 338, radius: 61, mu: 310000 }],
    },
    {
      name: ['双星潮汐', 'Binary Crossing'], legend: ['双引力航段', 'Gravity assist'],
      tip: ['冰星会把邮船拉向下方。试着从它的上沿掠过。', 'Skim above the ice world. Its pull bends your course toward the station.'],
      from: { x: 128, y: 170 }, to: { x: 850, y: 399, radius: 23 }, aim: { angle: -17, speed: 111 },
      bodies: [{ id: 'nix', kind: 'ice', x: 396, y: 215, radius: 51, mu: 475000 }, { id: 'ember', kind: 'rock', x: 695, y: 408, radius: 69, mu: 290000 }],
    },
    {
      name: ['晨昏接力', 'Terminator Run'], legend: ['移动接收站', 'Moving receiver'],
      tip: ['接收站在巡航。航线末端的小环标出同一时刻的交会位置。', 'The station is moving. The small end ring predicts where it will be at that instant.'],
      from: { x: 150, y: 433 }, to: { x: 854, y: 143, radius: 20, driftX: 15, driftY: 22, omega: 0.92 }, aim: { angle: -7, speed: 110 },
      bodies: [{ id: 'lyra', kind: 'gas', x: 392, y: 315, radius: 54, mu: 310000 }, { id: 'mira', kind: 'moon', x: 633, y: 185, radius: 39, mu: 125000 }, { id: 'io', kind: 'sun', x: 725, y: 435, radius: 58, mu: 280000 }],
    },
  ];
  function station(route, time) {
    const a = route.to;
    if (!a.omega) return { x: a.x, y: a.y };
    return { x: a.x + a.driftX * Math.sin(time * a.omega), y: a.y + a.driftY * Math.sin(time * a.omega * 0.73) };
  }
  function start(route, aim) {
    const a = aim.angle * Math.PI / 180;
    return { x: route.from.x, y: route.from.y, vx: aim.speed * Math.cos(a), vy: aim.speed * Math.sin(a), tick: 0, state: 'flight', minRange: Infinity };
  }
  function pointToSegment(dx, dy, sx, sy) {
    const l2 = sx * sx + sy * sy;
    const t = l2 > 0 ? Math.max(0, Math.min(1, -(dx * sx + dy * sy) / l2)) : 0;
    return Math.hypot(dx + t * sx, dy + t * sy);
  }
  function advance(route, p) {
    if (p.state !== 'flight') return;
    let ax = 0, ay = 0;
    for (const body of route.bodies) {
      const x = body.x - p.x, y = body.y - p.y;
      const d2 = x*x + y*y + 196;
      const f = body.mu / (d2 * Math.sqrt(d2)); ax += x*f; ay += y*f;
    }
    const ox = p.x, oy = p.y;
    p.vx += ax*step; p.vy += ay*step;
    const dx = p.vx*step, dy = p.vy*step;
    p.x += dx; p.y += dy; p.tick++;
    const mark = station(route, p.tick*step);
    p.minRange = Math.min(p.minRange, Math.hypot(p.x-mark.x,p.y-mark.y));
    const prev = station(route,(p.tick-1)*step);
    if (pointToSegment(ox-prev.x,oy-prev.y,dx+prev.x-mark.x,dy+prev.y-mark.y) <= route.to.radius) { p.state = 'docked'; return; }
    if (route.bodies.some(b => pointToSegment(ox-b.x, oy-b.y, dx, dy) <= b.radius + 4)) p.state = 'impact';
    else if (p.x < -12 || p.x > width+12 || p.y < -12 || p.y > height+12 || p.tick >= 12/step) p.state = 'lost';
  }
  function predict(route, aim) {
    const p = start(route, aim), points = [{x:p.x,y:p.y}];
    while (p.state === 'flight') {
      advance(route,p);
      if (p.tick % 5 === 0 || p.state !== 'flight') points.push({x:p.x,y:p.y});
    }
    return { points, end:p, target:station(route,p.tick*step) };
  }
  function aimFromPull(dx,dy) {
    const angle=Math.atan2(-dy,-dx) * 180/Math.PI;
    return { angle: Math.round(angle) || 0, speed: Math.max(55,Math.min(240,Math.round(Math.hypot(dx,dy)*1.68))) };
  }
  const api = {width,height,step,routes,station,start,advance,predict,aimFromPull};
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  root.OrbitFlight=api;
})(globalThis);
