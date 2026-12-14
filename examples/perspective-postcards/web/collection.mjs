import { levels, solved } from './model.mjs';

const albumV1 = 'perspective-postcards.album.v1';
const progressV1 = 'perspective-postcards.progress.v1';
const prefix = 'perspective-postcards.v2.';
const cardKey = (i) => prefix + 'card.' + i;
const legacyKey = (i) => prefix + 'import.' + i;
const draftKey = (i) => prefix + 'draft.' + i;
const resumeKey = prefix + 'resume';

export function isAlbumStorageKey(key) {
  return key === null || key === albumV1 || key.startsWith(prefix + 'card.') || key.startsWith(prefix + 'import.');
}

function parse(text) {
  try { return JSON.parse(text); } catch { return null; }
}
function read(storage, key) {
  try { return storage?.getItem(key) ?? null; } catch { return null; }
}
function write(storage, key, value) {
  if (!storage) return false;
  try { storage.setItem(key, value); return true; } catch { return false; }
}
export function browserStorage(name) {
  try { return window[name]; } catch { return null; }
}
function validLevel(i) {
  return Number.isInteger(i) && i >= 0 && i < levels.length;
}
function validEye(eye, spatial) {
  if (!Array.isArray(eye) || !(eye.length === 2 || (spatial && eye.length === 3))) return false;
  return eye.every(Number.isFinite) && Math.abs(eye[0]) <= 1.55 && Math.abs(eye[1]) <= 1.13 &&
    (eye.length === 2 || Math.abs(eye[2]) <= 1.25);
}
function validDate(value) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const date = new Date(value + 'T00:00:00Z');
  return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === value;
}
function postcard(i, row) {
  if (!validLevel(i) || !validEye(row?.eye, true) || !validDate(row.date) || !solved(levels[i], row.eye)) return null;
  return { eye: [...row.eye], date: row.date };
}
function view(raw) {
  return validLevel(raw?.current) ? { current: raw.current, showingAlbum: raw.showingAlbum === true } : null;
}

/** Each shutter commit writes just its scene. A stale tab never republishes the other two. */
export function createCollection(storage, tabStorage, host) {
  const native = typeof host?.readAlbumCard === 'function' && typeof host?.putAlbumCard === 'function' ? host : null;
  const unsaved = new Map();
  const localDrafts = new Map();
  let localView = null;

  function browserCard(i, old) {
    const latest = postcard(i, parse(read(storage, cardKey(i))));
    if (latest) return latest;
    const legacy = postcard(i, old?.[i]);
    if (!legacy) return postcard(i, parse(read(storage, legacyKey(i))));
    // The import has its own key. A migration racing a successful retake cannot overwrite it.
    const encoded = JSON.stringify(legacy);
    if (read(storage, legacyKey(i)) !== encoded) write(storage, legacyKey(i), encoded);
    return legacy;
  }
  function storedCard(i, old) {
    if (!native) return browserCard(i, old);
    let observed = '';
    try {
      observed = native.readAlbumCard(i) ?? '';
      const existing = postcard(i, parse(observed));
      if (existing) return existing;
    } catch {}
    const previous = browserCard(i, old);
    if (!previous) return null;
    try {
      // Android returns the existing winner if another window captured during migration.
      return postcard(i, parse(native.putAlbumCard(i, JSON.stringify(previous), true, observed))) || previous;
    } catch { return previous; }
  }
  function album() {
    const legacy = parse(read(storage, albumV1));
    const result = {};
    for (let i = 0; i < levels.length; i++) {
      const saved = storedCard(i, legacy);
      const transient = unsaved.get(i);
      let row = saved;
      if (transient && JSON.stringify(saved) === transient.previous) row = transient.card;
      else unsaved.delete(i);
      if (row) result[i] = row;
    }
    return result;
  }
  function capture(i, incoming) {
    const card = postcard(i, incoming);
    if (!card) return false;
    const encoded = JSON.stringify(card);
    let saved = false;
    if (native) {
      try { saved = native.putAlbumCard(i, encoded, false, '') === encoded; } catch {}
    } else {
      saved = write(storage, cardKey(i), encoded);
    }
    if (saved) unsaved.delete(i);
    else unsaved.set(i, { card, previous: JSON.stringify(storedCard(i, parse(read(storage, albumV1)))) });
    return saved;
  }
  function resume() {
    return localView || view(parse(read(tabStorage, resumeKey))) || view(parse(read(storage, resumeKey))) ||
      view(parse(read(storage, progressV1))) || { current: 0, showingAlbum: false };
  }
  function visit(current, showingAlbum) {
    localView = { current, showingAlbum };
    const encoded = JSON.stringify(localView);
    write(tabStorage, resumeKey, encoded);
    write(storage, resumeKey, encoded);
  }
  function draft(i) {
    if (localDrafts.has(i)) return localDrafts.get(i);
    const encoded = read(tabStorage, draftKey(i)) ?? read(storage, draftKey(i));
    const eye = encoded === null ? parse(read(storage, progressV1))?.drafts?.[i] : parse(encoded);
    return validEye(eye, false) ? [...eye] : null;
  }
  function setDraft(i, eye) {
    const position = validEye(eye, false) ? [...eye] : null;
    const encoded = JSON.stringify(position);
    localDrafts.set(i, position);
    write(tabStorage, draftKey(i), encoded);
    // An explicit null supersedes a draft in v1 without resurrecting it next time.
    write(storage, draftKey(i), encoded);
  }
  return { album, capture, resume, visit, draft, setDraft };
}
