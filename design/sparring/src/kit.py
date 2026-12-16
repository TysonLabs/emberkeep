from PIL import Image, ImageDraw, ImageFont, ImageFilter
import math
F='/workspace/ek-emb18/cmd/internal/ui/fonts/'
def hexc(h,a=255):
    h=h.lstrip('#'); return (int(h[0:2],16),int(h[2:4],16),int(h[4:6],16),a)
PANEL=hexc('#1C1814',0xDB); RAISED=hexc('#2A241E'); ACTIVE=hexc('#3A2F1F'); BORDER=hexc('#6B5A3A')
GOLD=hexc('#D9A441'); COPPER=hexc('#C8742C'); EMBER=hexc('#FF8A24'); TEXT=hexc('#ECE4D6')
DIM=hexc('#A69E93'); ONLIGHT=hexc('#1A120A'); DANGER=hexc('#EB7365'); GOOD=hexc('#6CC46C')
GROUND=hexc('#14110F'); WELL=hexc('#1A1512'); TRAIL=hexc('#F5E8C1'); DODGEDIM=hexc('#8A8178')
CHIP=hexc('#14110F',0xE0)

def font(size,bold=True):
    return ImageFont.truetype(F+('BarlowSemiCondensed-SemiBold.ttf' if bold else 'BarlowSemiCondensed-Regular.ttf'),size)

class C:
    """draws in design units scaled by s onto an RGBA image"""
    def __init__(s_,img,s=1.0,ox=0,oy=0):
        s_.im=img; s_.s=s; s_.ox=ox; s_.oy=oy; s_.d=ImageDraw.Draw(img,'RGBA')
    def X(s_,x): return s_.ox+x*s_.s
    def Y(s_,y): return s_.oy+y*s_.s
    def rr(s_,x,y,w,h,r=6,fill=None,outline=None,width=1):
        box=[s_.X(x),s_.Y(y),s_.X(x+w)-1,s_.Y(y+h)-1]
        s_.d.rounded_rectangle(box,radius=r*s_.s,fill=fill,outline=outline,width=max(1,int(round(width*s_.s))))
    def rect(s_,x,y,w,h,fill):
        s_.d.rectangle([s_.X(x),s_.Y(y),s_.X(x+w)-1,s_.Y(y+h)-1],fill=fill)
    def text(s_,x,y,t,size=16,bold=True,fill=TEXT,anchor='la',outline=None,ow=2):
        f=font(max(1,int(round(size*s_.s))),bold)
        kw={}
        if outline: kw=dict(stroke_width=max(1,int(round(ow*s_.s))),stroke_fill=outline)
        s_.d.text((s_.X(x),s_.Y(y)),t,font=f,fill=fill,anchor=anchor,**kw)
    def tw(s_,t,size=16,bold=True):
        f=font(max(1,int(round(size*s_.s))),bold)
        return s_.d.textlength(t,font=f)/s_.s
    def circle(s_,cx,cy,r,fill=None,outline=None,width=1):
        s_.d.ellipse([s_.X(cx-r),s_.Y(cy-r),s_.X(cx+r)-1,s_.Y(cy+r)-1],fill=fill,outline=outline,width=max(1,int(round(width*s_.s))))
    def shadow(s_,x,y,w,h,r=6,reach=8,alpha=0.4,dy=2):
        lay=Image.new('RGBA',s_.im.size,(0,0,0,0)); ld=ImageDraw.Draw(lay)
        ld.rounded_rectangle([s_.X(x),s_.Y(y+dy),s_.X(x+w)-1,s_.Y(y+h+dy)-1],radius=r*s_.s,fill=(0,0,0,int(255*alpha)))
        lay=lay.filter(ImageFilter.GaussianBlur(reach*s_.s/2))
        s_.im.alpha_composite(lay); s_.d=ImageDraw.Draw(s_.im,'RGBA')
