from PIL import Image, ImageDraw
import math
OUT=(20,17,15,255)
RIM_D=(142,148,156,255); RIM=(201,205,211,255); RIM_L=(238,241,244,255)
GOLD_D=(168,120,42,255); GOLD=(217,164,65,255); GOLD_L=(246,217,138,255)
BRN_D=(74,46,28,255); BRN=(122,78,46,255); BRN_L=(160,108,66,255)
ARC=(255,244,220,255); ARC_S=(217,164,65,255)

def swing():
    im=Image.new('RGBA',(48,48),(0,0,0,0)); px=im.load()
    # sword-arc: a crescent band sweeping from upper right down to lower left,
    # thick in the middle, tapering at both ends. Centre of the swing.
    cx,cy=20.0,29.0
    A0,A1=-100.0,50.0   # degrees, 0 = right, clockwise down (screen y down)
    for y in range(48):
        for x in range(48):
            dx,dy=x+0.5-cx,y+0.5-cy
            r=math.hypot(dx,dy); a=math.degrees(math.atan2(dy,dx))
            if a<A0-20: a+=360
            if A0<=a<=A1:
                t=(a-A0)/(A1-A0)
                w=6.5*math.sin(math.pi*t)**0.7   # thickness
                ro=24.0; ri=ro-w
                if ri<=r<=ro:
                    px[x,y]=ARC if r>ri+w*0.45 else ARC_S
    # outline the arc
    arc=[(x,y) for y in range(48) for x in range(48) if px[x,y][3]]
    s=set(arc)
    for (x,y) in arc:
        for dx in (-1,0,1):
            for dy in (-1,0,1):
                nx,ny=x+dx,y+dy
                if 0<=nx<48 and 0<=ny<48 and (nx,ny) not in s:
                    px[nx,ny]=OUT
    # sword on top, from lower-left grip to upper-right tip, diagonal
    d=ImageDraw.Draw(im)
    ux,uy=0.7071,-0.7071   # along blade
    nx,ny=0.7071,0.7071    # across blade
    def P(t,o): return (t*ux+o*nx, t*uy+o*ny)
    gx,gy=14.0,33.0        # guard centre
    def Q(t,o):
        x,y=P(t,o); return (gx+x,gy+y)
    # outline sword silhouette
    def blade(w_out,w_in,c_out,c_in):
        L=24.0
        pts=[Q(2,-w_out),Q(L-5,-w_out),Q(L+2,0),Q(L-5,w_out),Q(2,w_out)]
        d.polygon(pts,fill=c_out)
    blade(4.6,0,OUT,None)
    # guard outline
    d.polygon([Q(0.5,-7.5),Q(3.2,-7.5),Q(3.2,7.5),Q(0.5,7.5)],fill=OUT)
    d.polygon([Q(-1.8,-6.5),Q(1.0,-6.5),Q(1.0,6.5),Q(-1.8,6.5)],fill=OUT)
    # grip + pommel outline
    d.polygon([Q(-1.5,-2.6),Q(-8.0,-2.6),Q(-8.0,2.6),Q(-1.5,2.6)],fill=OUT)
    x0,y0=Q(-10.2,0); d.ellipse([x0-3.4,y0-3.4,x0+3.4,y0+3.4],fill=OUT)
    # blade fill
    L=24.0
    d.polygon([Q(2.6,-3.0),Q(L-5.2,-3.0),Q(L-0.6,0),Q(L-5.2,3.0),Q(2.6,3.0)],fill=RIM)
    # blade light edge (upper-left side) and dark edge
    d.polygon([Q(2.6,-3.0),Q(L-5.2,-3.0),Q(L-2.0,-1.2),Q(2.6,-1.2)],fill=RIM_L)
    d.polygon([Q(2.6,1.4),Q(L-4.6,1.4),Q(L-5.2,3.0),Q(2.6,3.0)],fill=RIM_D)
    # guard
    d.polygon([Q(-0.6,-5.6),Q(2.0,-5.6),Q(2.0,5.6),Q(-0.6,5.6)],fill=GOLD)
    d.polygon([Q(-0.6,-5.6),Q(0.6,-5.6),Q(0.6,5.6),Q(-0.6,5.6)],fill=GOLD_L)
    d.polygon([Q(1.4,-5.6),Q(2.0,-5.6),Q(2.0,5.6),Q(1.4,5.6)],fill=GOLD_D)
    # grip
    d.polygon([Q(-1.6,-1.6),Q(-8.0,-1.6),Q(-8.0,1.6),Q(-1.6,1.6)],fill=BRN)
    d.polygon([Q(-1.6,-1.6),Q(-8.0,-1.6),Q(-8.0,-0.6),Q(-1.6,-0.6)],fill=BRN_L)
    # pommel
    x0,y0=Q(-10.2,0); d.ellipse([x0-2.2,y0-2.2,x0+2.2,y0+2.2],fill=GOLD)
    return im

if __name__=='__main__':
    im=swing(); im.save('/workspace/swing_draft.png')
    bg=Image.new('RGBA',(48,48),(42,36,30,255)); bg.alpha_composite(im)
    bg.resize((384,384),Image.NEAREST).save('/workspace/swing_draft_8x.png')
