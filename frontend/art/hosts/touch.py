# hand finish on the cut layers: true outlines where hair passes behind, painted neck/zipper behind the front locks
import numpy as np, cv2, json, heapq
from PIL import Image, ImageDraw
from scipy import ndimage as N
from pathlib import Path
D=str(Path(__file__).parent/'work')+'/'
J=json.load(open(D+'layers.json')); INK=(58,20,26)
SRC={}
def src(k):
    if k not in SRC: SRC[k]=np.asarray(Image.open(D+k+'.png').convert('RGBA'))
    return SRC[k]
def full(k,n):
    l=next(l for l in J[k] if l['n']==n); a=np.zeros((*src(k).shape[:2],4),np.float32); a[l['y']:l['y']+l['h'],l['x']:l['x']+l['w']]=np.asarray(Image.open(D+f'lay/{k}-{n}.png')); return a
def wire(k,P):   # follow the darkest line through the points
    a=src(k); Y=a[...,:3].mean(-1).copy(); Y[a[...,3]<60]=235; C=(Y/255)**2*40+.35; out=[]
    for (x0,y0),(x1,y1) in zip(P,P[1:]):
        x0,y0,x1,y1=[int(round(v)) for v in(x0,y0,x1,y1)]; X0,X1,Y0,Y1=min(x0,x1)-7,max(x0,x1)+8,min(y0,y1)-7,max(y0,y1)+8; dist={(x0,y0):0}; prev={}; h=[(0,x0,y0)]
        while h:
            d,x,y=heapq.heappop(h)
            if (x,y)==(x1,y1): break
            if d>dist[x,y]: continue
            for dx in(-1,0,1):
                for dy in(-1,0,1):
                    q=(x+dx,y+dy)
                    if (dx or dy) and X0<=q[0]<X1 and Y0<=q[1]<Y1 and 0<=q[1]<C.shape[0] and 0<=q[0]<C.shape[1]:
                        e=d+C[q[1],q[0]]*(1.41 if dx and dy else 1)
                        if e<dist.get(q,1e9): dist[q]=e; prev[q]=(x,y); heapq.heappush(h,(e,*q))
        p=(x1,y1); seg=[p]
        while p!=(x0,y0): p=prev[p]; seg.append(p)
        out+=seg[::-1][:-1]
    out=np.array(out+[(x1,y1)],float); pad=np.pad(out,((3,3),(0,0)),'edge'); return N.uniform_filter1d(pad,5,axis=0)[3:-3]
def snap(k,P,R=4):   # points onto the nearest ink
    a=src(k); Y=a[...,:3].mean(-1).copy(); Y[a[...,3]<60]=235; o=[]
    for x,y in P:
        x,y=int(round(x)),int(round(y)); b=min((Y[j,i]+3*np.hypot(i-x,j-y),i,j) for i in range(x-R,x+R+1) for j in range(y-R,y+R+1) if 0<=j<Y.shape[0] and 0<=i<Y.shape[1]); o.append(b[1:])
    return o
def mask(shape,P,S=4):
    m=Image.new('L',(shape[1]*S,shape[0]*S),0); ImageDraw.Draw(m).polygon([((x+.5)*S,(y+.5)*S) for x,y in P],fill=255); return np.asarray(m.resize((shape[1],shape[0]),Image.BOX))/255.
def erase(a,m): a[...,3]*=1-m
def line(P,n=24):   # smooth curve through points
    from scipy.interpolate import make_interp_spline as sp
    P=np.array(P,float); t=np.r_[0,np.cumsum(np.hypot(*np.diff(P,axis=0).T))]; return sp(t,P,k=min(3,len(P)-1))(np.linspace(0,t[-1],max(n,int(t[-1]))))
def over(a,col,m):
    m=np.clip(m,0,1)[...,None]; ao=a[...,3:]/255; o=m+ao*(1-m); a[...,:3]=np.where(o>0,(np.array(col,float)*m+a[...,:3]*ao*(1-m))/np.maximum(o,1e-6),a[...,:3]); a[...,3:]=o*255
def fill(a,col,P): over(a,col,mask(a.shape,P))
def ink(a,P,w=2.6,col=INK,ta=.0,tb=.0):
    C=line(P); g=np.gradient(C,axis=0); n=np.stack([-g[:,1],g[:,0]],-1); n/=np.linalg.norm(n,axis=1)[:,None]+1e-9; t=np.linspace(0,1,len(C)); u=np.ones(len(C))
    if ta: u=np.minimum(u,(t+.05)/ta)
    if tb: u=np.minimum(u,(1.05-t)/tb)
    n=n*(np.minimum(u,1)*w/2)[:,None]; fill(a,col,np.vstack([C+n,(C-n)[::-1]]))
def zipper(a,P): ink(a,P,8.2); ink(a,P,4.6,(226,222,224)); 
def string(a,P): ink(a,P,7.2); ink(a,P,4.2,(250,246,245))
def gold(b): return N.binary_dilation((b[...,0]>150)&(b[...,0]-b[...,2]>70)&(b[...,1]-b[...,2]>45),iterations=2)
def under(body,ov,paint,grow=4):   # paint only where a front part hides the body
    t=body.copy(); paint(t); m=np.clip(N.gaussian_filter((N.binary_dilation(ov>25,iterations=int(grow+1))&~gold(body)).astype(float),.8),0,1)[...,None]; p=t[...,3:]/255*m+body[...,3:]/255*(1-m)
    body[...,:3]=np.where(p>0,(t[...,:3]*t[...,3:]/255*m+body[...,:3]*body[...,3:]/255*(1-m))/np.maximum(p,1e-6),body[...,:3]); body[...,3:]=p*255
OUT={k:{l['n']:full(k,l['n']) for l in J[k]} for k in J}
def comp_(*L):
    o=np.zeros_like(L[0])
    for a in L:
        A=a[...,3:]/255; B=o[...,3:]/255; q=A+B*(1-A); o[...,:3]=np.where(q>0,(a[...,:3]*A+o[...,:3]*B*(1-A))/np.maximum(q,1e-6),0); o[...,3:]=q*255
    return o
SK=(217,152,136); WH=(247,244,243); RD=(204,68,63); LIN=(118,66,82)
def cinder(k,skin,collar,faint,zipc,red,extra=None,lock='lock'):
    b=OUT[k]['body']; ov=OUT[k][lock][...,3].copy()
    def paint(t):
        z=line(zipc); xR=red
        fill(t,WH,[*collar,*z[::-1][:0],*[tuple(p) for p in z[::1]],(collar[0][0],z[-1][1])] if False else [collar[0],*[tuple(p) for p in line(collar)],*[tuple(p) for p in z],(collar[0][0],z[-1][1])])
        fill(t,SK,[*[tuple(p) for p in line(collar)],(z[0][0],z[0][1]-30),(collar[0][0],z[0][1]-30)])
        ink(t,faint,1.5,(170,160,170)); ink(t,collar,2.6)
        fill(t,RD,[*[tuple(p) for p in z],*red]); zipper(t,zipc)
        if extra: extra(t)
    under(b,ov,paint)
cinder('cinder-happy',0,[(280,311),(290,310),(300,305.5),(306,299),(311,289)],[(280,319),(295,316.5),(307,310),(314,301)],[(326,282),(319,302),(313.5,320),(311.5,336),(312.5,352),(315,368)],[(345,368),(338,330),(334,296),(345,270)],lambda t:string(t,[(334.5,298),(335.5,315),(339,335)]))
cinder('cinder-hyped',0,[(385,344.5),(397,344),(409,338),(418,327),(424,310)],[(387,357),(399,355),(413,349),(424,337)],[(441,280),(434,300),(431,318),(432.5,336),(438,356),(446,376),(455,392)],[(480,392),(455,350),(442,315),(450,285)],lambda t:string(t,[(441,316),(444,330),(451,343)]))
cinder('cinder-salty',0,[(292,331),(304,329),(314,323),(321,313),(326,298)],[(294,340),(307,337),(318,331),(325,321)],[(337,290),(331,306),(328,324),(326.5,342),(326.8,360),(329,378),(331,392)],[(352,392),(352,340),(350,300),(352,280)],lambda t:string(t,[(346,316),(347.5,340),(348,372)]))
b=OUT['cinder-salty']['body']; under(b,OUT['cinder-salty']['lockL'][...,3],lambda t:(fill(t,(196,62,60),[(190,300),(240,300),(250,330),(246,380),(200,372),(186,355),(196,325)]),string(t,[(245,327),(243.5,340),(240.5,355),(237,372)])))
def edge(k,n,P,outer):   # everything beyond the ink line goes
    w=wire(k,snap(k,P)); m=mask(src(k).shape,[*map(tuple,w),*outer]); band=N.gaussian_filter(m,.6); d=N.distance_transform_edt(m>.5); e=np.clip((d-1.6)/1.2,0,1); e[(m>.4)&(OUT[k][n][...,:3].min(-1)>120)]=1
    for q in(n,'hemL','hemR') if n=='body' else(n,): erase(OUT[k][q],e)
    return w
for x,y in((348,376),(236.5,377)):
    ink(b,[(x,y+3),(x+.7,y+12)],7); ink(b,[(x,y+3),(x+.7,y+11)],4,(250,246,245)); q=np.linspace(0,6.28,24); fill(b,INK,[(x+5.6*np.cos(t),y+5.2*np.sin(t)) for t in q]); fill(b,(236,230,234),[(x+4.1*np.cos(t),y+3.8*np.sin(t)) for t in q])
H='cinder-happy'
edge(H,'body',[(390,273),(400,281),(415,297),(430,313),(450,334),(470,355),(487,373),(502,397)],[(530,397),(530,240),(390,240)])
edge(H,'body',[(135,322),(114,334),(106,350),(92,372),(92,395),(97,415),(110,429),(125,433),(142,429),(157,422),(167,417),(177,409),(188,401)],[(187,402),(187,412),(150,470),(60,470),(60,300)])
edge(H,'body',[(189,402),(185,422),(170,437),(160,450),(150,461),(135,478)],[(110,478),(110,436),(142,431),(167,419)])
edge(H,'body',[(389,384),(411,399),(417,412),(414,426),(401,435),(386,413),(389,384)],[])
b=OUT[H]['body']; fill(b,(214,76,70),[(320,337),(332,337),(332,351),(320,351)]); zipper(b,[(312,338),(312.5,352),(314.5,364),(317,376)])
edge('cinder-salty','lockL',[(238,262),(238,285),(235,308),(233,325),(234,340),(240,355)],[(275,355),(275,262)])

h=OUT[H]['hairL']; h[412:470,122:210,3]=0
Y='cinder-hyped'
edge(Y,'body',[(236,354),(216,358),(202,372),(181,392),(179,410),(181,430),(190,448),(203,460),(230,461),(250,455),(262,448),(277,437),(296,424),(309,418)],[(309,430),(280,470),(150,480),(150,340),(236,340)])
edge(Y,'body',[(309,419),(308,432),(296,449),(282,462),(262,474),(246,486)],[(225,486),(225,464),(250,457),(279,439)])
erase(OUT[Y]['body'],mask(src(Y).shape,[(262,451),(278,440),(296,428),(306,423),(305,432),(294,447),(281,459),(262,470),(246,482),(238,478)]))
erase(OUT[Y]['hairL'],mask(src(Y).shape,[(256,452),(278,438),(297,425),(312,414),(314,440),(288,472),(240,492),(238,464)]))
smugHair=OUT[H]['hairL'].copy(); q=smugHair; z=np.zeros(q.shape[:2],bool); z[234:278,170:212]=True; q[z&(q[...,0]>135),:3]=(118,47,56)
ink(OUT[Y]['hemL'],[(311,426),(303,439),(294,452),(286,462),(279,469),(262,471)],2.8)
z=OUT['cinder-salty']; q=z['lockL']; erase(q,mask(q.shape,[(230,349),(235,353.5),(242,349),(246,382),(228,382),(231.5,374),(234.5,373.5),(232,362)]))
OUT[Y]['hairL'][425:,211:,3]=0
smugH=OUT[H]['head'].copy(); q=smugH; m=np.zeros(q.shape[:2],bool); m[246:277,170:207]=True; q[m&(q[...,1]>84),:3]=(118,47,56)
fill(z['body'],(112,56,72),[(232,266),(252,274),(254,300),(234,302)]); erase(z['head'],mask(z['head'].shape,[(230,265),(234,267),(253,276.5),(253,296),(230,296)])); fill(z['head'],(251,224,204),[(226,250),(234,266),(253,275),(254,266),(240,252)]); ink(z['head'],[(227,254),(234,266.5),(243,272),(254,277)],2.6)
ink(smugH,[(243,264),(252,259),(262,255)],1.8)
q=OUT[Y]['head']; m=OUT[Y]['mic'][...,3]>=128; m[:269]=False; m[:,:300]=False; q[m&(q[...,3]>0),:3]=(100,46,56)
# bangs: every strand traced along its own ink, nothing else comes along
STR={('cinder-happy','lock'):[(337,216),(335,219),(331,232),(327,245),(320,258),(310,272),(300,288),(293,303),(289,318),(290,330),(295,337),(294,328),(295,320),(299,308),(303,300),(302,312),(301,322),(302.5,335),(308,347),(316,355),(327,361),(321,350),(318,338),(317.5,328),(321,335),(325,338),(323,328),(322,315),(325,300),(329,291),(338,276),(346,264),(352,256),(366,237),(367,234),(355,222),(347,217)],
('cinder-hyped','lock'):[(440,222),(433,230),(429.5,252),(420,280),(412,293),(402,313),(395,330),(394,343),(396,357),(400,364),(398,357),(398.7,343),(402,332),(406,323),(405,337),(406,352),(410,367),(419,378),(429,387),(439,389),(432,382),(427,370),(424.5,358),(430,365),(436,371),(444.5,372),(436,360),(430,347),(428.7,333),(429.5,318),(433,303),(439,288),(445,272),(453,257),(454.5,233),(446,228)],
('cinder-salty','lock'):[(347,242),(337.5,242),(335,262),(330,275),(320,292),(313,305),(309,320),(308,337),(311,348),(313.7,354),(312.5,345),(313,333),(317.5,321),(316.7,330),(318,345),(323,358),(332,369),(343,375),(338,368),(336,358),(335.5,343),(338,345),(343,351),(349,353.7),(345,345),(342.5,333),(343,320),(346,308),(348,300),(352,285),(356,263),(358,245),(353,241)],
('cinder-salty','lockL'):[(218,239),(222,240),(225.5,250),(231,261),(238,267),(238.5,275),(238,285),(235.5,298),(231,313),(229,327),(231,340),(234.7,348),(237.7,352.5),(232,349),(226,342),(223,332),(224,342),(225.5,353),(229,363),(234.7,373),(223,368),(214.7,360),(209,350),(205.5,335),(204.5,326),(204,333),(203.5,345),(205.5,357),(209,363),(203,357),(199,347),(197,335),(197.5,323),(199.7,312),(202,303),(205.5,292),(201,300),(193,309),(181,316),(169.7,318),(159,317),(171,316),(183,307),(193,295),(199.7,282),(204,267),(206,248)]}
for (k,n),P in STR.items():
    o=src(k).astype(np.float32); w=wire(k,snap(k,P,2)); m=mask(o.shape,[tuple(p) for p in w]); d=N.distance_transform_edt(m<.5); lu=o[...,:3].mean(-1)
    ring=np.clip((2.3-d)/1.,0,1)*np.clip((150-lu)/70,0,1); a=np.where(m>=.5,1,np.maximum(m*(lu<150),ring)); q=OUT[k][n]; q[...,:3]=np.where((d>0)[...,None],np.array(INK),o[...,:3]); q[...,3]=a*o[...,3]
q=OUT[Y]['lock']
for y_ in range(312,373):
    x_=[x for x in range(425,446) if q[y_,x,3]>60 and q[y_,x,:3].min()>125 and q[y_,x,0]-q[y_,x,2]<45]
    if x_: q[y_,x_[0]-1 if y_<320 else x_[0]:,3]=0
q=OUT[H]['head']; q[(np.mgrid[0:q.shape[0],0:q.shape[1]][0]>284)&N.binary_dilation(OUT[H]['lock'][...,3]>60,iterations=5),3]=0
# the tapping foot: only the shoe turns, at the ankle; the leg stays solid
k='cinder-salty'; o=src(k).astype(np.float32); w=wire(k,snap(k,[(119,911),(121,895),(129,890),(135,886),(155,887),(169,900),(180,905),(199,925)],3)); m=mask(o.shape,[*map(tuple,w),(215,930),(215,1060),(0,1060),(0,911)]); d=N.distance_transform_edt(m<.5)
b=OUT[k]['body']; yy,xx=np.mgrid[0:b.shape[0],0:b.shape[1]]; leg=(yy>755)&(yy<940)&(xx>120)&(xx<262)&(d>1.5); b[(yy>755)&(xx<262)&(d<=1.5),3]=0; b[leg]=o[leg]; u=np.zeros_like(b); fill(u,(72,64,68),[(144,880),(192,896),(184,925),(176,945),(140,940),(136,912)]); ink(u,[(191,898),(184,918),(176,942)],2.6); ink(u,[(144,882),(138,910),(137,938)],2.6); t=comp_(u,b); b[:]=t
q=OUT[k]['foot']; q[...,:3]=o[...,:3]; q[...,3]=np.clip(np.where(m>=.5,1,(1.9-d)*(o[...,:3].mean(-1)<120)),0,1)*o[...,3]; q[:,215:,3]=0
for k in OUT:   # whatever nothing covers shows the drawing itself
    o=src(k); z_={l['n']:l['z'] for l in J[k]}; kd={l['n']:l['kind'] for l in J[k]}
    for n,q in OUT[k].items():
        cov=np.zeros(q.shape[:2],bool)
        for t in OUT[k]:
            if z_[t]>z_[n]: c=OUT[k][t][...,3]>=100; cov|=N.binary_dilation(c,iterations=1) if kd[t] in('hair','lock','tail') else c
        paper=(o[...,:3].min(-1)>200)&(q[...,:3].min(-1)<150); m=(q[...,3]>128)&~cov&(o[...,3]>200)&~paper; q[m,:3]=o[m][:,:3]
q=OUT[Y]['body']; m=N.binary_dilation(OUT[Y]['lock'][...,3]>60,iterations=2)&(q[...,:3].max(-1)<215); m[:352]=False; m[384:]=False; m[:,:392]=False; m[:,428:]=False; q[N.binary_dilation(m,iterations=1),:3]=WH
for k,(x0,x1,y0,y1),c in((H,(289,303,326,343),WH),(H,(318,333,328,352),(206,70,66)),(Y,(394,413,338,377),WH),(Y,(434,444,378,393),WH),('cinder-salty',(305,321,341,363),WH)):
    q=OUT[k]['body'][y0:y1,x0:x1]; m=N.binary_dilation(q[...,:3].mean(-1)<(150 if c is WH else 100),iterations=1); q[m,:3]=c
OUT['cinder-salty']['lockL'][:,:170,3]=0; OUT['cinder-salty']['body'][296:322,150:186,3]=0
smugH[:,262:]=OUT[H]['head'][:,262:]
q=OUT['cinder-salty']['body']; string(q,[(244.5,326),(243,340),(240.3,355),(237.5,370)]); string(q,[(346,315),(347.3,340),(348,370)])
for x,y in((348,376),(236.5,377)):
    t=np.linspace(0,6.28,24); fill(q,INK,[(x+5.6*np.cos(v),y+5.2*np.sin(v)) for v in t]); fill(q,(236,230,234),[(x+4.1*np.cos(v),y+3.8*np.sin(v)) for v in t])
# --- new bodies, made from the drawn arms ---
def flip(a,sm,dy=0,sx=1,cx=0):   # mirror around sm/2, optionally narrower about cx
    M=np.float32([[-sx,0,cx+sx*(sm-cx)],[0,1,dy]]); p=a.copy(); p[...,:3]*=p[...,3:]/255; p=cv2.warpAffine(p,M,(a.shape[1],a.shape[0]),flags=cv2.INTER_CUBIC); p=np.clip(p,0,255); p[...,:3]=np.where(p[...,3:]>1,p[...,:3]*255/np.maximum(p[...,3:],1),0); return np.clip(p,0,255)
def take(a,P):
    o=a.copy(); o[...,3]*=N.gaussian_filter(mask(a.shape,P),.5); return o
def legs(a,y0,y1,cx,amt):   # bend the knees in (+) or out (-)
    h,w=a.shape[:2]; y,x=np.mgrid[0:h,0:w].astype(np.float32); t=np.clip((y-y0)/(y1-y0),0,1); d=amt*np.clip(np.sin(np.pi*t),0,1)**1.3*np.tanh((cx-x)/45); p=a.copy(); p[...,:3]*=p[...,3:]/255; p=cv2.remap(p.astype(np.float32),(x-d).astype(np.float32),y,cv2.INTER_CUBIC); p=np.clip(p,0,255); p[...,:3]=np.where(p[...,3:]>1,p[...,:3]*255/np.maximum(p[...,3:],1),0); return np.clip(p,0,255)
def comp(*L):
    o=np.zeros_like(L[0])
    for a in L:
        A=a[...,3:]/255; B=o[...,3:]/255; q=A+B*(1-A); o[...,:3]=np.where(q>0,(a[...,:3]*A+o[...,:3]*B*(1-A))/np.maximum(q,1e-6),0); o[...,3:]=q*255
    return o
hp=OUT[H]; W0=lambda P:[tuple(p) for p in wire(H,snap(H,P))]
handP=W0([(366,481),(346,476),(330,471),(318,474),(301,485),(303,489),(316,489),(335,485),(320,497),(306,515),(312,522),(325,517),(337,509),(349,509),(337,520),(330,534),(337,532),(350,520),(360,515),(385,519),(393,513),(397,521),(420,507),(450,502),(461,482)])
seam=W0([(402,285),(382,300),(374,322),(374,345),(377,372),(389,384)])
gapR=W0([(411,399),(417,412),(414,426),(401,435),(386,446),(383,464),(368,480)])
hipP=[*seam,(411,399),*gapR,*handP,(520,470),(530,390),(470,320),(420,268),(402,276)]
hip=take(hp['body'],hipP); ink(hip,[(400,519),(420,506),(438,501),(449,496),(457,484)],3)
slP=[(182,402),(181,345),(181,312),(200,285),(150,250),(60,300),(60,450),(150,450),(178,411)]
def panelL(t):   # jacket front once the sleeve is gone
    P=[(236,284),(204,266),(172,271),(146,284),(152,340),(156,384),(161,410),(158,436),(149,464),(172,452),(192,430),(205,385),(215,345)]; fill(t,(178,58,58),P); fill(t,(150,48,54),[(152,330),(156,384),(161,410),(158,436),(149,464),(172,440),(182,400),(180,340)]); ink(t,[(156,384),(161,410),(158,436),(149,464)],3); ink(t,[(206,264),(172,271),(143,284)],3)
b=hp['body'].copy(); erase(b,mask(b.shape,slP)); erase(b,mask(b.shape,[(160,222),(208,222),(208,267),(160,267)])); fill(b,(150,48,54),[(179,333),(187,333),(186,351),(179,351)]); fill(b,(150,48,54),[(178,396),(186,396),(186,410),(178,412)]); ink(b,[(185,410),(176,430),(164,447)],4,(158,50,55),.3,.3); u=np.zeros_like(b); panelL(u); b=comp(u,b)
K=OUT['cinder-salty']['lockL']; lk=np.zeros_like(b); ys,xs=min(K.shape[0]-23,b.shape[0]),min(K.shape[1],b.shape[1]-6); lk[:ys,6:6+xs]=K[23:23+ys,:xs]
OUT['cinder-smug']={**{n:hp[n] for n in('hairL','hairR','hemL','hemR')},'body':legs(b,610,1000,280,-9),'armL':flip(hip,543,0,.95,167),'lockL':lk,'head':smugH}
SRC['cinder-smug']=SRC['cinder-shocked']=src(H); SRC['reef-shocked']=src('reef-happy')
# shocked: the other fist comes up too, empty
sl=take(hp['body'],slP); fist=hp['mic'].copy(); g=(fist[...,0]>95)&(fist[...,2]<fist[...,1]-28)&(fist[...,1]>fist[...,0]*.66); yy,xx=np.mgrid[0:g.shape[0],0:g.shape[1]]
erase(fist,mask(fist.shape,[(100,380),(120,345),(142,322),(147,309),(158,312),(170,316),(177,326),(172,333),(165,345),(150,356)])); erase(fist,mask(fist.shape,[(195,262),(196,269),(204,284),(207,297),(221,292),(262,290),(262,225),(184,225)]))
fist[g&(xx>190)&(yy<300),3]=0
palm=np.zeros_like(fist); fill(palm,(190,62,60),[(136,328),(146,312),(160,332),(140,346)]); fill(palm,(224,164,144),[(144,313),(150,304),(166,305),(182,318),(204,290),(208,296),(200,316),(186,328),(172,338),(158,337),(148,330)]); ink(palm,[(143,313),(147,329),(158,337),(172,338),(187,328)],2.6)
fist=comp(palm,fist)
b=hp['body'].copy(); u=np.zeros_like(b); erase(b,np.clip(mask(b.shape,hipP)*1.0,0,1)); b[N.binary_dilation(mask(b.shape,hipP)>.5,iterations=1)&(yy>462)&(xx<402),3]=0
fill(u,RD,[(362,270),(402,280),(402,320),(370,330)]); fill(u,(214,76,70),[(381,384),(390,384),(390,412),(398,440),(428,466),(462,486),(460,505),(410,528),(394,524),(377,496),(361,475),(377,466),(379,440)]); fill(u,(163,53,56),[(382,384),(390,384),(390,412),(398,440),(428,466),(462,486),(458,504),(436,506),(404,472),(383,440)]); ink(u,[(372,440),(388,470),(412,494)],1.6,(120,34,42),.5,.5)
fill(u,(72,64,68),[(307,498),(343,485),(352,500),(350,532),(325,526),(307,522)]); fill(u,LIN,[(341,440),(366,474),(396,523),(380,521),(360,524),(351,502),(346,480)]); fill(u,(222,104,66),[(331,529),(349,533),(349,540),(331,537)])
fill(u,(212,206,218),[(298,482),(316,467),(340,464),(346,474),(342,486),(328,494),(305,498)]); ink(u,[(300,500),(316,497),(334,490),(345,473),(343,462)],2.8); ink(u,[(308,523),(325,527),(349,533)],2.2); fill(u,(196,96,62),[(348,532),(360,525),(380,522),(394,526),(394,530),(378,527),(360,530)]); ink(u,[(346,534),(360,524),(380,521),(395,526)],2.6)
zipper(u,[(357,470),(377,496),(394,526)]); ink(u,[(390,384),(389,412),(398,440),(428,466),(463,487)],3)
b[300:478,403:,3]=0; b[384:478,392:,3]=0; u0=np.zeros_like(b); fill(u0,(66,58,64),[(296,498),(345,478),(396,522),(352,542),(318,545),(300,525)]); b=comp(u0,b)
hr=hp['hemR'].copy(); ink(hr,[(398,518),(410,513),(422,506),(447,502),(457,488)],10,(172,56,57)); fill(hr,(163,53,56),[(411,507),(425,506),(425,519),(411,519)]); fill(hr,(163,53,56),[(451,486),(457,480),(460,485),(457,492)]); erase(hr,mask(hr.shape,[(452,470),(470,474),(464,484),(457,481)])); zipper(hr,[(386,512),(394,526),(401,540)])
arm=flip(comp(sl,fist),558)
OUT['cinder-shocked']={**{n:hp[n] for n in('hairL','hairR','hemL','mic')},'hemR':hr,'body':legs(comp(b,u),610,1000,280,17),'armR':arm}
rh=OUT['reef-happy']; w=wire('reef-happy',snap('reef-happy',[(398,249),(408,285),(414,305),(420,330),(425,343)]))
ra=take(rh['body'],[*map(tuple,w),(440,365),(560,365),(560,120),(385,120),(385,230)]); ra[(xx[:ra.shape[0],:ra.shape[1]] if 0 else np.mgrid[0:ra.shape[0],0:ra.shape[1]][1])<390,3]=0
ink(ra,[(398,249),(408,285),(414,305),(420,330),(425,343)],2.2,(22,34,56)); ra=flip(ra,662,-6); ink(ra,[(262,176),(256,195),(252,210),(238,216)],2.4,(52,30,32),.4,.1)
rb=rh['body'].copy(); erase(rb,mask(rb.shape,[(200,200),(262,200),(262,227),(252,233),(247,246),(200,246)])); ink(rb,[(270,228),(258,230),(251,236),(247,246)],2.8,(22,34,56)); u=np.zeros_like(rb); fill(u,(52,92,142),[(258,236),(244,300),(234,335),(230,352),(240,380),(275,350),(275,240)]); rb=comp(u,rb); ink(rb,[(262,246),(268,262),(272,278),(273,300)],6,(72,122,172),.3,.3); ink(rb,[(238,342),(231,354)],2.6,(22,34,56))
OUT['reef-shocked']={**{n:rh[n] for n in('hemL','hemR','pend','tails')},'body':legs(rb,640,1000,310,13),'armL':ra}
OUT['reef-smug']={n:a for n,a in OUT['reef-salty'].items()}; SRC['reef-smug']=src('reef-salty'); OUT['reef-smug']['body']=legs(OUT['reef-salty']['body'],640,1000,240,-13)
ha=OUT['reef-happy']['head']; hb=np.roll(OUT['reef-hyped']['head'],1,1); n=min(ha.shape[0],hb.shape[0]); m=np.zeros(ha.shape[:2],bool); m[125:235,383:]=True; hc=np.zeros(ha.shape[:2]); q=min(ha.shape[1],hb.shape[1]); hc[:n,:q]=hb[:n,:q,3]; ha[...,3]=np.where(m,np.minimum(ha[...,3],hc),ha[...,3])
OUT['reef-smug'].pop('head',None)
g_=smugHair.copy(); g_[385:,88:,3]=0; OUT['cinder-smug']['hairL']=g_
META={k:{l['n']:{a:v for a,v in l.items() if a not in('n','x','y','w','h')} for l in J[k]} for k in J}
META['cinder-salty']['foot']=dict(z=1,head=0,kind='tap',p=[165,930],r0=-2,r1=-1)
fx=dict(z=2,head=0,kind='fix'); lm=dict(META['cinder-salty']['lockL']); lm['p']=[lm['p'][0]+6,lm['p'][1]-23]
META['cinder-smug']={**META[H],'armL':fx,'lockL':lm}; META['cinder-shocked']={**META[H],'armR':dict(fx,z=5)}
META['reef-shocked']={**META['reef-happy'],'armL':dict(fx,z=2.5)}; META['reef-smug']=META['reef-salty']
res={}
def save(k,layers,meta):
    res[k]=[]
    for n,a in layers.items():
        a=np.clip(a,0,255); ys,xs=np.where(a[...,3]>1); H_,W_=a.shape[:2]; x0,y0,x1,y1=max(0,xs.min()-3),max(0,ys.min()-3),min(W_,xs.max()+4),min(H_,ys.max()+4); c=Image.fromarray(a[y0:y1,x0:x1].round().astype(np.uint8)); f=D+f'fin/{k}-{n}'; c.save(f+'.png'); c.save(f+'.webp',quality=90,method=4,exact=True); res[k].append(dict(meta[n],n=n,x=int(x0),y=int(y0),w=int(x1-x0),h=int(y1-y0)))
if __name__=='__main__':
    for k in OUT: save(k,OUT[k],META[k])
    json.dump(res,open(D+'layers2.json','w'))
