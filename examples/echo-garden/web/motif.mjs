// Each token stores a plant and the preceding gap in 50 ms units. A handoff fits on one line.
const shortest=3, longest=32, limit=8;
export function encodeMotif(notes) {
  if(!notes.length)return '';
  const pitches=notes.map(n=>n.id+1).join('');
  const durations=notes.slice(1).map(n=>Math.min(longest,Math.max(shortest,Math.round(n.gap/50))).toString(36).toUpperCase()).join('');
  return 'EG1-'+pitches+(durations?'-'+durations:'');
}
export function decodeMotif(raw) {
  if(typeof raw!=='string'||raw.length>120)return null;
  const input=raw.normalize('NFKC').trim().toUpperCase().replace(/^花谱[：:\s]*/,'').replace(/\s+/g,'').replace(/[－–—]/g,'-');
  if(/^[1-6]{1,8}$/.test(input))return [...input].map((id,i)=>({id:Number(id)-1,gap:i?450:0}));
  const match=/^EG1-([1-6]{1,8})(?:-([0-9A-Z]{1,7}))?$/.exec(input);
  if(!match)return null;
  const digits=match[1],gaps=[...(match[2]??'')].map(n=>parseInt(n,36));
  if(gaps.length!==digits.length-1||gaps.some(q=>q<shortest||q>longest))return null;
  return [...digits].map((n,i)=>({id:Number(n)-1,gap:i?gaps[i-1]*50:0}));
}
export function appendNote(notes,id,elapsed) {
  const gap=notes.length?Math.min(longest,Math.max(shortest,Math.round(elapsed/50)))*50:0;
  const next=[...notes.slice(-(limit-1)),{id,gap}];
  return next.map((note,i)=>i?note:{id:note.id,gap:0});
}
