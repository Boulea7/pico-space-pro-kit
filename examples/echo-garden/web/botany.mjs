import * as T from './vendor/three.module.min.js';
import { PLANTS } from './score.mjs';

const pi = Math.PI;
const mat = (color, roughness=.6, metalness=.04) => new T.MeshStandardMaterial({color, roughness, metalness, side:T.DoubleSide});
const moss=mat('#60846c'), stem=mat('#809367'), vein=mat('#d0b87d',.42,.15);
const jade=mat('#81a89a'), brass=mat('#dbaf67',.31,.42), ivory=mat('#e9e5ba');
const stone=mat('#506d6d',.94), rock=mat('#81958b',.94);
const sphere=new T.SphereGeometry(1,14,10), pebble=new T.IcosahedronGeometry(1,1);
const spike=new T.OctahedronGeometry(1,0);
function mesh(g, geometry, material, x=0,y=0,z=0) {
  const m=new T.Mesh(geometry,material); m.position.set(x,y,z); g.add(m); return m;
}
function bulb(g,m,x,y,z,a,b,c,geo=sphere) {
  const s=mesh(g,geo,m,x,y,z); s.scale.set(a,b,c); return s;
}
function tube(g,m,points,r=.012) {
  const curve=new T.CatmullRomCurve3(points.map(p=>new T.Vector3(...p)));
  return mesh(g,new T.TubeGeometry(curve,Math.max(8,points.length*3),r,5,false),m);
}
function petalGeometry() {
  const positions=[],indices=[];
  for(let i=0;i<=8;i++) for(let j=0;j<=4;j++) {
    const t=i/8, u=(j-2)/2;
    positions.push(u*(.025+.29*Math.sin(pi*t)**.78),t,.22*t*t+.13*(1-u*u)*Math.sin(pi*t));
    if(i&&j) {const n=i*5+j;indices.push(n-6,n-5,n,n-6,n,n-1);}
  }
  const geo=new T.BufferGeometry(); geo.setAttribute('position',new T.Float32BufferAttribute(positions,3));
  geo.setIndex(indices); geo.computeVertexNormals(); return geo;
}
const blade=petalGeometry();
function leaf(g,m,x,y,z,angle,l,w,tilt=.48) {
  const a=mesh(g,blade,m,x,y,z); a.rotation.order='YXZ';
  a.rotation.y=angle; a.rotation.x=tilt; a.scale.set(w,l,l); return a;
}
function whorl(g,m,y,n,l,w,tilt,start=0) {
  for(let i=0;i<n;i++) leaf(g,m,0,y,0,(2*pi*i/n)+start,l,w,tilt);
}
const bellShape=new T.LatheGeometry([[0,.12],[.026,.116],[.055,.089],[.065,.047],[.064,.012],[.083,-.028],[.095,-.045],[.083,-.049]].map(p=>new T.Vector2(...p)),14);
function bells(g,m) {
  tube(g,stem,[[-.03,-.23,0],[-.015,.01,-.01],[.023,.19,0],[.095,.288,.025],[.20,.27,.028],[.205,.19,.04]]);
  for(const [x,y,z,k] of [[.20,.135,.04,.80],[.105,.08,.09,.93],[-.10,.012,.03,1.02]]) {
    tube(g,stem,[[.038,.15,0],[x,.19,z],[x,y+.08,z]],.008);
    const b=mesh(g,bellShape,m,x,y,z); b.scale.setScalar(k);
    bulb(g,brass,x,y-.021,z,.022,.046,.022);
  }
  leaf(g,moss,-.02,-.21,0,-1.4,.33,.34,.62);leaf(g,jade,-.02,-.21,0,2.1,.36,.33,.76);
}
function lotus(g,m) {
  whorl(g,moss,-.16,7,.23,.35,1.25);
  whorl(g,mat('#cf9093'),-.12,10,.32,.41,1.04,.16);
  whorl(g,m,-.09,8,.31,.34,.69);
  whorl(g,ivory,-.045,5,.20,.20,.72,.23);
  bulb(g,brass,0,.025,0,.07,.05,.07);
  for(let i=0;i<9;i++) {const a=2*pi*i/9;bulb(g,ivory,.052*Math.cos(a),.085,.052*Math.sin(a),.008,.024,.008);}
}
function crystal(g,m) {
  for (const [x,y,z,r,h,t] of [[-.09,.026,.025,.082,.21,.34],[.012,.10,0,.099,.31,-.06],[.117,.006,.025,.079,.19,-.40],[.04,-.05,.11,.061,.15,-.14],[-.13,-.037,-.05,.047,.12,.53]]) {
    const p=bulb(g,m,x,y,z,r,h,r,spike);p.rotation.z=t;
    const rim=new T.LineSegments(new T.EdgesGeometry(spike),new T.LineBasicMaterial({color:'#dcefed',transparent:true,opacity:.62}));
    p.add(rim);
  }
  whorl(g,jade,-.18,6,.18,.21,1.13,.2);
}
function wheat(g,m) {
  for(let j=-1;j<=1;j++){
    const x=.115*j, h=j===0?.32:.23;
    tube(g,stem,[[0,-.21,0],[x*.4,.02,.005],[x,h,0]],.009);
    for(let k=0;k<5;k++){
      const y=.045+k*.045;
      for(const side of [-1,1]) {
        const q=bulb(g,m,x*(y/h)+side*(.029-.003*k),y,0,.025,.058,.025);
        q.rotation.z=-side*.52;
      }
    }
  }
  leaf(g,jade,0,-.18,0,-1.4,.28,.22,1);
}
function fern(g,m) {
  const pts=[[-.07,-.20,0],[-.04,-.03,0],[.015,.13,0]];
  for(let i=0;i<=22;i++){
    const a=pi+i*.25,r=.105*(1-i/28);
    pts.push([.12+r*Math.cos(a),.16-r*Math.sin(a),-.013]);
  }
  tube(g,m,pts,.022);
  for(let i=0;i<7;i++) {
    const y=-.15+i*.043;
    leaf(g,i%2?m:jade,-.05+.011*i,y,0,i%2?1.5:-1.5,.15-.008*i,.18,.95);
  }
}
function lantern(g,m) {
  tube(g,stem,[[-.07,-.18,0],[-.10,.1,-.025],[-.03,.28,0],[.10,.26,0],[.11,.17,.01]]);
  const b=bulb(g,m,.09,.05,.015,.115,.145,.115,new T.SphereGeometry(1,8,7));b.rotation.y=.2;
  for(let i=0;i<8;i++){
    const a=(i/8)*2*pi+.2;
    tube(g,vein,[[.09,.18,.015],[.09+.091*Math.cos(a),.105,.015+.091*Math.sin(a)],[.09+.11*Math.cos(a),.045,.015+.11*Math.sin(a)],[.09+.083*Math.cos(a),-.035,.015+.083*Math.sin(a)],[.09,-.09,.015]],.004);
  }
  bulb(g,brass,.09,-.11,.015,.012,.039,.012);
  leaf(g,moss,-.07,-.18,0,-1.4,.23,.27,.97);
}
// Bake the static petals into one draw per material before cloning their water reflections.
function batchCrown(crown) {
  crown.updateMatrixWorld(true);
  const relative=new T.Matrix4(),inverse=crown.matrixWorld.clone().invert(),batches=new Map(),original=[];
  crown.traverse(item=>{
    if(!item.isMesh)return;
    original.push(item);
    const source=item.geometry.index?item.geometry.toNonIndexed():item.geometry.clone();
    relative.multiplyMatrices(inverse,item.matrixWorld);source.applyMatrix4(relative);
    let group=batches.get(item.material);
    if(!group){group={positions:[],normals:[]};batches.set(item.material,group);}
    group.positions.push(...source.attributes.position.array);group.normals.push(...source.attributes.normal.array);
    source.dispose();
  });
  original.forEach(item=>{
    for(const child of [...item.children])crown.attach(child);
    item.removeFromParent();
  });
  batches.forEach(({positions,normals},material)=>{
    const geo=new T.BufferGeometry();geo.setAttribute('position',new T.Float32BufferAttribute(positions,3));
    geo.setAttribute('normal',new T.Float32BufferAttribute(normals,3));geo.computeBoundingSphere();
    crown.add(new T.Mesh(geo,material));
  });
}
export function plantModel(id) {
  const group=new T.Group(), p=PLANTS[id], material=mat(p.color,id===2?.27:.56,id===2?.22:.055);
  material.emissive.set(p.color); material.emissiveIntensity=.055;
  group.position.set(...p.pos);
  const crown=new T.Group(); group.add(crown);
  [bells,lotus,crystal,wheat,fern,lantern][id](crown,material);
  batchCrown(crown);
  bulb(group,stone,0,-.232,0,.224,.061,.155,pebble);
  const bed=bulb(group,rock,.025,-.215,.007,.178,.055,.138,pebble);bed.rotation.y=id;
  const halo=new T.Mesh(new T.RingGeometry(.225,.233,46),new T.MeshBasicMaterial({color:p.color,transparent:true,opacity:.42,depthWrite:false,side:T.DoubleSide}));
  halo.rotation.x=-pi/2;halo.position.y=-.239;group.add(halo);
  const target=mesh(group,new T.SphereGeometry(.29,10,8),new T.MeshBasicMaterial({visible:false}),0,.015,0);
  target.userData.note=id;
  return {group,crown,halo,material,target,hit:0};
}
