from PIL import Image, ImageDraw
import kit as K
from kit import *
from bar import slot
from icons import shield_slam
from glyphs import roll

S=1.5
W,H=1500,1230
im=Image.new('RGBA',(W,H),hexc('#3A342C'))
c=C(im,S)
c.text(24,18,'Action bar v2: slot states (shown at 1.5x)',26,True,TEXT)
c.text(24,54,'Each state also differs by a shape, mark or word, never by colour alone.',16,False,DIM)
states=[
 ('ready','Ready','Full colour icon, 1 px border'),
 ('hover','Hover','Body lighter, 1 px gold edge'),
 ('pressed','Pressed','Body darker, icon 1 px down'),
 ('aimed','Aimed','2 px gold edge, gold pointer'),
 ('cooldown','Cooldown 4 s','Radial shade, seconds 28 px'),
 ('cooldown1','Cooldown 1 s','Seconds stay until ready'),
 ('unavailable','Unavailable','Grey icon, ember-drop mark'),
 ('range','Out of range','Dim icon, slashed ring mark'),
 ('locked','Locked / empty','Padlock, no key cap'),
 ('unlock','Newly unlocked','Gold edge and soft glow'),
]
for i,(st,title,desc) in enumerate(states):
    col=i%5; row=i//5
    x=60+col*144; y=130+row*240
    kw=dict()
    icon=shield_slam(); key='1'
    s=st
    if st=='cooldown': slot(c,x,y,icon,key,'cooldown',secs=4,share=0.66)
    elif st=='cooldown1': slot(c,x,y,icon,key,'cooldown',secs=1,share=0.16)
    elif st=='locked': slot(c,x,y,None,None,'locked')
    else: slot(c,x,y,icon,key,s)
    c.text(x+32,y+92,title,18,True,TEXT,anchor='ma')
    # wrap desc
    words=desc.split(); lines=['']; 
    for w in words:
        t=(lines[-1]+' '+w).strip()
        if c.tw(t,14,False)>130: lines.append(w)
        else: lines[-1]=t
    for j,l in enumerate(lines): c.text(x+32,y+116+j*18,l,14,False,DIM,anchor='ma')
# dodge states column at right
x0=60
c.text(x0,545,"Dodge slot",20,True,GOLD)
ds=[('ready','Ready: gold ring'),('wait','Waiting: radial shade'),('dodge_wait_rm','Waiting, reduced motion: dim ring'),('pressed','Pressed')]
for i,(st,lab) in enumerate(ds):
    x=x0+ (i%2)*440; y=576+(i//2)*96
    if st=='ready': slot(c,x,y,roll(GOLD),'Shift','ready',glow=True)
    elif st=='wait': slot(c,x,y,roll(GOLD),'Shift','cooldown',share=0.5)
    elif st=='dodge_wait_rm': slot(c,x,y,roll(DODGEDIM),'Shift','dodge_wait_rm')
    else: slot(c,x,y,roll(GOLD),'Shift','pressed',glow=True)
    c.text(x+76,y+32,lab,16,True,TEXT,anchor='lm')
c.text(24,790,'Slot 64 x 64, radius 6, icon 48 x 48 drawn 4 px above centre to clear the key cap. Sizes at 1280 x 720, UI scale 100%.',15,False,DIM)
im.save('/workspace/ek-main/design/ui/review/action_bar_v2_states.png')
