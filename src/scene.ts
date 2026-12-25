import type { Sky, growth } from './island'

export type Mood = 'focus'|'break'|'rest'|'idle'
export type Scene = {
  sky: Sky
  mood: Mood
  island: ReturnType<typeof growth>
  rain: boolean
}

// The 216 x 108 stage doubles as the illustration in exported postcards.
const palette = {
  dawn:  ['#858de4','#fbb0b7','#ffeaa7','#fff0d6','#f3aec1','#987eb9','#5165b5','#74bdce','#fff1c9'],
  day:   ['#318ce1','#61d3f7','#c5f8fa','#fffdf1','#b3e6f6','#509dc1','#1373ba','#28dbcf','#ebfff2'],
  dusk:  ['#725aaf','#ed798e','#ffd486','#fff0ab','#ee9d9c','#97628d','#6257a7','#ed929b','#ffd79b'],
  night: ['#171c50','#334b91','#977bc5','#acb9ed','#5860a2','#323579','#192e63','#3373a4','#91e8f2']
}

type Ctx = CanvasRenderingContext2D
type Paint = (x:number,y:number,w:number,h:number,c:string)=>void

const coat:Record<string,string> = {
  '#':'#472d40', f:'#ffefd0', o:'#e99b58', w:'#fff9e9', p:'#fa9385', s:'#c67c56', g:'#1cb79c'
}
const miso = [
  '  ##         ##  ',
  ' #oo#       #oo# ',
  ' #opo#######opo# ',
  ' #pooofffffooop# ',
  ' #oooffffffffoo# ',
  '#oooffffffffffoo#',
  '#fffffffffffffff#',
  '#ff##ffwwwff##ff#',
  '#ff##fwpppwf##ff#',
  '#ppffww###wwffpp#',
  ' #ffwwwwwwwwwff# ',
  '  ##ggggogggg##  ',
  '  #offwwwwwwfo#  ',
  ' #ooffwwwwwwfoo# ',
  ' #ofwwwwwwwwwfo# ',
  ' #www#wwwww#www# ',
  '  #############  '
]

function stamp(p:Paint, x:number,y:number, rows:string[], colors:Record<string,string>) {
  rows.forEach((row,j) => {
    for (let i=0;i<row.length;) {
      const key = row[i]
      let end = i+1
      while (row[end]===key) end++
      if (colors[key]) p(x+i,y+j,end-i,1,colors[key])
      i=end
    }
  })
}

function companion(p:Paint,x:number,y:number,mood:Mood,t:number,pet:boolean) {
  const bob = pet ? -2 : Math.floor(t/7)%2
  p(x-3,y+16,23,2,'#723e494d')
  p(x+15,y+12,6,4,coat['#'])
  p(x+19,y+9+bob,3,5,coat['#'])
  p(x+15,y+13,5,2,coat.o)
  p(x+20,y+10+bob,1,4,coat.w)
  stamp(p,x,y+bob,miso,coat)
  if (pet || mood==='idle' || t%31===0) {
    for (const i of [3,12]) {
      p(x+i-1,y+7+bob,4,2,coat.f)
      p(x+i-1,y+8+bob,4,1,coat['#'])
      if (pet) p(x+i,y+7+bob,2,1,coat['#'])
    }
  }
  if (mood==='focus') {
    p(x+2,y+11,13,7,'#293855')
    p(x+3,y+12,11,5,'#6684a0')
    p(x+7,y+13,3,2,'#baffde')
    p(x,y+17,17,1,'#293855')
    p(x+(t%2?1:14),y+14,2,2,coat.f)
  } else if (mood==='break') {
    p(x+12,y+10,1,4,'#503459')
    p(x+10,y+13,6,4,'#d34e51')
    p(x+11,y+13,4,3,'#ffc35e')
  }
  if (pet) stamp(p,x+15,y-8,[' rr rr ','rrrrrrr','rrrrrrr',' rrrrr ','  rrr  ','   r   '],{r:'#fc4b69'})
  else if (mood==='idle') stamp(p,x+17,y-4+bob,['zzzz','  z ',' z  ','zzzz'],{z:'#ffffff'})
}

export function drawScene(ctx:Ctx, scene:Scene, t=0, pet=false) {
  const {island,sky,mood,rain} = scene
  const [zenith,mid,horizon,white,shade,far,deep,lagoon,glint] = palette[sky]
  const night = sky==='night'
  const p:Paint = (x,y,w,h,c) => {
    ctx.fillStyle=c
    ctx.fillRect(Math.round(x),Math.round(y),Math.round(w),Math.round(h))
  }
  // Integral scanlines keep shorelines crisp when displayed at 2x.
  function oval(x:number,y:number,rx:number,ry:number,c:string) {
    for(let j=-ry;j<=ry;j++){
      const r = Math.round(rx*Math.sqrt(1-(j/(ry+.32))**2))
      p(x-r,y+j,2*r+1,1,c)
    }
  }
  function wash(y:number,h:number,a:string,b:string,c:string) {
    const g = ctx.createLinearGradient(0,y,0,y+h)
    g.addColorStop(0,a); g.addColorStop(.62,b); g.addColorStop(1,c)
    ctx.fillStyle=g
    ctx.fillRect(0,y,216,h)
  }
  const spark=(x:number,y:number,c:string) => { p(x-1,y,3,1,c); p(x,y-2,1,5,c) }
  const wave=Math.floor(t/3)%2
  wash(0,47,zenith,mid,horizon)
  if(night) {
    for(let i=1;i<62;i++) p(i*61%216,i*i%34,1,1,i%4===0?glint:white)
    spark(82,9,white); spark(190,19,white)
  }
  const sy = sky==='day'?16:night?17:33
  oval(153,sy,10,10,night?'#fbf5d5':'#fff4b2')
  if(night) oval(149,sy-3,8,8,mid)
  function cloud(x:number,y:number,n:number) {
    oval(x,y,n*3,2,shade)
    oval(x-n,y-2,n,n-1,shade)
    oval(x+n,y-2,n+2,n,shade)
    oval(x,y-4,n+1,n,white)
    oval(x+n,y-3,n,n-2,white)
    oval(x-n-2,y-2,n,3,white)
    p(x-3*n+4,y-1,4*n,1,white)
    p(x+3*n+2,y+2,n,1,white)
  }
  for (const [x,y,n] of [[12,25,8],[80,15,4],[201,31,9],[114,38,5],[44,36,4]]) {
    cloud((x+40+Math.floor(t/5))%296-40,y,n)
  }
  for (let x=0;x<216;x++) {
    const d=Math.min(x,215-x)
    const h=Math.round(Math.max(0,15-d*.27+3*Math.sin(x/5)+Math.sin(x/1.9)))
    p(x,47-h,1,h,far)
    p(x,47-h/2,1,Math.ceil(h/2),deep)
  }
  wash(46,62,deep,lagoon,deep)
  p(0,46,216,1,glint)
  for(let i=0;i<122;i++) {
    const y=48+i*i%59
    const x=(i*71+Math.round(2*Math.sin(t*.45+i)))%216
    p(x,y,2+i%9,1,i%3?glint+'70':deep+'66')
    if (i<24) p(153+Math.sin(i*7+t*.3)*9,48+i,1+i%10,1,white+'af')
  }
  for(const [x,y] of [[14,67],[59,96],[181,90],[196,54],[36,55],[144,99]]) {
    if((x+t)%17<5) spark(x,y,glint)
  }
  if (island.level>=50) {
    for(const x of [15,194]) {
      oval(x,55,14,3,white); oval(x,54,12,3,'#dbad77')
      oval(x,52,8,3,'#1c8669'); oval(x+3,51,5,3,'#73ba5e')
    }
  }
  if (island.level>=20) {
    const x=26+Math.round(Math.sin(t/24)*10)
    p(x,52+wave,14,2,'#783d4f'); p(x+2,54+wave,10,1,'#eb8a66')
    for(let i=0;i<11;i++) p(x+7-i*.6,41+i+wave,1+i*.6,1,'#fff6dc')
    p(x+9,45+wave,3,6,'#ef6358')
  }
  oval(108,77,78,18,lagoon)
  oval(108,76,74+wave,16,glint)
  oval(108,76,71,15,'#53bfa5')
  oval(108,75,69,14,'#df9364')
  oval(108,73,68,14,'#ffce80')
  oval(105,72,62,12,'#ffe5a1')
  oval(105,69,51,9,'#ffefb8')
  for(let i=0;i<46;i++) p(57+i*31%102,70+i*i%14,1+i%3,1,i%3?'#efb36e':'#fffae1')
  if(island.level>=5) {
    for(let i=0;i<10;i++) {
      p(159+i*3,73+i,3,8,'#713f41'); p(159+i*3,72+i,3,7,'#ae6853')
      p(159+i*3,72+i,2,6,'#ecaa62')
    }
    for(const i of [0,1,2]) {
      p(163+i*12,76+i*4,3,10,'#623845'); p(163+i*12,76+i*4,3,2,'#ffc88a')
    }
  }
  const green=['#135965','#16806a','#3dab66','#8ad65d','#cfeb77']
  function bush(x:number,y:number,r:number) {
    oval(x,y,r+1,r-1,green[0]); oval(x-1,y-1,r,r-1,green[1])
    oval(x-1,y-3,r-1,r-2,green[2]); oval(x-2,y-r+1,r-2,2,green[3])
    p(x-2,y-r-1,2,1,green[4])
  }
  oval(106,65,52,9,green[1]); oval(106,63,50,8,green[3])
  for(const [x,y,r] of [[66,63,9],[80,60,9],[93,61,5],[109,60,6],[122,61,9],[147,61,11],[157,63,7]]) bush(x,y,r)
  if(island.level>=10) {
    for(let i=0;i<29;i++) p(158-i*.11,28+i,8+i*.22,1,i%14<7?'#fffae1':'#e4574f')
    p(155,26,14,3,'#463950'); p(157,20,10,6,'#ffcf58'); p(160,20,3,6,'#fffaaf')
    for(let i=0;i<7;i++) p(161-i,13+i,2*i+2,1,'#e9574a')
    p(161,9,2,5,'#463950')
    if(night) p(167,22,49,2,'#ffec9288')
  }
  if(island.level>=3) {
    oval(134,69,23,4,'#ae785c')
    p(117,46,35,23,'#673f46'); p(119,46,22,21,'#ffda86')
    for(let i=0;i<5;i++) p(119,50+i*4,21,1,'#ecaa63')
    p(142,50,8,17,'#af634c')
    p(122,54,8,14,'#6b4041'); p(123,55,6,12,'#319b91'); p(127,61,1,1,'#ffcf54')
    for(const x of [132,143]) {
      p(x,54,7,9,'#703e3a');p(x+1,55,5,7,night?'#fff297':'#9fe9e6')
      p(x+3,55,1,7,'#9f5845');p(x+1,58,5,1,'#9f5845')
    }
    p(141,31,6,12,'#984947');p(140,30,8,2,'#693943')
    for(let i=0;i<18;i++) {
      p(129-i,33+i,2*i+13,1,'#7a3442')
      p(130-i,33+i,2*i+10,1,i%4===0?'#b33f42':'#f56442')
      p(130-i,33+i,2*i,1,'#ffbb69')
      p(130-i,33+i,2,1,'#fff2a5')
    }
    p(126,44,6,5,'#7a4047');p(127,45,4,3,'#ffdb69')
    p(119,68,14,2,'#ce8256');p(118,70,16,1,'#ae6353')
  }
  function palm(x:number,y:number,size:number) {
    const a=Math.sin(t*.4)
    for(let i=0;i<size;i++) {
      const dx=Math.floor(i*i/size*.28)
      p(x+dx-2,y+i,5,1,'#633c48')
      p(x+dx-2,y+i,3,1,i%5===0?'#9d5443':'#df8853')
      p(x+dx-2,y+i,1,1,'#ffd480')
    }
    for(const sign of [-1,1]) for(const [length,rise,drop] of [[17,15,5],[26,8,9],[17,2,17]]) {
      const len=Math.floor(length*size/36)
      for(let i=0;i<len;i++) {
        const f=i/len
        const yy=y+(-rise*Math.sin(f*2.5)+f*f*drop+a*f)*size/36
        const h=2+Math.round(Math.sin(f*Math.PI)*5)-(i%6===0?2:0)
        p(x+sign*i,yy,1,h+1,green[0]);p(x+sign*i,yy-1,1,h,green[1])
        p(x+sign*i,yy-1,1,h*.58,green[2]);p(x+sign*i,yy-2,1,2,green[3])
      }
    }
    oval(x-2,y+2,3,3,'#873f37');oval(x+3,y+4,3,3,'#ac5434')
    p(x+2,y+2,2,1,'#ffd763')
  }
  palm(78,39,25); palm(54,32,40)
  for(const [x,y,r] of [[52,70,6],[62,70,7],[72,69,5],[151,69,5],[161,68,6]]) bush(x,y,r)
  if(island.sun) for(let i=0;i<12;i++) {
    const x=i%2?49+i*2:149+i*1.5,y=66+(i*7)%6
    oval(x,y,2,2,i%3?'#ff6b62':'#fff6c4');p(x,y,1,1,'#ffce48')
  }
  if(island.joy) {
    p(83,59,2,20,'#ab6357')
    for(let i=0;i<7;i++) {
      p(81-i*1.5,55+i,6+i*3,1,'#f34c66')
      p(82-i*.6,55+i,3+i*1.2,1,'#fff2d5')
    }
  }
  stamp(p,135,79,['  *  ','*****',' *** ',' * * '],{'*':'#ea7955'})
  if(sky!=='day') p(0,46,216,62,night?'#1b185b82':sky==='dusk'?'#e547532e':'#eea1a628')
  if(night && island.level>=3) {
    for(const x of [133,144]) {p(x,55,2,7,'#ffcd60'); p(x+3,55,2,7,'#fffaa2')}
  }
  companion(p,97,63,mood,t,pet)
  if(rain) {
    p(0,0,216,108,'#293b6940')
    for(let i=0;i<65;i++) p((i*53+Math.floor(t/2))%216,(i*31+4*t)%108,1,3,'#e7ffff88')
  }
}
