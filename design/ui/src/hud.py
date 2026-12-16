from PIL import Image
import kit as K
from kit import *
from bar import *
from icons import shield_slam
from glyphs import swing, roll

SY=616  # slot top

def mode_pill(c,cx,y,build_ok=False):
    t1='Fighting mode'; t2='Build mode'
    w1=c.tw(t1,13); kw=max(24,c.tw('B',13)+12); w2=c.tw(t2,13)
    W=12+w1+12+kw+6+w2+12
    x=cx-W/2
    c.rr(x,y,W,24,12,fill=PANEL)
    dx=x+8; c.circle(dx+4,y+12,4,fill=EMBER)
    c.text(x+12+8,y+12,t1,13,True,TEXT,anchor='lm')
    kx=x+12+w1+12
    keycap(c,kx,y,  'B',off=not build_ok)
    c.text(kx+kw+6,y+12,t2,13,True,DIM,anchor='lm')
    return W

def names(c,x,name,col=DIM):
    c.text(x+SLOT/2, SY+SLOT+14, name, 14, True, col, anchor='ma', outline=GROUND, ow=2)

def new_hud(im, slam='ready', secs=None, share=0, dodge='ready', waves_done=1, dodges=3, pop=False, health_share=1.0, hn='100 / 100', low=False, aimed=False):
    c=C(im)
    mode_pill(c,640,580)
    xs=[536,608,680]
    # slots shadows
    for x in xs: c.shadow(x,SY,SLOT,SLOT,RAD,8,0.45,3)
    slot(c,xs[0],SY,swing(),'LMB','ready')
    st='aimed' if aimed else slam
    slot(c,xs[1],SY,shield_slam(),'1',st,secs=secs,share=share)
    slot(c,xs[2],SY,roll(GOLD if dodge=='ready' else DODGEDIM),'Shift',dodge,glow=(dodge=='ready'))
    names(c,xs[0],'Swing'); names(c,xs[1],'Shield slam', GOLD if aimed else DIM); names(c,xs[2],'Dodge')
    # health left
    health(c,214,SY+22,health_share,hn,low)
    # waves + counter right
    waves(c,784,SY+8,waves_done)
    dodge_counter(c,784,SY+36,dodges,pop)
    return im

if __name__=='__main__':
    im=Image.open('plate.png').convert('RGBA')
    new_hud(im)
    im.save('try.png')
