import test from 'node:test';
import assert from 'node:assert/strict';
import { createCollection, isAlbumStorageKey } from '../web/collection.mjs';
import { levels, errorFor } from '../web/model.mjs';

class Storage {
  values = new Map();
  getItem(key) { return this.values.get(key) ?? null; }
  setItem(key, value) { this.values.set(key, String(value)); }
}
const day = '2026-12-04';
const card = (i, offset = 0, date = day) => ({
  eye: [levels[i].goal[0] + offset, levels[i].goal[1]],
  date,
});
const legacyAlbum = 'perspective-postcards.album.v1';
const legacyProgress = 'perspective-postcards.progress.v1';
const player = (storage, session = new Storage(), host) => createCollection(storage, session, host);

test('concurrent windows keep all three captures, same-day retake keeps the last accepted composition', () => {
  const disk = new Storage();
  const a = player(disk), b = player(disk), c = player(disk);
  for (const window of [a, b, c]) assert.deepEqual(window.album(), {});
  assert.ok(a.capture(0, card(0)));
  assert.ok(b.capture(1, card(1)));
  assert.ok(c.capture(2, card(2)));
  const retake = card(0, .12);
  assert.ok(errorFor(levels[0], retake.eye) > errorFor(levels[0], card(0).eye));
  assert.ok(b.capture(0, retake));
  const expected = {0: retake, 1: card(1), 2: card(2)};
  for (const window of [a, b, c, player(disk)]) assert.deepEqual(window.album(), expected);
  assert.equal(a.capture(0, {date: day, eye: levels[0].start}), false);
  assert.deepEqual(player(disk).album(), expected);
  for (let i = 0; i < 100; i++) assert.ok(a.capture(0, card(0, (i % 3) / 100)));
  assert.equal(disk.values.size, 3);
});

test('imports valid older flat and spatial compositions, retains migrated cards, rejects corrupt dates and views', () => {
  const disk = new Storage();
  const earlier = card(0, .04, '2024-02-29');
  const spatial = {...card(2), eye: [...card(2).eye, 0.01]};
  const badDate = card(1, 0, '2026-02-30');
  disk.setItem(legacyAlbum, JSON.stringify({0: earlier, 1: badDate, 2: spatial, 10: card(0)}));
  const a = player(disk);
  assert.deepEqual(a.album(), {0: earlier, 2: spatial});
  assert.ok(a.capture(0, card(0, -.07)));
  // An old app window rewrites its complete v1 object. The missing third scene survives.
  disk.setItem(legacyAlbum, JSON.stringify({0: earlier, 1: card(1)}));
  assert.deepEqual(player(disk).album(), {0: card(0, -.07), 1: card(1), 2: spatial});
  for (const row of [null, {eye: ['1', 0], date: day}, {eye: [5, .2], date: day}, {eye: [...card(0).eye, 7], date: day}, badDate]) {
    assert.equal(a.capture(0, row), false);
  }
  disk.setItem(legacyProgress, '{broken');
  assert.deepEqual(a.resume(), {current: 0, showingAlbum: false});
});

test('two active compositions and resume positions survive reload independently; completed shots clear legacy drafts', () => {
  const disk = new Storage(), tabA = new Storage(), tabB = new Storage();
  disk.setItem(legacyProgress, JSON.stringify({current: 2, showingAlbum: false, drafts: {0: [.1,.2], 2: [.3,.4]}}));
  const a = player(disk, tabA), b = player(disk, tabB);
  assert.deepEqual(a.resume(), {current: 2, showingAlbum: false});
  assert.deepEqual(a.draft(0), [.1,.2]);
  a.setDraft(0, [.12,.1]); a.visit(0,false);
  b.setDraft(0, [.2,.32]); b.visit(1,false);
  assert.deepEqual(player(disk,tabA).draft(0), [.12,.1]);
  assert.deepEqual(player(disk,tabB).draft(0), [.2,.32]);
  assert.equal(player(disk,tabA).resume().current, 0);
  assert.equal(player(disk,tabB).resume().current, 1);
  assert.equal(player(disk).resume().current, 1);
  assert.ok(a.capture(0,card(0)));
  a.setDraft(0,null); a.visit(0,true);
  assert.deepEqual(player(disk,tabA).resume(), {current: 0, showingAlbum: true});
  assert.equal(player(disk).draft(0), null);
  assert.deepEqual(player(disk,tabB).draft(0), [.2,.32]);
  assert.deepEqual(player(disk).draft(2), [.3,.4]);
});

test('native collection crosses origins, only repairs the exact observed value and never overwrites another capture during import', () => {
  const app = new Map();
  let incomingDuringImport = null;
  const host = {
    readAlbumCard: i => app.get(i) ?? null,
    putAlbumCard(i, encoded, onlyIfMissing, observed) {
      if (incomingDuringImport) { app.set(i, incomingDuringImport); incomingDuringImport = null; }
      const current = app.get(i) ?? '';
      if (onlyIfMissing && current !== observed) return current;
      app.set(i, encoded);
      return encoded;
    },
  };
  const oldOrigin = new Storage(), anotherOrigin = new Storage();
  oldOrigin.setItem(legacyAlbum, JSON.stringify({0: card(0), 2: card(2)}));
  const first = player(oldOrigin, new Storage(), host), second = player(anotherOrigin, new Storage(), host);
  incomingDuringImport = JSON.stringify(card(0,.15));
  assert.deepEqual(first.album(), {0: card(0,.15), 2: card(2)});
  assert.deepEqual(second.album(), first.album());
  assert.ok(second.capture(1, card(1)));
  assert.deepEqual(player(new Storage(),new Storage(),host).album(), {0: card(0,.15), 1: card(1), 2: card(2)});
  app.set(2, '{"eye":[0,0],"date":"bad"}');
  assert.deepEqual(first.album()[2], card(2));
  assert.deepEqual(second.album()[2], card(2));
});

test('denied storage allows one-window export and an actual subsequent writer supersedes the unsaved shot', () => {
  const backing = new Storage();
  let fail = true;
  const storage = {
    getItem: key => backing.getItem(key),
    setItem(key, value) { if (fail) throw Error('unavailable'); backing.setItem(key,value); },
  };
  const a = player(storage), b = player(storage);
  assert.equal(a.capture(0, card(0)), false);
  assert.deepEqual(a.album(), {0:card(0)});
  assert.deepEqual(b.album(), {});
  fail = false;
  assert.equal(b.capture(0,card(0,.05)), true);
  assert.deepEqual(a.album(), {0:card(0,.05)});
  const broken = player(null,null,{readAlbumCard(){throw Error();},putAlbumCard(){throw Error();}});
  assert.equal(broken.capture(1, card(1)), false);
  assert.deepEqual(broken.album(), {1:card(1)});
});

test('only album storage changes refresh the album and global clears are recognized', () => {
  for (const key of [null, legacyAlbum, 'perspective-postcards.v2.card.0', 'perspective-postcards.v2.import.2']) {
    assert.equal(isAlbumStorageKey(key),true);
  }
  for (const key of [legacyProgress,'perspective-postcards.v2.draft.2','unrelated']) {
    assert.equal(isAlbumStorageKey(key),false);
  }
});
