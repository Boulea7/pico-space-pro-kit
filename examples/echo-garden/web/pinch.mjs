// A transient input source may move between pinch onset and release. Keep its first target.
export function gardenPinch({available, pick, activate, hover}) {
  let pressed = null;
  function clear() { pressed = null; hover(null); }
  function bind(session) {
    session.addEventListener('selectstart', e => {
      if (pressed || !available()) return;
      const hit = pick(e.frame, e.inputSource);
      if (hit) pressed = { source: e.inputSource, hit };
      hover(hit);
    });
    session.addEventListener('select', e => {
      if (pressed?.source !== e.inputSource) return;
      const { hit } = pressed;
      pressed = null;
      if (!available()) return;
      const current = pick(e.frame, e.inputSource);
      const indirect = ['transient-pointer', 'gaze'].includes(e.inputSource.targetRayMode);
      if (current !== undefined && (indirect || current?.object === hit.object)) activate(hit);
    });
    session.addEventListener('selectend', e => { if (pressed?.source === e.inputSource) clear(); });
    session.addEventListener('inputsourceschange', e => { if (e.removed.includes(pressed?.source)) clear(); });
    session.addEventListener('visibilitychange', clear);
    session.addEventListener('end', clear, {once:true});
  }
  return {
    bind, clear,
    update(frame, sources, tracked) {
      const source = pressed?.source || sources.find(s => ['gaze','transient-pointer'].includes(s.targetRayMode)) || sources[0];
      const hit = tracked && source ? pick(frame,source) : undefined;
      if (hit === undefined) pressed = null;
      hover(pressed?.hit || hit);
    },
  };
}
