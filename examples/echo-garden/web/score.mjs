export const PLANTS = [
  { name: '铃兰', shape: '垂铃', color: '#d0e2c1', note: 261.626, pos: [-0.91, 1.08, -1.89], voice: 'bell' },
  { name: '月莲', shape: '莲瓣', color: '#edb4a6', note: 329.628, pos: [-0.06, 1.00, -1.54], voice: 'silk' },
  { name: '蓝晶', shape: '棱柱', color: '#b3cde9', note: 391.995, pos: [0.84, 1.09, -1.84], voice: 'glass' },
  { name: '金穗', shape: '穗粒', color: '#efd39c', note: 440, pos: [-1.44, 1.38, -2.39], voice: 'wood' },
  { name: '卷蕨', shape: '螺旋', color: '#a4d3bb', note: 523.251, pos: [0.51, 1.49, -2.69], voice: 'reed' },
  { name: '灯笼', shape: '灯笼', color: '#d8b4d6', note: 587.33, pos: [1.43, 1.46, -2.47], voice: 'lantern' },
];

// Repeated contours let players learn the same score by sound, silhouette, or number.
export const SCORE = [
  { chapter: '初绽', notes: [1, 0, 2], pool: 3, beat: 740 },
  { chapter: '初绽', notes: [2, 0, 1, 2], pool: 3, beat: 690 },
  { chapter: '初绽', notes: [0, 1, 1, 2], pool: 3, beat: 655 },
  { chapter: '潮起', notes: [3, 1, 0, 2], pool: 4, beat: 660 },
  { chapter: '潮起', notes: [1, 3, 2, 0, 1], pool: 4, beat: 645 },
  { chapter: '潮起', notes: [4, 2, 1, 3, 4], pool: 5, beat: 640 },
  { chapter: '合鸣', notes: [5, 4, 2, 1, 3], pool: 6, beat: 625 },
  { chapter: '合鸣', notes: [0, 2, 4, 5, 3, 1], pool: 6, beat: 610 },
  { chapter: '合鸣', notes: [1, 0, 2, 4, 5, 1], pool: 6, beat: 680 },
];

export class GardenScore {
  phase = 'welcome';
  round = 0;
  matches = 0;
  missing = 0;
  get phrase() { return SCORE[this.round]; }
  start(round = 0) {
    this.round = Math.min(SCORE.length - 1, Math.max(0, round | 0));
    this.missing = 0;
    this.replay();
  }
  replay() { this.phase = 'listen'; this.matches = 0; }
  heard() { if (this.phase === 'listen') this.phase = 'answer'; }
  touch(id) {
    if (this.phase === 'free') return 'improvise';
    if (this.phase !== 'answer' || !Number.isInteger(id) || id < 0 || id >= this.phrase.pool) return 'ignore';
    if (this.phrase.notes[this.matches] !== id) { this.missing++; return 'miss'; }
    this.matches++;
    if (this.matches < this.phrase.notes.length) return 'note';
    this.phase = this.round === SCORE.length - 1 ? 'finish' : 'bloom';
    return this.phase;
  }
  next() { if (this.phase !== 'bloom') return false; this.round++; this.replay(); return true; }
  free() { this.phase = 'free'; this.matches = 0; }
  pause() {
    if (!['listen', 'answer', 'bloom', 'free'].includes(this.phase)) return;
    this.beforePause = this.phase; this.phase = 'paused';
  }
  resume() {
    if (this.phase !== 'paused') return;
    if (this.beforePause === 'listen') this.replay(); else this.phase = this.beforePause;
  }
}
