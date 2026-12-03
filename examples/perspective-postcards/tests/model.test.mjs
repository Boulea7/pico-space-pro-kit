import test from 'node:test';
import assert from 'node:assert/strict';
import {levels, errorFor, solved, project, worldPoint, advice, localDate} from '../web/model.mjs';
import {postcard} from '../web/scenery.mjs';

for (const level of levels) {
  test(`${level.name} starts scattered and the goal joins every front vertex`, () => {
    assert.equal(solved(level, level.start), false);
    assert.ok(errorFor(level, level.goal) < 1e-8);
    for (let piece = 0; piece < level.pieces.length; piece++) {
      for (const point of level.pieces[piece]) {
        const world = worldPoint(level, point, level.depths[piece]);
        const front = project(world, level.goal);
        assert.ok(Math.hypot(front[0] - point[0], front[1] - point[1]) < 1e-8);
      }
    }
  });
  test(`${level.name} remains solvable using ordinary keyboard increments`, () => {
    const eye = level.start.map((start, i) => start + Math.round((level.goal[i] - start) / .085) * .085);
    assert.equal(solved(level, eye), true);
    assert.notEqual(advice(level, level.start), advice(level, eye));
    assert.ok(errorFor(level, [...level.goal, .9]) > errorFor(level, level.goal));
    const anchor = worldPoint(level, level.pieces[0][0], level.depths[0]);
    assert.ok(Math.abs(project(anchor, eye, .95)[0] - project(anchor, eye)[0]) > .1);
  });
}
test('postmark follows the local calendar, including the midnight boundary', () => {
  const early = new Date(2026, 11, 4, 1, 15);
  assert.equal(localDate(early), '2026-12-04');
  assert.equal(localDate(new Date(2026, 0, 2, 23, 59)), '2026-01-02');
  assert.equal(typeof postcard, 'function');
});
