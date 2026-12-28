# redraws blinks, half-lids and mouths on each face, and builds smug / shocked eyes
import numpy as np, cv2, json
from PIL import Image, ImageDraw
from pathlib import Path
D=str(Path(__file__).parent/'work')+'/'
Z=8
# eyes: centre, half width, half height; iris: centre, radii; mouth: centre, half width of the drawn mouth, box to clear
F={
'cinder-happy':dict(tilt=-8,ink=(66,22,26),eyes=[(239.5,186,18,21.5),(315,174.5,19.5,22)],iris=[(244.5,188,10.5,18),(313,177.5,11.5,17.5)],mouth=(283,231),clear=(27,22),s=1.0,mood=1,brow=[(227,156.5),(238,160),(252,166)]),
'cinder-hyped':dict(tilt=-12,ink=(66,22,26),eyes=[(321.5,209,20,22),(407,189.5,20.5,22.5)],mouth=(377,255),clear=(34,26),s=1.12,mood=1),
'cinder-salty':dict(tilt=-7,ink=(66,22,26),eyes=[(233.5,209.5,19.5,19.5),(312,196.5,20.5,20.5)],mouth=(278,252),clear=(15,12),s=.95,mood=-1),
'reef-happy':dict(tilt=17,ink=(30,30,38),eyes=[(329,144.5,16.5,13.5),(388,160,14,12.5)],mouth=(343,192),clear=(26,14.5),s=.88,mood=1),
'reef-hyped':dict(tilt=15,ink=(30,30,38),eyes=[(328.5,143,16.5,17),(386.5,157.5,13.5,15)],iris=[(326.5,144.5,8,13),(381.5,158.5,7,11.5)],mouth=(343,194),clear=(26,19),s=.88,mood=1),
'reef-salty':dict(tilt=10,ink=(30,30,38),eyes=[(260.5,146.5,17.5,11.5),(318.5,160.5,13.5,10.5)],mouth=(277,200.5),clear=(18,8),s=.82,mood=-1)}
def rot(c,t,p): a=np.radians(t); return (c[0]+p[0]*np.cos(a)-p[1]*np.sin(a),c[1]+p[0]*np.sin(a)+p[1]*np.cos(a))
def bez(P,n=40):
    t=np.linspace(0,1,n)[:,None]; P=[np.array(p,float) for p in P]
    return (1-t)**2*P[0]+2*t*(1-t)*P[1]+t*t*P[2] if len(P)==3 else (1-t)**3*P[0]+3*t*(1-t)**2*P[1]+3*t*t*(1-t)*P[2]+t**3*P[3]
class Pad:
    def __init__(s,k):
        s.a=np.asarray(Image.open(D+k+'.png').convert('RGBA')).copy(); s.h,s.w=s.a.shape[:2]; s.rgb=s.a[...,:3].astype(float); s.al=np.zeros((s.h,s.w)); s.k=k
    def ell(s,c,rx,ry,t,e=1):
        m=Image.new('L',(s.w*2,s.h*2),0); P=[rot((c[0]*2,c[1]*2),t,(rx*2*np.sign(np.cos(q))*abs(np.cos(q))**e,ry*2*np.sign(np.sin(q))*abs(np.sin(q))**e)) for q in np.linspace(0,6.283,80)]; ImageDraw.Draw(m).polygon(P,fill=255); return np.asarray(m.resize((s.w,s.h),Image.BOX))/255.
    def skin(s,m,c,r):   # smooth skin over mask m, colour fitted from the skin around it
        y,x=np.mgrid[0:s.h,0:s.w]; near=(np.hypot(x-c[0],y-c[1])<r)&(cv2.dilate(m.astype(np.float32),np.ones((3,3)))<.02); R=s.rgb
        sk=near&(R[...,0]>205)&(R[...,1]>150)&(R[...,2]>105)&(R[...,0]-R[...,2]>22)&(R[...,0]-R[...,2]<112)
        med=np.median(R[sk],0); sk&=np.abs(R-med).sum(-1)<42
        X=np.stack([np.ones(sk.sum()),(x[sk]-c[0])/r,(y[sk]-c[1])/r],-1); co,*_=np.linalg.lstsq(X,R[sk],rcond=None); co[1:]*=.6
        fill=np.stack([np.ones((s.h,s.w)),(x-c[0])/r,(y-c[1])/r],-1)@co; m=cv2.GaussianBlur(m.astype(np.float32),(0,0),.9)
        s.rgb=s.rgb*(1-m[...,None])+fill*m[...,None]; s.al=np.maximum(s.al,m)
    def draw(s,fn):
        im=Image.new('RGBA',(s.w*Z//4,s.h*Z//4)); box=fn.box; x0,y0,x1,y1=box; W,H=(x1-x0),(y1-y0); im=Image.new('RGBA',(W*Z,H*Z),(0,0,0,0)); fn(ImageDraw.Draw(im),lambda P:[((p[0]-x0)*Z,(p[1]-y0)*Z) for p in P],im)
        q=np.asarray(im.convert('RGBa').resize((W,H),Image.LANCZOS)).astype(float); A=q[...,3:]/255.; reg=s.rgb[y0:y1,x0:x1]; s.rgb[y0:y1,x0:x1]=np.clip(q[...,:3]+reg*(1-A),0,255); s.al[y0:y1,x0:x1]=np.maximum(s.al[y0:y1,x0:x1],A[...,0])
    def save(s,name):
        ys,xs=np.where(s.al>.004); x0,y0,x1,y1=xs.min()-1,ys.min()-1,xs.max()+2,ys.max()+2; o=np.dstack([s.rgb,s.al*255])[y0:y1,x0:x1].round().astype(np.uint8); f=f'face/{s.k}-{name}.png'; Image.fromarray(o).save(D+f); return dict(src=f,x=int(x0),y=int(y0),w=int(x1-x0),h=int(y1-y0))
def stroke(d,T,C,w,ink,a=.25,b=.25):   # tapered ink line
    C=np.array(C); g=np.gradient(C,axis=0); n=np.stack([-g[:,1],g[:,0]],-1); n/=np.linalg.norm(n,axis=1)[:,None]+1e-9; t=np.linspace(0,1,len(C)); ww=w/2*np.minimum(1,np.minimum((t+.06)/a,(1.06-t)/b))[:,None]
    d.polygon(T([tuple(p) for p in np.vstack([C+n*ww,(C-n*ww)[::-1]])]),fill=ink+(255,))
def boxed(box):
    def w(f): f.box=tuple(int(v) for v in box); return f
    return w
def eye(p,f,mode):
    for i,(x,y,rx,ry) in enumerate(f['eyes']):
        t=f['tilt']; c=(x,y); lash=f['ink']; cin=p.k[0]=='c'; out=-1 if i==0 else 1; L=lambda u,v:rot(c,t,(u*rx,v*ry)); B=boxed((x-rx-12,y-ry-12,x+rx+12,y+ry+12))
        if mode=='blink':
            p.skin(p.ell(c,rx+1.5,ry+1.5,t),c,rx*2.3)
            @B
            def g(d,T,im):
                stroke(d,T,bez([L(-.88,.12 if out<0 else .3),L(0,.86),L(.88,.3 if out<0 else .12)]),3.5 if cin else 3.0,lash,.3,.3)
                stroke(d,T,bez([L(-.6,-.12),L(0,.12),L(.6,-.12)]),1.1,lash,.5,.5)
                if cin:
                    for q in(0,.26): stroke(d,T,bez([L(out*(.84-q),.2+q*.6),L(out*(1.02-q),.36+q*.6),L(out*(1.16-q),.4+q*.7)]),1.9,lash,.1,.9)
            p.draw(g)
        if mode=='joy':   # squeezed shut from laughing: two arches
            p.skin(p.ell(c,rx+1.5,ry+1.5,t),c,rx*2.3)
            @B
            def g(d,T,im):
                stroke(d,T,bez([L(-.92,.42),L(-.5,-.62),L(.5,-.62),L(.92,.42)]),4.4 if cin else 3.8,lash,.22,.22)
                if cin: stroke(d,T,bez([L(out*.86,.26),L(out*1.04,.24),L(out*1.2,.08)]),2.2,lash,.1,.9)
            p.draw(g)
        if mode in('half','lid'):
            cut={'half':.12,'lid':-.18}[mode]; e=p.ell(c,rx+1.5,ry+1.5,t); yy,xx=np.mgrid[0:p.h,0:p.w]; a=np.radians(t); v=(-(xx-x)*np.sin(a)+(yy-y)*np.cos(a))/ry
            u=((xx-x)*np.cos(a)+(yy-y)*np.sin(a))/rx; line=cut+.10*u*u*(1 if mode=='half' else 1); p.skin(e*(v<line),c,rx*2.3)
            @B
            def g(d,T,im):
                C=[L(q,cut+.10*q*q) for q in np.linspace(-.98,.98,30)]; stroke(d,T,C,3.7 if cin else 3.2,lash,.25,.25)
                stroke(d,T,bez([L(-.62,-.62),L(0,-.86),L(.62,-.62)]),1.2,lash,.5,.5)
                if cin: stroke(d,T,bez([L(out*.9,cut+.05),L(out*1.05,cut-.02),L(out*1.2,cut-.16)]),2,lash,.1,.9)
            p.draw(g)
        if mode=='small':   # shock: irises shrink, white shows all round
            ix,iy,ax,ay=f['iris'][i]; src=p.rgb.copy(); m=p.ell((ix,iy+1.2),ax+1,ay+.4,0); top=iy-ay+3.2; yy,xx=np.mgrid[0:p.h,0:p.w]; m=m*(yy>top); w=np.array([250,248,248.])
            m=cv2.GaussianBlur(m.astype(np.float32),(0,0),.6)[...,None]; p.rgb=p.rgb*(1-m)+w*m; p.al=np.maximum(p.al,m[...,0])
            k=.58; n=cv2.warpAffine(src.astype(np.float32),np.float32([[k,0,ix*(1-k)],[0,k,iy*(1-k)+1]]),(p.w,p.h),flags=cv2.INTER_AREA); m=cv2.GaussianBlur(p.ell((ix,iy+1),ax*k*.96,ay*k*.93,0).astype(np.float32),(0,0),.4)[...,None]
            p.rgb=p.rgb*(1-m)+n*m; p.al=np.maximum(p.al,m[...,0])
def brow(p,f,P):
    a,b,c=f['brow']; m=Image.new('L',(p.w*2,p.h*2),0); ImageDraw.Draw(m).line([(q[0]*2,q[1]*2) for q in(a,b,c)],fill=255,width=11); m=np.asarray(m.resize((p.w,p.h),Image.BOX))/255.; R=p.rgb; p.skin(m,b,34)
    @boxed((a[0]-10,a[1]-24,c[0]+14,c[1]+12))
    def g(d,T,im): stroke(d,T,bez(P),2.4,f['ink'],.35,.35)
    p.draw(g)
def mouth(p,f,kind):
    c=f['mouth']; t=f['tilt']; s=f['s']; md=f['mood']; ink=f['ink']; dark=(112,42,50); tong=(208,108,110)
    p.skin(p.ell(c,*f['clear'],t,.62),c,50); L=lambda u,v:rot(c,t,(u*s,v*s)); w=2.5*max(s,.9)
    @boxed((c[0]-44,c[1]-34,c[0]+44,c[1]+44))
    def g(d,T,im):
        def cave(top,bot,teeth,tongue):
            o=np.vstack([top,bot[::-1]]); P=T([tuple(q) for q in o]); M=Image.new('L',im.size,0); ImageDraw.Draw(M).polygon(P,fill=255); col=Image.new('RGBA',im.size,dark+(255,)); dd=ImageDraw.Draw(col)
            if tongue: dd.polygon(T([L(*q) for q in tongue]),fill=tong+(255,))
            if teeth: dd.polygon(T([tuple(q) for q in np.vstack([top,(np.array(top)+(np.array(L(0,teeth))-np.array(L(0,0))))[::-1]])]),fill=(255,253,250,255))
            im.paste(col,(0,0),M); stroke(d,T,top,w,ink,.12,.12); stroke(d,T,bot,w*.92,ink,.12,.12)
        el=lambda cx,cy,a,b:[(cx+a*np.cos(q),cy+b*np.sin(q)) for q in np.linspace(0,6.283,40)]
        if kind=='closed':
            stroke(d,T,bez([L(-17,-3),L(1,11),L(17,-5)]) if md>0 else bez([L(-13,3),L(0,-5),L(13,2)]),w,ink,.3,.3)
        if kind=='smirk':
            stroke(d,T,bez([L(-13,3),L(4,8),L(19,-8)]),w*1.05,ink,.45,.2); stroke(d,T,bez([L(17,-12),L(21,-9),L(21,-4)]),1.5,ink,.4,.4)
        if kind=='mid': cave(bez([L(-14,-4),L(0,1),L(14,-6)]),bez([L(-14,-4),L(-8,13),L(9,14),L(14,-6)]),3.6,el(1,12,9,6)) if md>0 else cave(bez([L(-11,2),L(0,-7),L(11,1)]),bez([L(-11,2),L(0,8),L(11,1)]),3,None)
        if kind=='open': cave(bez([L(-20,-9),L(0,-3),L(20,-12)]),bez([L(-20,-9),L(-13,24),L(14,25),L(20,-12)]),6,el(1,17,13,11)) if md>0 else cave(bez([L(-14,7),L(0,-19),L(14,5)]),bez([L(-14,7),L(0,13),L(14,5)]),5,el(1,11,8,4))
        if kind=='o': q=bez([L(-8,2),L(-8,-13),L(8,-13),L(8,1)]); cave(q,bez([L(-8,2),L(-7,14),L(8,14),L(8,1)]),0,el(0,11,7,6))
        if kind=='gasp': q=bez([L(-12,3),L(-11,-20),L(11,-21),L(12,2)]); cave(q,bez([L(-12,3),L(-13,25),L(13,25),L(12,2)]),0,el(0,18,10,9))
    p.draw(g)
def drop(p,c,s):
    @boxed((c[0]-16*s,c[1]-22*s,c[0]+16*s,c[1]+18*s))
    def g(d,T,im):
        q=np.vstack([bez([(c[0]+2*s,c[1]-17*s),(c[0]-3*s,c[1]-5*s),(c[0]-10*s,c[1]),(c[0]-9*s,c[1]+7*s)]),bez([(c[0]-9*s,c[1]+7*s),(c[0]-7*s,c[1]+17*s),(c[0]+8*s,c[1]+17*s),(c[0]+9*s,c[1]+6*s)]),bez([(c[0]+9*s,c[1]+6*s),(c[0]+9*s,c[1]-2*s),(c[0]+3*s,c[1]-8*s),(c[0]+2*s,c[1]-17*s)])])
        d.polygon(T([tuple(x) for x in q]),fill=(30,52,84,255)); m=np.array(c)+np.array([0,1.5*s]); d.polygon(T([tuple((x-m)*.76+m) for x in q]),fill=(150,216,250,255)); d.ellipse(T([(c[0]-5*s,c[1]+1*s),(c[0]-1*s,c[1]+8*s)]),fill=(240,252,255,255))
    p.draw(g)
def patch(k,name,ops):
    p=Pad(k); f=F[k]
    for o in ops: o(p,f)
    return p.save(name)
E_=lambda m:lambda p,f:eye(p,f,m); M_=lambda m:lambda p,f:mouth(p,f,m)
OUT={}
for k in F: OUT[k]={**{n:patch(k,n,[E_(n)]) for n in('blink','half')},**{n:patch(k,n,[M_(n)]) for n in('closed','mid','o','open')}}
OUT['cinder-happy']['smug']=patch('cinder-happy','smug',[lambda p,f:brow(p,f,[(222,157),(233,147),(251,154)]),E_('lid')]); OUT['cinder-happy']['smirk']=patch('cinder-happy','smirk',[M_('smirk')])
OUT['cinder-happy']['shock']=patch('cinder-happy','shock',[lambda p,f:brow(p,f,[(222,158),(232,145),(250,150)]),E_('small'),lambda p,f:drop(p,(352,150),1.0)]); OUT['cinder-happy']['gasp']=patch('cinder-happy','gasp',[M_('gasp')])
OUT['reef-hyped']['shock']=patch('reef-hyped','shock',[E_('small'),lambda p,f:drop(p,(300,150),.85)]); OUT['reef-hyped']['gasp']=patch('reef-hyped','gasp',[M_('gasp')])
for k in('cinder-happy','reef-hyped'): OUT[k]['joy']=patch(k,'joy',[E_('joy')])
json.dump(OUT,open(D+'face.json','w'))
