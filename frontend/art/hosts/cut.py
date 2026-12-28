# cuts each drawing into layers along its ink lines and paints in what sits behind them
import numpy as np, cv2, json, sys
from scipy import ndimage as N
from PIL import Image
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
D=str(Path(__file__).parent/'work')+'/'
RT=[(455,165),(455,225),(440,250),(360,300),(180,310),(140,150),(160,110),(300,110),(370,165)]
RHD=[(430,0),(830,0),(850,225),(808,245),(800,310),(785,370),(760,402),(700,412),(690,385),(655,412),(625,405),(560,365),(545,330),(540,350),(520,378),(465,340),(440,240),(450,190),(435,110)]
RA=[(640,535),(655,518),(675,535),(672,550),(700,560),(705,580),(675,612),(632,585),(632,562),(650,555)]
RS=[(0,330),(200,310),(250,430),(250,480),(330,480),(400,440),(450,432),(480,470),(492,560),(470,640),(440,660),(370,665),(320,620),(0,630)]
sh=lambda P,d,e=0:[(x+d,y+e) for x,y in P]
# name:(polygon in zoom pixels, pivot, reach start, reach end, z, on-head, kind)
L={
'cinder-hyped':((50,20),dict(
 hairL=([(380,456),(424,496),(472,552),(424,580),(392,620),(376,664),(324,676),(284,716),(260,756),(256,820),(280,872),(330,886),(400,876),(480,824),(500,840),(424,920),(350,970),(0,970),(0,360),(240,360),(250,440)],(430,540),20,330,-1,1,'hair'),
 hemR=([(980,650),(1060,704),(1180,710),(1300,800),(1330,960),(1300,1140),(1240,1130),(1196,1050),(1160,1004),(1090,940),(1000,900),(908,856),(940,760)],(960,740),20,460,1,0,'cloth'),
 hemL=([(500,840),(540,830),(530,890),(480,940),(410,1000),(364,1080),(328,1170),(290,1160),(292,1060),(330,970),(400,900)],(530,830),10,340,1,0,'cloth'),
 arm=([(924,392),(1020,290),(1100,280),(1180,220),(1300,80),(1350,40),(1460,40),(1460,540),(1300,510),(1220,550),(1140,596),(1020,596),(960,650),(920,620),(884,540),(894,460)],(915,510),40,220,2,0,'arm'),
 head=([(360,0),(940,0),(932,350),(916,404),(888,428),(852,460),(820,504),(796,556),(780,584),(760,596),(720,540),(690,542),(668,550),(640,542),(604,528),(586,552),(536,620),(480,560),(424,500),(376,450)],0,0,0,3,1,'head'),
 lock=([(774,424),(750,484),(716,544),(694,610),(696,664),(728,712),(780,742),(790,704),(768,650),(768,596),(794,550),(820,490),(824,430)],(796,440),40,310,4,1,'lock'),
 mic=([(466,544),(490,516),(536,508),(576,524),(588,560),(576,596),(544,616),(552,640),(524,660),(496,684),(470,708),(440,696),(424,730),(390,770),(364,784),(332,824),(320,816),(344,766),(352,746),(380,704),(376,664),(396,616),(424,584),(460,568)],0,0,0,5,0,'fix'))),
'cinder-happy':((0,20),dict(
 hairL=([(345,420),(390,470),(320,510),(295,560),(285,600),(240,612),(210,660),(185,710),(185,770),(210,820),(250,830),(320,800),(345,790),(335,850),(300,890),(200,900),(60,860),(20,600),(40,500),(140,360),(230,360),(250,440)],(370,470),20,330,-1,1,'hair'),
 hairR=([(805,440),(790,480),(800,505),(850,540),(885,590),(930,640),(945,690),(1000,710),(1010,560),(990,450),(930,450),(870,480)],(795,465),15,220,-1,1,'hair'),
 hemL=([(330,850),(395,830),(375,880),(330,940),(290,1010),(262,1080),(250,1140),(225,1130),(208,1060),(228,970),(270,900)],(370,840),10,300,1,0,'cloth'),
 hemR=([(800,1000),(910,975),(925,930),(950,960),(972,1050),(940,1110),(875,1160),(875,1210),(850,1205),(830,1140),(800,1060),(775,1010)],(860,985),10,220,1,0,'cloth'),
 head=([(320,0),(850,0),(850,380),(835,415),(805,450),(782,488),(740,505),(690,535),(650,565),(625,590),(600,540),(630,480),(600,478),(570,484),(530,470),(495,452),(470,520),(400,520),(385,465),(340,420),(322,370)],0,0,0,3,1,'head'),
 lock=([(660,400),(640,470),(605,530),(578,600),(590,635),(655,688),(640,640),(628,600),(650,565),(690,510),(722,450),(730,400)],(695,410),40,280,4,1,'lock'),
 mic=([(395,470),(420,445),(455,445),(482,475),(475,515),(440,545),(442,562),(410,575),(385,610),(350,640),(330,660),(295,672),(265,680),(240,705),(232,695),(255,665),(262,640),(285,610),(290,570),(310,520),(350,500),(385,500)],0,0,0,5,0,'fix'))),
'cinder-salty':((140,20),dict(
 hemL=([(140,930),(210,915),(180,990),(140,1060),(120,1100),(108,1190),(55,1140),(62,1040),(85,960)],(185,905),10,270,1,0,'cloth'),
 hemR=([(430,945),(520,930),(570,880),(600,870),(690,1000),(690,1080),(620,1165),(530,1200),(530,1240),(505,1240),(490,1170),(455,1060)],(500,915),20,310,1,0,'cloth'),
 foot=([(10,1540),(210,1540),(150,1720),(130,1880),(100,2080),(-260,2000),(-260,1810),(-20,1700)],(80,2020),'y',(1560,1740),1,0,'tap'),
 head=([(-20,0),(530,0),(575,380),(560,420),(530,460),(520,490),(450,540),(415,570),(400,600),(345,590),(375,500),(330,522),(290,532),(240,518),(215,505),(215,560),(125,560),(110,530),(50,480),(40,300),(-20,220)],0,0,0,3,1,'head'),
 lockL=([(140,440),(125,520),(110,535),(35,585),(45,606),(112,590),(112,600),(120,660),(185,712),(182,655),(205,662),(187,600),(212,545),(206,505),(180,450)],(175,450),40,280,4,1,'lock'),
 lock=([(375,460),(345,560),(335,620),(350,665),(410,712),(405,640),(420,560),(440,500),(445,440)],(410,450),40,280,4,1,'lock'))),
'reef-hyped':((20,20),dict(
 leg=([(840,1410),(960,1360),(1080,1290),(1110,1360),(1040,1520),(990,1620),(1090,1910),(760,1910),(760,1620),(840,1560)],(1010,1330),0,150,-1,0,'tap'),
 tails=(RT,(455,205),15,310,2,1,'tail'),
 hemL=([(425,660),(620,660),(612,720),(585,800),(545,890),(502,980),(455,965),(380,920),(332,880),(355,800),(405,740)],(520,640),30,340,1,0,'cloth'),
 hemR=([(760,650),(820,660),(850,740),(910,820),(932,890),(905,940),(885,880),(850,800),(800,720)],(770,640),20,310,1,0,'cloth'),
 pend=(RA,(660,512),0,20,1,0,'pend'),
 arm=(RS,(480,550),30,170,2,0,'arm'),
 arm2=([(780,480),(830,490),(915,515),(930,510),(830,300),(850,200),(960,200),(1050,350),(1050,650),(900,640),(875,662),(815,640),(790,600)],(800,560),30,150,2,0,'arm2'),
 head=(RHD,0,0,0,3,1,'head'))),
'reef-happy':((20,20),dict(
 tails=(RT,(455,205),15,310,2,1,'tail'),
 hemL=([(420,660),(625,660),(625,740),(610,860),(585,970),(560,970),(460,955),(395,920),(400,850),(430,740)],(530,640),30,340,1,0,'cloth'),
 hemR=([(755,660),(815,680),(830,760),(875,850),(885,920),(850,955),(835,880),(800,790)],(760,650),20,310,1,0,'cloth'),
 pend=(sh(RA,4),(664,512),0,20,1,0,'pend'),
 arm=(RS,(480,550),30,170,2,0,'arm'),
 head=(RHD,0,0,0,3,1,'head'))),
'reef-salty':((0,20),dict(
 tails=(sh(RT,-98),(357,205),15,310,2,1,'tail'),
 hemL=([(330,830),(420,820),(525,815),(520,900),(505,985),(400,980),(315,940),(312,870)],(430,790),20,210,1,0,'cloth'),
 hemR=([(670,800),(735,805),(760,880),(760,940),(715,975),(700,960),(685,870)],(700,785),20,200,1,0,'cloth'),
 pend=(sh(RA,-96),(564,512),0,20,1,0,'pend'),
 head=(sh(RHD,-98),0,0,0,3,1,'head')))}
def go(k):
    (ox,oy),Ls=L[k]; im=np.asarray(Image.open(D+k+'.png').convert('RGBA')); im=im.copy(); h,w=im.shape[:2]
    # scraps of white paper left in sharp corners of the cutout
    wt=(im[...,:3].min(-1)>190)&(im[...,3]>0); lb,n=N.label(wt); sz=np.bincount(lb.ravel()); t=np.unique(lb[N.binary_dilation(im[...,3]<30,iterations=2)&wt]); mn=N.mean(im[...,:3].min(-1),lb,np.arange(n+1)); t=[i for i in t if i and sz[i]<260 and mn[i]>(238 if k[0]=='r' else 0)]
    im[N.binary_dilation(np.isin(lb,t),iterations=1),3]=0
    rgb=im[...,:3]; al=im[...,3]
    Y=cv2.cvtColor(rgb,cv2.COLOR_RGB2GRAY); hgt=(255-cv2.GaussianBlur(Y,(3,3),0)).astype(np.uint8); hgt[al<60]=0
    taken=np.zeros((h,w),bool); M={}
    for n,(poly,pv,a,b,z,hd,kind) in sorted(Ls.items(),key=lambda q:-q[1][4]):   # front layers claim pixels first
        P=np.array([(x/2+ox,y/2+oy) for x,y in poly],np.float32); m=np.zeros((h,w),np.uint8); cv2.fillPoly(m,[P.round().astype(np.int32)],1)
        bd=4 if kind in('pend','fix') else 7
        ins=N.binary_erosion(m,iterations=bd); out=~N.binary_dilation(m,iterations=bd); mk=np.zeros((h,w),np.int16); mk[ins]=1; mk[out]=2
        ws=N.watershed_ift(hgt,mk)==1; ws=N.binary_opening(ws,iterations=1)|ins; ws=N.binary_dilation(ws,iterations=1); 
        if z<0: ws&=~(N.binary_dilation(~ws&(al>0),iterations=4)&(Y<125))   # parts behind: the front part keeps the ink line
        else: ws|=N.binary_dilation(ws,iterations=3)&(Y<105)
        M[n]=ws&~taken&(al>0); taken|=M[n]
    base=~taken&(al>0)
    # thin rims of body left along a layer's outer edge belong to that layer
    core=N.binary_opening(base,iterations=3); lb,_=N.label(core); sz=np.bincount(lb.ravel()); sz[0]=0; core=lb==sz.argmax()
    rim=base&~N.binary_dilation(core,iterations=4); names=list(M); ds=np.stack([N.distance_transform_edt(~M[n]) for n in names]); who=ds.argmin(0)
    for i,n in enumerate(names): M[n]|=rim&(who==i)
    base&=~rim
    for n in M:   # drop specks
        lb,_=N.label(M[n],np.ones((3,3))); sz=np.bincount(lb.ravel()); sz[0]=0; M[n]=M[n]&(sz[lb]>90)
    allo=np.stack([*M.values(),base]); orphan=(al>0)&~allo.any(0); wh=np.stack([N.distance_transform_edt(~m) for m in allo]).argmin(0)   # every pixel has an owner
    for i,n in enumerate(M): M[n]=M[n]|(orphan&(wh==i))
    base=base|(orphan&(wh==len(M)))
    vd=N.distance_transform_edt(al>40)
    def grow(own,over,r,n='',soft=None):      # own pixels, plus r px of painted colour hidden under `over`
        hard=over if soft is None else soft; near=N.binary_dilation(hard,iterations=1); solid=own&~(near|(N.binary_dilation(hard,iterations=2)&(Y<120))); src=own&~N.binary_dilation(over,iterations=6)
        dist=N.distance_transform_edt(~solid); fill=over&(dist<np.minimum(r,vd*.9))|(own&~solid)
        # hidden paint comes only from this layer's own flat colours, never from what covers it
        good=N.binary_erosion(own&~N.binary_dilation(over,iterations=4),iterations=1)&(Y>62)
        if good.sum()<200: good=own&~over
        if n=='hair': good&=(rgb.min(-1)<150)&(rgb[...,0]<180)
        ix=N.distance_transform_edt(~good,return_distances=False,return_indices=True); F=rgb[ix[0],ix[1]].astype(np.float32); F=cv2.GaussianBlur(F,(0,0),3)
        A=np.where(own,al,0).astype(float); A=np.where(fill&~own,255,A)
        lim=np.minimum(r,vd*.9); A=np.where(fill&~own,A*np.clip(lim-dist,0,2.5)/2.5,A)
        o=np.dstack([np.where(fill[...,None],F,rgb),A]).astype(np.uint8); s=o[...,3]>128; c=N.binary_closing(s,iterations=2)&~s&(al>128)&(rgb.min(-1)<150); o[c]=im[c]; return o
    res=[]; allm={**M,'body':base}
    zz={n:Ls[n][4] if n!='body' else 0 for n in allm}
    for n in sorted(allm,key=lambda q:zz[q]):
        over=np.zeros((h,w),bool)
        for q in allm:
            if zz[q]>zz[n]: over|=N.binary_closing(allm[q],iterations=14) if q=='pend' else allm[q]
        soft=np.zeros((h,w),bool)
        for q in allm:
            if zz[q]>zz[n] and not(q!='body' and Ls[q][6]=='cloth'): soft|=N.binary_closing(allm[q],iterations=14) if q=='pend' else allm[q]
        A=grow(allm[n],over,26 if n=='body' else 20,'hair' if n[:4]=='hair' else '',soft)
        if n[:4]=='hair':   # daylight between strands
            lt=N.binary_dilation((A[...,:3].min(-1)>178)&(A[...,3]>0),iterations=1); A[lt,3]=0
        ys,xs=np.where(A[...,3]>0); p=3; x0,y0,x1,y1=max(0,xs.min()-p),max(0,ys.min()-p),min(w,xs.max()+p+1),min(h,ys.max()+p+1)
        c=A[y0:y1,x0:x1].copy(); f=D+f'lay/{k}-{n}'; Image.fromarray(c).save(f+'.png')
        o=dict(n=n,x=int(x0),y=int(y0),w=int(x1-x0),h=int(y1-y0),z=zz[n],head=0,kind='body')
        if n!='body':
            poly,pv,a,b,z,hd,kind=Ls[n]; o.update(head=hd,kind=kind)
            if pv: o['p']=[pv[0]/2+ox,pv[1]/2+oy]
            if a=='y': o['ry']=[b[0]/2+oy,b[1]/2+oy]
            else: o['r0'],o['r1']=a/2,b/2
        res.append(o)
    return k,res
if __name__=='__main__':
    json.dump(dict(ThreadPoolExecutor(6).map(go,L)),open(D+'layers.json','w'))
