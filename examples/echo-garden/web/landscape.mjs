import * as T from './vendor/three.module.min.js';

// A seamless painted ridgeline surrounds the instruments so a turn of the head reveals the same horizon.
function ridge(x,layer) {
  let h=0;
  for(let k=1;k<=7;k++) h+=Math.cos(x*Math.PI*2*(k*k+layer*2)+k*4.9+layer*1.7)/(k*k*.80);
  return h;
}
function painterSky() {
  const canvas=document.createElement('canvas');canvas.width=2048;canvas.height=768;
  const c=canvas.getContext('2d'),w=canvas.width,h=canvas.height;
  const sky=c.createLinearGradient(0,0,0,h);
  [[0,'#223846'],[.28,'#55717b'],[.48,'#a9b8a8'],[.57,'#e7cda0'],[.72,'#92a797'],[1,'#355c5d']].forEach(([k,v])=>sky.addColorStop(k,v));
  c.fillStyle=sky;c.fillRect(0,0,w,h);
  const sunX=w*.727,sunY=h*.475;const glow=c.createRadialGradient(sunX,sunY,5,sunX,sunY,142);
  glow.addColorStop(0,'rgba(255,226,161,.44)');glow.addColorStop(1,'rgba(255,229,170,0)');
  c.fillStyle=glow;c.fillRect(sunX-144,sunY-144,288,288);
  c.fillStyle='#f2dfb4';c.beginPath();c.arc(sunX,sunY,12,0,Math.PI*2);c.fill();
  const layers=[['#bdc0a6',.56,11],['#a1b19f',.586,19],['#849d92',.62,25],['#66897e',.65,28],['#496e6d',.697,29]];
  layers.forEach(([color,y,amp],j)=>{
    c.beginPath();c.moveTo(0,h);for(let i=0;i<=w;i+=2)c.lineTo(i,y*h+amp*ridge(i/w,j+1));
    c.lineTo(w,h);c.closePath();c.fillStyle=color;c.fill();
  });
  const texture=new T.CanvasTexture(canvas);texture.colorSpace=T.SRGBColorSpace;texture.wrapS=T.RepeatWrapping;
  return texture;
}
const smoothStep=(a,b,x)=>Math.min(1,Math.max(0,(x-a)/(b-a)));
export function landscape(scene) {
  const sky=new T.Mesh(new T.SphereGeometry(34,48,24),new T.MeshBasicMaterial({map:painterSky(),side:T.BackSide,fog:false}));
  sky.rotation.y=.05;sky.position.y=1.23;scene.add(sky);
  // Keep the painted horizon available until the offline forest panorama has decoded.
  new T.TextureLoader().load(new URL('./assets/cedar-light.webp', import.meta.url).href, texture => {
    texture.colorSpace=T.SRGBColorSpace; texture.wrapS=T.RepeatWrapping;
    sky.material.map.dispose(); sky.material.map=texture; sky.material.needsUpdate=true;
  });
  const water=new T.Mesh(new T.PlaneGeometry(65,65),new T.ShaderMaterial({
    transparent:true,depthWrite:false,uniforms:{clock:{value:0}},vertexShader:`
      varying vec3 where; void main(){where=(modelMatrix*vec4(position,1.)).xyz; gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}
    `, fragmentShader:`
      varying vec3 where; uniform float clock;
      void main(){
        vec2 p=where.xz; float distanceAway=length(p-vec2(0.,1.));
        float wave=sin(p.y*15.+sin(p.x*2.1+p.y*1.25)+clock*.32)*.48 + sin(p.y*25.+p.x*4.+clock*.19)*.28;
        float marks=smoothstep(.40,.72,wave);
        vec3 nearWater=vec3(.24,.47,.49);vec3 farWater=vec3(.55,.70,.65);
        vec3 col=mix(nearWater,farWater,smoothstep(.0,17.,distanceAway));
        float glint=exp(-abs(p.x-(2.-p.y*.16))*.29)*smoothstep(0.,12.,distanceAway);
        col+=vec3(.10,.085,.044)*glint + vec3(.068,.079,.062)*marks*(.42+glint)*exp(-distanceAway*.014);
        gl_FragColor=vec4(col,.73);
        #include <colorspace_fragment>
      }`}));
  water.rotation.x=-Math.PI/2;water.position.y=.40;scene.add(water);
  const seeds=[];let state=2973;
  for(let i=0;i<1300;i++){state=(Math.imul(state,1_664_525) + 1_013_904_223)>>>0;seeds.push(state/4294967296);}
  let n=0;const rand=()=>seeds[n++%seeds.length];
  const horizonMaterials=['#819f9b','#658982','#4e7672'];
  for(let layer=0;layer<3;layer++){
    const radius=27-layer*5.0,positions=[],indices=[];
    const count=192;
    for(let i=0;i<=count;i++){
      const angle=i*2*Math.PI/count;
      const r=radius+.42*Math.sin(5*angle+.3);
      const top=2.50-.35*layer+(.75+.11*layer)*ridge(i/count,layer+6);
      positions.push(r*Math.cos(angle),.30,r*Math.sin(angle),r*Math.cos(angle),top,r*Math.sin(angle));
      if(i){const b=i*2;indices.push(b-2,b-1,b,b,b-1,b+1);}
    }
    const geo=new T.BufferGeometry();geo.setAttribute('position',new T.Float32BufferAttribute(positions,3));geo.setIndex(indices);geo.computeVertexNormals();
    scene.add(new T.Mesh(geo,new T.MeshBasicMaterial({color:horizonMaterials[layer],side:T.DoubleSide})));
  }
  // Tree silhouettes stay behind the play area and give the three mountain layers a readable scale.
  const treeCount=360,trees=new T.InstancedMesh(new T.ConeGeometry(1,1,6),new T.MeshBasicMaterial({color:'#4d716c'}),treeCount);
  const tree=new T.Object3D();
  for(let i=0;i<treeCount;i++){
    const a=rand()*2*Math.PI,frac=(a/(Math.PI*2)),r=16.8;
    const h=.16+rand()*.48;tree.scale.set(h*.18,h,h*.18);
    tree.position.set(r*Math.cos(a),1.77+.95*ridge(frac,8)+h*.28,r*Math.sin(a));
    tree.rotation.y=rand()*5;tree.updateMatrix();trees.setMatrixAt(i,tree.matrix);
  }
  scene.add(trees);
  const rockMat=new T.MeshStandardMaterial({color:'#61736a',roughness:.91});
  const stones=new T.InstancedMesh(new T.IcosahedronGeometry(1,1),rockMat,53);
  const helper=new T.Object3D();
  for(let i=0;i<stones.count;i++){
    const side=i%2?1:-1,z=-1.2-rand()*12,x=side*(3.0+rand()*5.7);
    helper.position.set(x,.43,z);helper.scale.set(.22+rand()*.78,.08+rand()*.34,.16+rand()*.6);
    helper.rotation.set(.08*rand(),6.28*rand(),.12*rand());helper.updateMatrix();stones.setMatrixAt(i,helper.matrix);
  }
  scene.add(stones);
  const reed=new T.InstancedMesh(new T.ConeGeometry(.021,1,5),new T.MeshStandardMaterial({color:'#677e68',roughness:.87}),200);
  for(let i=0;i<reed.count;i++){
    const side=i%2?1:-1,z=-1.2-rand()*8,x=side*(2.25+rand()*4);
    const ht=.13+rand()*.38;helper.position.set(x,.42+ht*.5,z);helper.scale.set(.7+rand(),ht,.6);
    helper.rotation.set(.22*rand(),rand()*6.28,(rand()-.5)*.55);helper.updateMatrix();reed.setMatrixAt(i,helper.matrix);
  }
  scene.add(reed);
  const pad=new T.InstancedMesh(new T.CircleGeometry(1,17,0,Math.PI*1.91),new T.MeshStandardMaterial({color:'#769179',roughness:.72,side:T.DoubleSide}),64);
  for(let i=0;i<pad.count;i++){
    const side=i%2?1:-1,x=side*(.55+rand()*5.6),z=-.7-rand()*7,r=.045+rand()*.17;
    helper.rotation.set(-Math.PI/2,0,rand()*6.28);helper.scale.set(r,r*.88,1);helper.position.set(x,.414,z);
    helper.updateMatrix();pad.setMatrixAt(i,helper.matrix);
  }
  scene.add(pad);
  const reflection=new T.DirectionalLight('#ffe4ad',2.25);reflection.position.set(-3,6,2);scene.add(reflection);
  const rim=new T.DirectionalLight('#bfdcdd',1.46);rim.position.set(3,2,-4);scene.add(rim);
  scene.add(new T.HemisphereLight('#e2e5cf','#526c6a',1.55));
  return t=>{water.material.uniforms.clock.value=smoothStep(0,2,t)*t;};
}
