/* Orbit Courier's field, instruments and spacecraft. All dimensions use board units. */
(() => {
  'use strict';

  const TAU = Math.PI * 2;
  const atlasCell = 288;
  const planets = Object.freeze({ moon: 0, ice: 1, gas: 2, sun: 3, rock: 4 });
  const safeColor = { moon: '#c4bfb2', ice: '#a8d3ca', gas: '#dbc4a3', sun: '#f2b375', rock: '#c89573' };
  const atlas = new Image();
  const scriptLocation = document.currentScript?.src || document.baseURI;
  atlas.src = new URL('assets/planet-atlas.webp', scriptLocation).href;
  const relayDish = new Image();
  relayDish.src = new URL('assets/relay-dish.webp', scriptLocation).href;
  const boardCache = new Map();

  function randomGenerator(seed) {
    return () => {
      seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
      return seed / 4294967296;
    };
  }

  function linear(ctx, x1, y1, x2, y2, stops) {
    const paint = ctx.createLinearGradient(x1, y1, x2, y2);
    for (const [at, color] of stops) paint.addColorStop(at, color);
    return paint;
  }

  function litMetal(ctx, angle, radius, stops) {
    const a = -Math.PI * 0.75 - angle;
    const x = Math.cos(a)*radius, y = Math.sin(a)*radius;
    return linear(ctx,x,y,-x,-y,stops);
  }

  function radial(ctx, x, y, radius, stops) {
    const paint = ctx.createRadialGradient(x, y, 0, x, y, radius);
    for (const [at, color] of stops) paint.addColorStop(at, color);
    return paint;
  }

  function ellipse(ctx, x, y, rx, ry, rotation = 0, start = 0, end = TAU) {
    ctx.beginPath();
    ctx.ellipse(x, y, rx, ry, rotation, start, end);
  }

  function panel(ctx, points, paint, seam) {
    ctx.beginPath();
    ctx.moveTo(points[0][0], points[0][1]);
    for (let i = 1; i < points.length; i++) ctx.lineTo(points[i][0], points[i][1]);
    ctx.closePath();
    ctx.fillStyle = paint;
    ctx.fill();
    if (seam) {
      ctx.strokeStyle = seam;
      ctx.lineWidth = 0.45;
      ctx.stroke();
    }
  }

  function polyline(ctx, points, color, width = 1) {
    ctx.beginPath();
    ctx.moveTo(points[0][0], points[0][1]);
    for (let i = 1; i < points.length; i++) ctx.lineTo(points[i][0], points[i][1]);
    ctx.strokeStyle = color;
    ctx.lineWidth = width;
    ctx.stroke();
  }

  function dot(ctx, x, y, radius, paint) {
    ctx.beginPath();
    ctx.arc(x, y, radius, 0, TAU);
    ctx.fillStyle = paint;
    ctx.fill();
  }

  function buildBoard(width, height, levelIndex) {
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d');
    const seed = (Number(levelIndex) || 0) + 11;
    const random = randomGenerator(57291 + seed * 7027);
    const diagonal = Math.hypot(width, height);
    ctx.fillStyle = linear(ctx, 0, 0, width, height, [[0, '#ffffff'], [0.44, '#ecf3f6'], [0.79, '#dce8eb'], [1, '#f9fcfd']]);
    ctx.fillRect(0, 0, width, height);

    // A distant dust band, compressed in the same direction as its star clusters.
    ctx.save();
    ctx.translate(width*0.43, height*0.48);
    ctx.rotate(-0.49);
    ctx.scale(1, 0.34);
    for (let i = 0; i < 50; i++) {
      const x = (random()-0.5)*diagonal*1.2;
      const y = (random()-0.5)*height*0.65;
      const radius = (0.045+random()*0.12)*diagonal;
      const color = random() > 0.18 ? '99,141,168' : '160,137,128';
      ctx.fillStyle = radial(ctx, x, y, radius, [[0, `rgba(${color},0.026)`], [0.45, `rgba(${color},0.012)`], [1, `rgba(${color},0)`]]);
      ctx.fillRect(x-radius, y-radius, radius*2, radius*2);
    }
    ctx.restore();

    // The distant stars are fixed to the tabletop. No head-locked particle motion.
    const starCount = Math.round(width*height/1040);
    for (let i = 0; i < starCount; i++) {
      let x = random()*width;
      let y = random()*height;
      if (i%3 === 0) {
        y = height*0.46 - (x-width*0.50)*0.48 + (random()+random()+random()-1.5)*height*0.25;
      }
      const magnitude = random();
      const tint = i%9 === 0 ? '174,124,59' : (i%3 === 0 ? '61,111,143' : '86,121,134');
      const radius = 0.22 + magnitude**3*0.86;
      dot(ctx, x, y, radius, `rgba(${tint},${0.15 + magnitude**2*0.52})`);
      if (magnitude > 0.986) {
        ctx.fillStyle = radial(ctx, x, y, 4.6, [[0,`rgba(${tint},0.13)`],[1,`rgba(${tint},0)`]]);
        ctx.fillRect(x-4.6,y-4.6,9.2,9.2);
        polyline(ctx, [[x-2.9,y],[x+2.9,y]],`rgba(${tint},0.36)`,0.50);
        polyline(ctx, [[x,y-2.9],[x,y+2.9]],`rgba(${tint},0.36)`,0.50);
      }
    }

    // Fine engraving at the edge of the chart acts as a fixed point of reference.
    const tilt = -0.17;
    const cx = width*(0.56+0.018*(seed%3));
    const cy = height*0.54;
    ctx.save();
    ctx.translate(cx,cy);
    ctx.rotate(tilt);
    [[0.43,0.51],[0.435,0.516],[0.54,0.65],[0.64,0.77]].forEach(([rx,ry],i) => {
      ellipse(ctx, 0, 0, width*rx, height*ry);
      ctx.strokeStyle = i===1 ? 'rgba(166,189,191,0.031)' : 'rgba(166,189,191,0.060)';
      ctx.lineWidth = i===1 ? 0.45 : 0.7;
      ctx.stroke();
    });
    const rx = width*0.54, ry = height*0.65;
    for (let i = 0; i < 180; i++) {
      const a = TAU*i/180;
      const tick = i%5 === 0 ? 4.2 : 1.8;
      polyline(ctx, [[Math.cos(a)*rx,Math.sin(a)*ry], [Math.cos(a)*(rx+tick),Math.sin(a)*(ry+tick)]], 'rgba(178,190,183,0.14)', 0.57);
    }
    ctx.restore();
    const vignette = ctx.createRadialGradient(width*0.49, height*0.4, height*0.19, width*0.48, height*0.52, diagonal*0.64);
    vignette.addColorStop(0, 'rgba(250,254,255,0)');
    vignette.addColorStop(1, 'rgba(190,210,219,0.24)');
    ctx.fillStyle = vignette;
    ctx.fillRect(0,0,width,height);
    return canvas;
  }

  function drawBoard(ctx, width, height, levelIndex = 0, viewTime = 0, reduceMotion = false) {
    if (width <= 0 || height <= 0) return;
    const key = `${width}/${height}/${levelIndex}`;
    if (!boardCache.has(key)) {
      if (boardCache.size >= 3) boardCache.delete(boardCache.keys().next().value);
      boardCache.set(key,buildBoard(Math.ceil(width),Math.ceil(height),levelIndex));
    }
    ctx.drawImage(boardCache.get(key), 0, 0, width, height);
  }

  // Rings are rendered in two arcs so that the planet hides the far side.
  function rings(ctx, r, foreground) {
    ctx.save();
    ctx.rotate(-0.35);
    const start = foreground ? 0 : Math.PI;
    [
      [1.17,0.015,'rgba(169,143,111,0.32)'],[1.25,0.088,'rgba(180,159,125,0.63)'],
      [1.32,0.035,'rgba(222,198,157,0.76)'],[1.36,0.020,'rgba(124,108,91,0.83)'],
      [1.39,0.028,'rgba(223,201,163,0.78)'],[1.45,0.056,'rgba(159,144,119,0.71)'],
      [1.51,0.015,'rgba(206,183,151,0.76)'],[1.55,0.009,'rgba(158,142,121,0.49)']
    ].forEach(([outer,width,color]) => {
      // Fill a tapered annular strip; a fat stroked ellipse would flatten the rings at the sides.
      ctx.beginPath();
      ctx.ellipse(0,0,r*outer,r*outer*0.25,0,start,start+Math.PI);
      ctx.ellipse(0,0,r*(outer-width),r*(outer-width)*0.25,0,start+Math.PI,start,true);
      ctx.closePath();
      ctx.fillStyle = color;
      ctx.fill();
    });
    ctx.restore();
  }

  function planet(ctx, x, y, r, body, time = 0) {
    if (!(r > 0)) return;
    const kind = Object.prototype.hasOwnProperty.call(planets,body?.kind) ? body.kind : 'moon';
    ctx.save();
    ctx.translate(x,y);
    if (kind === 'sun') {
      const outer = r*1.69;
      const warmth = radial(ctx,0,0,outer,[[0,'rgba(252,165,79,0.35)'],[0.53,'rgba(245,157,80,0.28)'],[0.63,'rgba(246,153,79,0.12)'],[1,'rgba(246,143,73,0)']]);
      ctx.fillStyle = warmth;
      ctx.fillRect(-outer,-outer,2*outer,2*outer);
    }
    if (kind === 'gas') rings(ctx,r,false);
    if (atlas.complete && atlas.naturalWidth >= atlasCell*5) {
      const half = r*atlasCell/(atlasCell-6);
      ctx.drawImage(atlas,planets[kind]*atlasCell,0,atlasCell,atlasCell,-half,-half,2*half,2*half);
    } else {
      const paint = ctx.createRadialGradient(-r*0.40,-r*0.43,r*0.02,-r*0.14,-r*0.14,r*1.1);
      paint.addColorStop(0,safeColor[kind]);
      paint.addColorStop(0.57,safeColor[kind]);
      paint.addColorStop(1,kind==='sun'?'#b16b3c':'#26313b');
      dot(ctx,0,0,r,paint);
    }
    if (kind === 'gas') rings(ctx,r,true);
    ctx.restore();
  }

  function station(ctx,x,y,angle=0,scale=1,time=0) {
    if (relayDish.complete && relayDish.naturalWidth) {
      const size = 44 * scale;
      ctx.drawImage(relayDish, x - size / 2, y - size / 2, size, size);
      return;
    }
    ctx.save();
    ctx.translate(x,y);
    ctx.scale(scale,scale);
    ctx.rotate(angle);
    const backing = litMetal(ctx,angle,16,[[0,'#bac7bd'],[0.42,'#6f8e8c'],[0.78,'#344e54'],[1,'#1b3743']]);
    // Paired photovoltaic arrays carry fine copper bus bars and chamfered metal ends.
    for (const side of [-1,1]) {
      ctx.save();
      ctx.scale(1,side);
      polyline(ctx,[[0,5],[0,11]],'#c6c8a5',2.1);
      panel(ctx,[[-11.2,10],[9.6,10],[12,11.7],[12,15.6],[10.2,17.6],[-11.2,17.6],[-12.4,16.1],[-12.4,11.2]],backing);
      const cells = linear(ctx,-8,9,8,18,[[0,'#8dada9'],[0.25,'#55788c'],[0.70,'#344a64'],[1,'#283a50']]);
      panel(ctx,[[-10.9,10.9],[10,10.9],[11,12.2],[11,15.1],[9.9,16.7],[-11,16.7],[-11.5,15.5],[-11.5,12]],cells);
      for (let c=-8.4; c<11; c+=3.6) polyline(ctx,[[c,11.2],[c,16.4]],'rgba(216,205,161,0.68)',0.43);
      polyline(ctx,[[-11.1,13.75],[10.6,13.75]],'rgba(179,203,199,0.50)',0.38);
      polyline(ctx,[[-10.5,11.1],[8.2,11.1]],'rgba(201,214,197,0.72)',0.65);
      ctx.restore();
    }
    // The opening stays visible in the centre. The animation only changes its locator light.
    ellipse(ctx,0,0,9.35,8.4,-0.06);
    ctx.fillStyle = backing;
    ctx.fill();
    ellipse(ctx,0,0,6.65,5.9,-0.06);
    ctx.fillStyle = '#1a343b';
    ctx.fill();
    ellipse(ctx,0,0,6.6,5.9,-0.06,0.3,Math.PI*1.48);
    ctx.strokeStyle = '#80b4a1';
    ctx.lineWidth = 1.1;
    ctx.stroke();
    ellipse(ctx,-0.4,-0.4,8.3,7.1,-0.06,3.4,5.6);
    ctx.strokeStyle = '#e4e3ca';
    ctx.lineWidth = 0.9;
    ctx.stroke();
    for (const side of [-1,1]) {
      panel(ctx,[[6.4*side,-3.2],[12.2*side,-3.1],[14.5*side,-1.3],[14.5*side,1.4],[12*side,3.2],[6.4*side,3.2]],backing);
      polyline(ctx,[[10.1*side,-2.6],[10.1*side,2.8]],'#bfac86',0.9);
    }
    const beacon = 0.82+0.12*Math.sin(time*2.7);
    dot(ctx,-13.2,0,1.0,`rgba(166,240,201,${beacon})`);
    ctx.restore();
  }

  function ship(ctx,x,y,angle=0,scale=1,flame=0) {
    ctx.save();
    ctx.translate(x,y);
    ctx.rotate(angle);
    ctx.scale(scale,scale);
    const shell = litMetal(ctx,angle,7,[[0,'#fcf2da'],[0.37,'#dfddc9'],[0.59,'#a9afa3'],[1,'#61747a']]);
    const exhaust = Math.max(0,Math.min(1,Number(flame)||0));
    if (exhaust > 0) {
      const end = -13-14*exhaust;
      const plume = linear(ctx,end,0,-10,0,[[0,'rgba(92,164,197,0)'],[0.48,'rgba(107,199,212,0.38)'],[0.78,'#a8d9cd'],[1,'#fff2ce']]);
      ctx.beginPath();
      ctx.moveTo(-10,-2.2);
      ctx.bezierCurveTo(-16,-1.9,end+3,-0.45,end,0);
      ctx.bezierCurveTo(end+3,0.45,-16,1.9,-10,2.2);
      ctx.fillStyle = plume;
      ctx.fill();
    }
    // Swept wings, cargo skin and a peaked cockpit retain a readable silhouette at game scale.
    panel(ctx,[[-8,-1],[-13,-8.3],[-12.5,-10],[-6.7,-9.8],[5,-4.0],[9,-1.2]],'#bdc8bc');
    panel(ctx,[[-8,1],[-13,8],[-12.7,10.1],[-7.1,10],[5.3,4],[9,1.2]],'#7b8d8d');
    panel(ctx,[[-11.5,-8.1],[-11,-9.2],[-7.5,-9.1],[-3,-6.7],[-7.3,-7.2]],'#bc6744');
    panel(ctx,[[-11.5,8.1],[-11,9.2],[-7.5,9.1],[-3,6.7],[-7.3,7.2]],'#ac634b');
    polyline(ctx,[[-10.5,-9.4],[-7.1,-9.3],[2,-4.8]],'#f1dfc4',0.65);
    panel(ctx,[[-13,-2.5],[-9.3,-3.2],[-7.8,-2.2],[-7.8,2.2],[-9.3,3.2],[-13,2.5]],'#566368');
    polyline(ctx,[[-12.2,-2.1],[-12.2,2.1]],'#d1b88d',0.85);
    panel(ctx,[[-9.3,-3.25],[-5.1,-4.4],[4.1,-4.3],[10.6,-2.8],[16.5,-0.6],[17.8,0.3],[11.4,2.5],[4.2,4.1],[-4.7,4.1],[-9.3,3.1]],shell);
    panel(ctx,[[-6.8,-3.3],[-2.0,-3.9],[-1.7,3.5],[-6.4,3.0]],'#c58356');
    polyline(ctx,[[-5.8,-3.0],[-5.6,2.7]],'#664f41',0.53);
    polyline(ctx,[[-2.6,-3.5],[-2.5,3.1]],'#f2c681',0.7);
    const visor = linear(ctx,3,-3,7,2,[[0,'#c3e5da'],[0.36,'#77a8a7'],[0.59,'#395d64'],[1,'#223f49']]);
    panel(ctx,[[2.5,-2.8],[6,-2.6],[10,-1.25],[10.5,0],[7.3,1.7],[3.2,2.1],[1.9,0.5]],visor);
    polyline(ctx,[[3.3,-2.6],[5.8,-2.4],[8.4,-1.5]],'#d9e6cf',0.58);
    polyline(ctx,[[10.5,-1.0],[15.5,-0.05]],'#e3d6b8',0.60);
    dot(ctx,-10,-8.9,0.66,'#f3c09a');
    dot(ctx,-10,8.9,0.66,'#a8cfc3');
    ctx.restore();
  }

  function dock(ctx,x,y,scale=1,time=0) {
    ctx.save();
    ctx.translate(x,y);
    ctx.scale(scale,scale);
    const rail = linear(ctx,-10,-15,9,13,[[0,'#d7d5b8'],[0.28,'#aab9ae'],[0.59,'#667d80'],[1,'#324a57']]);
    // The two mooring prongs open to the right and leave clear space around the courier.
    for (const side of [-1,1]) {
      ctx.save();
      ctx.scale(1,side);
      panel(ctx,[[-15.1,2.3],[-10,2.6],[-7,9],[2.5,11.4],[4.5,13.1],[2.8,14.4],[-9.9,12.2],[-14.5,6.7]],rail);
      polyline(ctx,[[-13.5,4.7],[-9.0,10.9],[0.7,12.7]],'#9b9e8f',0.66);
      polyline(ctx,[[-5.4,10.1],[-3.8,10.4]],'#f1cb8f',1.4);
      ctx.restore();
    }
    panel(ctx,[[-17.5,-4.8],[-14.4,-6.0],[-11.7,-4],[-11.7,4.2],[-14.1,5.8],[-17.5,4.2]],rail);
    polyline(ctx,[[-16.4,-2.9],[-16.4,2.7]],'#b5bbb2',0.75);
    dot(ctx,-14.5,-1.2,0.87,'#e9b878');
    ctx.restore();
  }

  window.OrbitArt = Object.freeze({drawBoard,planet,station,ship,dock});
})();
