import {PLANTS} from './score.mjs';
import {appendNote,decodeMotif,encodeMotif} from './motif.mjs';

const el=id=>document.getElementById(id);
export function songbook({bridge,play,changed}) {
  const storageKey='garden.motif.v1';
  let local='';
  try { local=bridge?.readMotif?.()||localStorage.getItem(storageKey)||''; } catch { /* Allow an unsaved session when storage is unavailable. */ }
  const handoffUrl=new URL(location.href);
  const incoming=decodeMotif(handoffUrl.searchParams.get('motif'));
  let notes=incoming||decodeMotif(local)||[];
  let selected=-1,lastTime=0,previous=null,message='';
  const saved=()=>encodeMotif(notes);
  function persist() {
    const code=saved();let durable=false;
    try { localStorage.setItem(storageKey,code);durable=true; } catch { /* Some browser profiles only allow session play. */ }
    try { if(bridge?.saveMotif){bridge.saveMotif(code);durable=true;} } catch { /* Browser storage is the other persistence path. */ }
    return durable;
  }
  function replace(list,text) {
    previous=notes.map(n=>({...n}));notes=list;selected=-1;
    message=persist()?text:'此窗口无法保存，可复制谱码留存。';changed();
  }
  function render(active) {
    const book=el('songbook');book.hidden=!active;if(!active)return;
    const strip=el('edit-notes');
    while(strip.children.length>notes.length)strip.lastElementChild.remove();
    notes.forEach((n,i)=>{
      let b=strip.children[i];
      if(!b){
        b=document.createElement('button');b.type='button';
        b.addEventListener('click',()=>{
          selected=selected===i?-1:i;message=selected<0?'已取消选音。':'按数字键或轻触植物，替换第 '+(i+1)+' 音。';
          play(notes[i].id,.5);render(true);
        });strip.append(b);
      }
      b.textContent=(i+1)+'　'+PLANTS[n.id].name;b.setAttribute('aria-pressed',String(selected===i));
      b.setAttribute('aria-label','第 '+(i+1)+' 音，'+PLANTS[n.id].name+'，选择替换');
    });
    el('book-status').textContent=message||(notes.length?'已保存 '+notes.length+' 音，重开仍可回奏。':'演奏后会自动保存。');
    el('book-summary').textContent='我的花谱'+(notes.length?'　'+notes.length+' 音':'');
    el('remove-note').disabled=!notes.length;
    el('undo-note').disabled=previous===null;
    el('copy-code').disabled=!notes.length;
    el('new-score').disabled=!notes.length;
    el('current-code').textContent=saved();
  }
  el('remove-note').addEventListener('click',()=>{
    if(!notes.length)return;const index=selected<0?notes.length-1:selected;
    const next=notes.filter((_,i)=>i!==index).map((n,i)=>i?n:{...n,gap:0});
    lastTime=0;replace(next,'已移除第 '+(index+1)+' 音。');
  });
  el('undo-note').addEventListener('click',()=>{
    if(previous===null)return;notes=previous;previous=null;selected=-1;lastTime=0;persist();message='已撤销上次修改。';changed();
  });
  el('new-score').addEventListener('click',()=>{lastTime=0;replace([],'新谱已打开。可撤销返回上一份。');});
  el('copy-code').addEventListener('click',async()=>{
    const code=saved();
    try {
      if(!navigator.clipboard?.writeText)throw Error();
      await navigator.clipboard.writeText(code);message='已复制，发给同伴即可按原节奏回奏。';
    } catch {
      const field=el('code-input');field.value=code;field.focus();field.select();message='已选中谱码，可以按复制键。';
    }
    render(true);
  });
  el('import-code').addEventListener('click',()=>{
    const input=el('code-input'),parsed=decodeMotif(input.value);input.setAttribute('aria-invalid',String(!parsed));
    if(!parsed){message='谱码没有识别。可粘贴 EG1 谱码或 1–6 的一至八个数字，现有花谱已保留。';render(true);return;}
    input.value='';lastTime=0;replace(parsed,'花谱已载入，可以回奏或继续改写。');
  });
  el('code-input').addEventListener('keydown',e=>{if(e.key==='Enter'){e.preventDefault();el('import-code').click();}});
  if(incoming && persist()) {
    // A handoff imports once. Refresh and Forward must reopen the arrangement the player edited.
    handoffUrl.searchParams.delete('motif');
    try { history.replaceState(history.state,'',handoffUrl); } catch { /* A restricted browser can still keep its original link. */ }
  }
  return {
    render,code:saved,get notes(){return notes;},
    append(id) {
      const now=performance.now();
      if(selected>=0){
        const index=selected;replace(notes.map((n,i)=>i===index?{...n,id}:n),'已替换第 '+(index+1)+' 音，原节奏已保留。');
      } else {
        const next=appendNote(notes,id,lastTime?now-lastTime:450);
        replace(next,'已保存 '+next.length+' 音。');
      }
      lastTime=now;
    },
    reopen(){lastTime=0;selected=-1;message='';},
  };
}
