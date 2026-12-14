import { PLANTS } from './score.mjs';

// Ratios and partial decays model bell, glass, petal, wood, reed, and lantern voices.
const VOICES = {
  bell: [[1, 1.20, .60, 'sine'], [2.73, .65, .15, 'sine'], [4.13, .24, .07, 'sine']],
  silk: [[1, 1.45, .56, 'sine'], [2, .65, .16, 'triangle'], [3, .43, .06, 'sine']],
  glass: [[1, 1.85, .47, 'sine'], [2.015, 1.09, .15, 'sine'], [3.98, .54, .09, 'sine']],
  wood: [[1, .38, .63, 'triangle'], [2.86, .13, .22, 'sine'], [4.12, .08, .10, 'sine']],
  reed: [[1, 1.04, .39, 'triangle'], [2, .66, .19, 'sine'], [3, .53, .10, 'sine']],
  lantern: [[1, 1.62, .50, 'sine'], [1.5, .92, .15, 'sine'], [2.46, .59, .10, 'sine']],
};

export class GardenSound {
  muted = false;
  interrupted = false;
  voices = new Set();
  interrupt() {
    if(this.interrupted)return;
    this.interrupted=true;
    if(!this.ctx)return;
    const now=this.ctx.currentTime;
    this.master.disconnect();
    this.master.gain.cancelScheduledValues(now);
    this.master.gain.value=0;
    this.master.gain.setValueAtTime(0,now);
    for(const voice of this.voices){
      voice.disconnect();
      voice.stop(now);
    }
    this.voices.clear();
    if(this.ctx.state!=='closed')void this.ctx.suspend().catch(()=>{});
  }
  resumeByUser() {
    if(this.interrupted){
      this.interrupted=false;
      if(this.master){
        const now=this.ctx.currentTime;
        this.master.gain.cancelScheduledValues(now);
        this.master.gain.setValueAtTime(0,now);
        this.master.gain.setTargetAtTime(this.muted?0:.50,now,.018);
        this.master.connect(this.ctx.destination);
      }
    }
    return this.unlock();
  }
  async unlock() {
    const Audio = globalThis.AudioContext || globalThis.webkitAudioContext;
    if (!Audio || this.interrupted) return;
    if (!this.ctx) {
      this.ctx = new Audio();
      this.ctx.onstatechange=()=>{
        if(this.interrupted&&this.ctx.state==='running')void this.ctx.suspend().catch(()=>{});
      };
      this.master = this.ctx.createGain();
      this.master.gain.value = this.muted ? 0 : .50;
      this.master.connect(this.ctx.destination);
      this.spatial = PLANTS.map(({pos}) => {
        const p = this.ctx.createPanner();
        p.panningModel = 'HRTF'; p.distanceModel = 'inverse';
        p.refDistance = 2.15; p.rolloffFactor = .42;
        p.setPosition(...pos); p.connect(this.master);
        return p;
      });
    }
    try {
      if(this.ctx.state!=='running')await this.ctx.resume();
      if(this.interrupted&&this.ctx.state==='running')await this.ctx.suspend();
    } catch { /* A new user gesture can resume a suspended context. */ }
  }
  mute(value) {
    this.muted = value;
    if (this.master) this.master.gain.setTargetAtTime(value || this.interrupted ? 0 : .50, this.ctx.currentTime, .018);
  }
  pose(position, direction, up) {
    if (!this.ctx || this.muted) return;
    const l = this.ctx.listener;
    if (l.positionX) {
      for (const [prefix,v] of [['position',position], ['forward',direction], ['up',up]]) {
        l[prefix+'X'].value = v.x; l[prefix+'Y'].value = v.y; l[prefix+'Z'].value = v.z;
      }
    } else {
      l.setPosition(position.x, position.y, position.z);
      l.setOrientation(direction.x, direction.y, direction.z, up.x, up.y, up.z);
    }
  }
  note(id, strength = .8, delay = 0) {
    if (this.muted || this.interrupted || !this.ctx || this.ctx.state !== 'running') return;
    const ctx = this.ctx, plant = PLANTS[id], at = ctx.currentTime + delay;
    for (const [ratio, decay, level, type] of VOICES[plant.voice]) {
      const osc = ctx.createOscillator(), env = ctx.createGain();
      osc.type = type; osc.frequency.value = plant.note * ratio;
      env.gain.setValueAtTime(.0001, at);
      env.gain.exponentialRampToValueAtTime(level * strength, at + (plant.voice === 'reed' ? .055 : .012));
      env.gain.exponentialRampToValueAtTime(.0001, at + decay);
      osc.connect(env); env.connect(this.spatial[id]);
      this.voices.add(osc);osc.start(at); osc.stop(at + decay + .035);
      osc.onended = () => { this.voices.delete(osc);osc.disconnect(); env.disconnect(); };
    }
  }
  chord(notes) {
    [...new Set(notes)].slice(-4).forEach((id,i) => this.note(id, .33, i * .115));
  }
}
