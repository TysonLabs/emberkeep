from PIL import Image, ImageDraw
import kit as K
from kit import *
from icons import shield_slam
from glyphs import swing, roll, heart, lock

SLOT=64; GAP=8; RAD=6
KEY_W={'LMB':36,'Shift':44}

def shade(img, share):
    """radial cooldown cover: dark sector over the share still left, clearing clockwise from the top"""
    if share<=0: return img
    m=Image.new('L',img.size,0); d=ImageDraw.Draw(m)
    W,H=img.size
    # pie from -90+360*(1-share) to 270
    start=-90+360*(1-share)
    d.pieslice([-W,-H,2*W,2*H],start,270,fill=int(255*0.67))
    # clip to rounded slot
    clip=Image.new('L',img.size,0); ImageDraw.Draw(clip).rounded_rectangle([0,0,W-1,H-1],radius=RAD*W/SLOT,fill=255)
    from PIL import ImageChops
    m=ImageChops.multiply(m,clip)
    lay=Image.new('RGBA',img.size,(0,0,0,255)); lay.putalpha(m)
    img.alpha_composite(lay); return img

def grey(icon, alpha=1.0, dim=0.55):
    g=icon.convert('LA').convert('RGBA')
    px=g.load()
    for y in range(g.size[1]):
        for x in range(g.size[0]):
            r,gg,b,a=px[x,y]
            v=int((r*0.3+gg*0.59+b*0.11)*dim+40)
            px[x,y]=(v,v,v,int(a*alpha))
    return g

def fade_icon(icon,a):
    ic=icon.copy(); al=ic.getchannel('A').point(lambda v:int(v*a)); ic.putalpha(al); return ic

def tint(icon,col):
    ic=Image.new('RGBA',icon.size,col); ic.putalpha(icon.getchannel('A')); return ic

def slot(c, x, y, icon, key, state='ready', secs=None, share=0.0, s=None, glow=False, badge=None, dimicon=False):
    """draw one slot. state: ready, hover, pressed, aimed, cooldown, unavailable, range, locked, unlock, empty, dodge_wait_rm"""
    sc=c.s
    body=RAISED; edge=BORDER; ew=1; ic=icon
    if state=='hover': body=K.hexc('#393229'); edge=GOLD
    if state=='pressed': body=K.hexc('#211C17'); edge=GOLD
    if state=='unlock': glow=True
    # backing and body
    c.rr(x-1,y-1,SLOT+2,SLOT+2,RAD+1,fill=GROUND)
    c.rr(x,y,SLOT,SLOT,RAD,fill=body)
    if glow:
        g=K.hexc('#D9A441',71)
        c.rr(x-3,y-3,SLOT+6,SLOT+6,RAD+3,outline=g,width=3)
    if icon is not None:
        ic=icon
        if state=='unavailable': ic=tint(grey(icon,dim=0.5),(120,110,100,255)); ic=fade_icon(ic,0.85)
        if state=='range': ic=fade_icon(grey(icon,dim=0.7),0.8)
        if state=='cooldown': ic=fade_icon(icon,0.8)
        if state=='pressed':
            pass
        off=1 if state=='pressed' else 0
        px=int(round(c.X(x+8))); py=int(round(c.Y(y+8+off)))
        size=int(round(48*sc))
        c.im.alpha_composite(ic.resize((size,size),Image.NEAREST),(px,py-int(round(4*sc))))
    if state=='cooldown':
        # render shade on a slot-sized layer
        size=int(round(SLOT*sc))
        lay=Image.new('RGBA',(size,size),(0,0,0,0))
        shade(lay,share)
        c.im.alpha_composite(lay,(int(round(c.X(x))),int(round(c.Y(y)))))
        c.d=ImageDraw.Draw(c.im,'RGBA')
        if secs is not None:
            c.text(x+SLOT/2,y+SLOT/2-2,str(secs),28,True,TEXT,anchor='mm',outline=GROUND,ow=3)
    if state=='unavailable':
        # small ember-essence drop mark, bottom right, in danger colour
        cx,cy=x+SLOT-13,y+13
        c.d.polygon([(c.X(cx),c.Y(cy-8)),(c.X(cx-6),c.Y(cy+2)),(c.X(cx+6),c.Y(cy+2))],fill=DANGER)
        c.circle(cx,cy+2,6,fill=DANGER)
        c.d.polygon([(c.X(cx),c.Y(cy-10)),(c.X(cx-8),c.Y(cy+2)),(c.X(cx+8),c.Y(cy+2))],outline=GROUND)
    if state=='range':
        # broken target ring mark top right: circle with a slash
        cx,cy=x+SLOT-13,y+13
        c.circle(cx,cy,7,fill=GROUND,outline=EMBER,width=2)
        c.d.line([c.X(cx-5),c.Y(cy+5),c.X(cx+5),c.Y(cy-5)],fill=EMBER,width=max(1,int(2*sc)))
    if state=='locked':
        size=int(round(24*sc))
        c.im.alpha_composite(lock().resize((size,size),Image.NEAREST),(int(round(c.X(x+20))),int(round(c.Y(y+20)))))
        c.d=ImageDraw.Draw(c.im,'RGBA')
    if state=='aimed': edge=GOLD; ew=2
    if state=='unlock': edge=GOLD; ew=2
    if state=='dodge_wait_rm': edge=DODGEDIM
    c.rr(x,y,SLOT,SLOT,RAD,outline=edge,width=ew)
    if state=='aimed':
        # pointer: small gold triangle above the slot
        c.d.polygon([(c.X(x+SLOT/2-6),c.Y(y-9)),(c.X(x+SLOT/2+6),c.Y(y-9)),(c.X(x+SLOT/2),c.Y(y-2))],fill=GOLD)
    if key:
        kw=max(24, c.tw(key,16)+12)
        kx=x+(SLOT-kw)/2; ky=y+SLOT-10
        kc=GOLD if state not in ('locked','unavailable','range') else DIM
        c.rr(kx,ky,kw,20,4,fill=K.hexc('#14110F',0xF0),outline=BORDER if state!='aimed' else GOLD,width=1)
        c.text(x+SLOT/2,ky+10,key,16,True,kc if state!='pressed' else TEXT,anchor='mm')
    if badge:
        pass

def keycap(c,x,y,key,off=False):
    w=max(24,c.tw(key,13)+12)
    c.rr(x,y,w,24,4,outline=BORDER,width=1)
    c.text(x+w/2,y+12,key,13,True,DIM if off else TEXT,anchor='mm')
    return w

def health(c,x,y,share=1.0,n='100 / 100',low=False):
    # heart icon 24, bar 200x20 in a 212x28 frame? use flat: heart + bar
    hs=int(round(24*c.s))
    c.im.alpha_composite(heart().resize((hs,hs),Image.NEAREST),(int(round(c.X(x))),int(round(c.Y(y+2)))))
    c.d=ImageDraw.Draw(c.im,'RGBA')
    bx=x+32; bw=200; bh=20
    c.rr(bx-4,y-4,bw+8,bh+8,6,fill=PANEL)
    c.rr(bx,y,bw,bh,3,fill=WELL)
    col=DANGER if low else GOOD
    if share>0: c.rr(bx+1,y+1,(bw-2)*share,bh-2,2,fill=col)
    c.rr(bx-4,y-4,bw+8,bh+8,6,outline=BORDER,width=1)
    c.text(bx+bw+12,y+bh/2,n,18,True,TEXT,anchor='lm',outline=GROUND,ow=2)

def waves(c,x,y,done=1,total=3):
    """three dots 16 px, gap 8"""
    for i in range(total):
        cx=x+8+i*24; cy=y+8
        if i<done:
            c.circle(cx,cy,8,fill=GOLD,outline=GROUND,width=2)
        elif i==done:
            c.circle(cx,cy,8,fill=K.hexc('#14110F',0xB0),outline=TEXT,width=2)
        else:
            c.circle(cx,cy,8,fill=K.hexc('#14110F',0xB0),outline=DIM,width=2)

def dodge_counter(c,x,y,n=3,pop=False):
    """clean-dodge counter: pill 72x32, roll mark + count. pop = the moment after a clean dodge."""
    w,h=(78,36) if pop else (72,32)
    x0=x-(w-72)/2; y0=y-(h-32)/2
    c.rr(x0,y0,w,h,h/2,fill=PANEL,outline=GOLD if pop else BORDER,width=2 if pop else 1)
    size=int(round(22*c.s))
    c.im.alpha_composite(roll(GOLD).resize((size,size),Image.NEAREST),(int(round(c.X(x0+8))),int(round(c.Y(y0+(h-22)/2)))))
    c.d=ImageDraw.Draw(c.im,'RGBA')
    c.text(x0+w-14,y0+h/2,str(n),24 if not pop else 28,True,GOLD if pop else TEXT,anchor='rm')
