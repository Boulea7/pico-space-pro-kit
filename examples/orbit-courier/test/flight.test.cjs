const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const F = require('../web/flight.js');

const deliveries = [
  {angle:-28, speed:160, tick:573},
  {angle:-13, speed:111, tick:742},
  {angle:-6, speed:110, tick:743},
];

describe('Orbit Courier fixed-step flight', () => {
  for (const [i, route] of F.routes.entries()) {
    it('delivers on '+route.name[1]+' and matches every preview sample', () => {
      const aim = deliveries[i], preview = F.predict(route,aim), ship = F.start(route,aim);
      const samples = [{x:ship.x,y:ship.y}];
      while (ship.state === 'flight') {
        F.advance(route,ship);
        if (ship.tick%5 === 0 || ship.state !== 'flight') samples.push({x:ship.x,y:ship.y});
      }
      assert.deepEqual(samples,preview.points);
      assert.deepEqual(ship,preview.end);
      assert.equal(ship.state,'docked');
      assert.equal(ship.tick,aim.tick);
      assert.deepEqual(preview.target,F.station(route,ship.tick*F.step));
    });
  }
  it('counts the first contact during a step, including a station crossing the moving ship', () => {
    const route = {from:{x:100,y:100},to:{x:140,y:100,radius:4,driftX:15,driftY:7,omega:2},bodies:[]};
    const ship = F.start(route,{angle:0,speed:12000});
    F.advance(route,ship);
    assert.ok(ship.x > route.to.x + 40);
    assert.equal(ship.state,'docked');
    const stopped = {...ship};
    F.advance(route,ship);
    assert.deepEqual(ship,stopped);
  });
  it('registers a body even when both ends of the step are clear', () => {
    const route={from:{x:200,y:200},to:{x:700,y:500,radius:8},bodies:[{x:250,y:200,radius:12,mu:0}]};
    const ship=F.start(route,{angle:0,speed:12000});
    F.advance(route,ship);
    assert.equal(ship.state,'impact');
  });
  it('resolves unsuccessful shots and reusing their settings is deterministic', () => {
    for (const [i,route] of F.routes.entries()) {
      const misses = F.predict(route,{angle:180,speed:200});
      assert.equal(misses.end.state,'lost');
      assert.deepEqual(misses,F.predict(route,{angle:180,speed:200}));
      if (i) assert.equal(F.predict(route,route.aim).end.state,'lost');
    }
    assert.equal(F.predict(F.routes[0],{angle:-11,speed:160}).end.state,'impact');
  });
  it('maps a reverse drag to forward flight and clamps the accessible speed range', () => {
    assert.deepEqual(F.aimFromPull(-100,0),{angle:0,speed:168});
    assert.equal(Math.abs(F.aimFromPull(0,20).angle),90);
    assert.equal(F.aimFromPull(-1,-1).speed,55);
    assert.equal(F.aimFromPull(-500,0).speed,240);
    const aim=F.aimFromPull(-84,44);
    assert.equal(F.predict(F.routes[0],aim).end.state,'docked');
  });
  it('remains finite over a full range of headings', () => {
    for (const route of F.routes) for (let angle=-180;angle<=180;angle+=20) {
      const p=F.predict(route,{angle,speed:175}).end;
      assert.ok(Number.isFinite(p.x+p.y+p.vx+p.vy));
      assert.ok(p.tick>0 && p.tick<=12/F.step);
    }
  });
});
