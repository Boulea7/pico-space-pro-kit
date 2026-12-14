import { PLANTS } from './score.mjs';

export const PICTURES=[
  '<path d="M7 19c0-8 2-13 7-13 2 0 4 2 4 4M7 17l-3-3m4 0 3-2M13 10c0-2 4-3 5-1l2 4-8 1z"/><path d="m16 14 1 2"/>',
  '<path d="M2.5 13.5c5-2 7 0 9.5 3 2.5-3 5-5 9.5-3-2 5-6 6-9.5 6s-7.5-1-9.5-6Z"/><path d="M7 12c0-3 3-6 5-8 2 2 5 5 5 8M12 16c-1-4-2-5-3-7m3 7c1-4 2-5 3-7"/>',
  '<path d="M12 2.5 17 9l-3 11-7-1-2.5-8zM12 2.5l-2 7.5 4 10M5 10l5 .5 7-1.5m0 3 3-3 2 3-4 7-3 1"/>',
  '<path d="M12 21V7m0 5Q5 11 6 6q6 0 6 6Zm0 4q-7-1-7-5 6 0 7 5Zm0-4q7-1 6-6-6 0-6 6Zm0 4q7-1 7-5-6 0-7 5Zm-2-9 2-4 2 4"/>',
  '<path d="M6 20Q6 9 11 5c6-5 13 1 9 6-3 4-8 0-5-3M7 17q-5-1-5-5 5 0 5 5Zm1-4q5 0 6-3"/>',
  '<path d="M5 20V9c0-6 8-7 11-3m-3 2q-5 1-4 6 0 4 6 5 6-1 6-5 1-5-4-6Zm2 0q-3 6 0 11m1-11q3 6 0 11m-1 0v3"/>'
];
const layout=[[27,65],[48,73],[68,65],[13,52],[57,50],[84,51]];
export function flatScene(host,labels,onNote) {
  host.hidden=false;
  const plants=PLANTS.map((p,i)=>{
    const [x,y]=layout[i];labels[i].style.left=x+'%';labels[i].style.top=(y+9)+'%';
    return '<g transform="translate('+x*10+' '+y*6+')" data-plant="'+i+'" role="presentation"><ellipse cy="33" rx="54" ry="10" fill="none" stroke="'+p.color+'" opacity=".66"/><ellipse cy="30" rx="32" ry="6" fill="#80988a"/><g transform="translate(-40 -52) scale(3.4)" fill="'+p.color+'" stroke="#385a58" stroke-width="1.1" stroke-linejoin="round" stroke-linecap="round">'+PICTURES[i]+'</g></g>';
  }).join('');
  host.innerHTML='<svg viewBox="0 0 1000 600" preserveAspectRatio="none" xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="sky" x2="0" y2="1"><stop stop-color="#385668"/><stop offset=".58" stop-color="#b9c3a7"/><stop offset="1" stop-color="#edd4a4"/></linearGradient><linearGradient id="w" x2="0" y2="1"><stop stop-color="#8da397"/><stop offset="1" stop-color="#385d63"/></linearGradient></defs><path fill="url(#sky)" d="M0 0h1000v600H0z"/><image href="./assets/cedar-light.webp" width="1000" height="340" preserveAspectRatio="xMidYMid slice" opacity=".68"/><circle cx="776" cy="183" r="30" fill="#f9dfae"/><path fill="#9dac9a" d="M0 276q80-81 156-38t160-21 178 32 157-10 171-29 178-31v250H0z"/><path fill="#708e84" d="M0 296q65-31 136-4t173-20 163 12 156-5 182 7 190-28v148H0z"/><path d="M0 308q100 12 200 0t200 5 200-4 200 3 200-3v291H0z" fill="url(#w)"/>'+plants+'</svg>';
  host.addEventListener('click',e=>{const g=e.target.closest('[data-plant]');if(g)onNote(Number(g.dataset.plant));});
  return {
    pulse(id){const g=host.querySelector('[data-plant="'+id+'"]');g.animate?.([{opacity:.55},{opacity:1}],{duration:250});},
    quiet(v){host.classList.toggle('quiet',v);},
    count(n){host.querySelectorAll('[data-plant]').forEach((g,i)=>g.style.opacity=i<n?'1':'.46');},prompt(){},
  };
}
