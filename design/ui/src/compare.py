from PIL import Image, ImageDraw
from kit import *
from hud import new_hud
R='/workspace/ek-main/design/ui/review/'
old=Image.open('game_fighting.png').convert('RGBA')
new=Image.open('plate.png').convert('RGBA'); new_hud(new)
new.save(R+'action_bar_v2_ingame_1280x720.png')
# cooldown variant
nc=Image.open('plate.png').convert('RGBA'); new_hud(nc,slam='cooldown',secs=4,share=0.66,dodge='cooldown',waves_done=2,dodges=4,pop=True)
nc.save('ingame_cooldown.png')
def band(im):
    b=im.crop((0,470,1280,720))
    return b
W=1320
out=Image.new('RGBA',(W,2*250+150),(28,24,20,255)); d=ImageDraw.Draw(out)
f=font(24); fs=font(16,False)
y=16
d.text((20,y),'Now: fighting bar on main (28b74cb), training grounds, 1280 x 720',font=f,fill=TEXT); y+=36
out.alpha_composite(band(old),(20,y)); y+=250+20
d.text((20,y),'Proposed: action bar v2 with the Sparring bottom HUD (health, wave dots, clean-dodge counter)',font=f,fill=TEXT); y+=36
out.alpha_composite(band(new),(20,y)); y+=250+16
d.text((20,y),'Old bar and top-left health removed from the game capture and filled with nearby ground; the new HUD is drawn over it.',font=fs,fill=DIM)
out.save(R+'action_bar_old_vs_new.png')
