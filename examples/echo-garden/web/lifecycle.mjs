// The XR compositor, Android Activity and browser page can each cover the same garden.
export function watchGardenVisibility(page,host,interrupt) {
  let session=null, nativeVisible=true, pagePresent=true;
  const available=()=>nativeVisible&&pagePresent&&!page.hidden&&(!session||session.visibilityState==='visible');
  const check=()=>{if(!available())interrupt();};
  function end() {
    if(!session)return;
    session.removeEventListener('visibilitychange',check);
    session.removeEventListener('end',end);
    session=null;
    interrupt();
  }
  page.addEventListener('visibilitychange',check);
  host.addEventListener('pagehide',()=>{pagePresent=false;interrupt();});
  host.addEventListener('pageshow',()=>{pagePresent=true;check();});
  host.addEventListener('garden-background',()=>{nativeVisible=false;interrupt();});
  host.addEventListener('garden-foreground',()=>{nativeVisible=true;check();});
  return {
    available,
    watch(next) {
      if(next===session)return;
      if(session)end();
      session=next;
      session.addEventListener('visibilitychange',check);
      session.addEventListener('end',end);
      check();
    },
  };
}
