# EMB-17 pose keys. Angles in degrees. Conventions (rig of main 28b74cb):
# Pitch + lifts what points forward; on the body + lowers the nose? -- see spec.
from poses_hound import legs

def hound_legs_in(b, fu, fl, hu, hl, fo=0, ho=0):
    b.update(legs(fu, fl, hu, hl, fo=fo or None, ho=ho or None)); return b

HD = {'Lift': 1.3125, 'ScaleY': 1, 'TeleA': 1}

def hb(body=0, head=0, hyaw=0, jaw=0, tail=0, tipt=0, L=(0,0,0,0), fo=0, ho=0):
    b = {'body': {'Pitch': body}, 'head': {'Pitch': head, 'Yaw': hyaw}, 'jaw': {'Pitch': jaw},
         'tail': {'Pitch': tail}, 'tail_tip': {'Pitch': tipt}}
    return hound_legs_in(b, *L, fo=fo, ho=ho)

STAND = {'Bones': hb(), 'Lift': 1.3125}
TELL = {'Bones': hb(body=16, head=-10, jaw=-14, tail=8, tipt=4, L=(16,-56,-34,60)), 'Lift': 1.16}
CROUCH = {'Bones': hb(body=22, head=-14, jaw=-20, tail=10, tipt=5, L=(22,-75,-45,80)), 'Lift': 1.10}
PUSH = {'Bones': hb(body=25, head=-16, jaw=-28, tail=12, tipt=6, L=(24,-80,-50,88)), 'Lift': 1.06}
AIR = {'Bones': hb(body=-8, head=-5, jaw=-42, tail=15, tipt=8, L=(60,-10,-60,20)), 'Lift': 1.45}
SNAP = {'Bones': hb(body=10, head=-8, jaw=-4, tail=5, L=(40,-20,-50,60)), 'Lift': 1.10}
SKID = {'Bones': hb(body=-14, head=-22, hyaw=10, jaw=-22, tail=-20, L=(45,-15,45,25), fo=20, ho=15), 'Lift': 1.12, 'Dust': 0.8}
SITA = {'Bones': hb(body=-25, head=-15, hyaw=-28, jaw=-30, tail=-10, L=(20,0,-40,90)), 'Lift': 1.20, 'Stars': 1, 'StarPhase': 0.0, 'Dust': 0.3}
SITB = {'Bones': hb(body=-23, head=-13, hyaw=28, jaw=-30, tail=-10, L=(20,0,-40,90)), 'Lift': 1.20, 'Stars': 1, 'StarPhase': 0.5, 'Dust': 0}
SITC = {'Bones': hb(body=-25, head=-15, hyaw=-28, jaw=-30, tail=-10, L=(20,0,-40,90)), 'Lift': 1.20, 'Stars': 1, 'StarPhase': 1.0}
SITD = {'Bones': hb(body=-23, head=-13, hyaw=28, jaw=-30, tail=-10, L=(20,0,-40,90)), 'Lift': 1.20, 'Stars': 1, 'StarPhase': 1.5}
RISE = {'Bones': hb(body=-10, head=-6, hyaw=0, jaw=-10, tail=-4, L=(10,0,-20,40)), 'Lift': 1.26, 'Stars': 0, 'StarPhase': 1.7}

HOUND = [
 dict(ms=0, name='stand (idle circling)', ease='out', pose=STAND, TeleOn=False),
 dict(ms=200, name='tell: crouch', ease='in-out', pose=TELL, TeleOn=True),
 dict(ms=650, name='crouch held, deeper', ease='in-out', pose=CROUCH, TeleOn=True),
 dict(ms=800, name='launch: fill full, flash', ease='out', pose=PUSH, TeleOn=True, TeleFlash=True),
 dict(ms=950, name='lunge: in the air', ease='in', pose=AIR, TeleOn=True, TeleFlash=True),
 dict(ms=1100, name='snap: hit at the end of the line', ease='out', pose=SNAP, TeleOn=True, TeleFlash=True),
 dict(ms=1300, name='skid: slides, legs splay', ease='out', pose=SKID, TeleOn=False),
 dict(ms=1500, name='open: sits back, head down', ease='linear', pose=SITA),
 dict(ms=1850, name='open: head shake right', ease='linear', pose=SITB),
 dict(ms=2200, name='open: head shake left', ease='linear', pose=SITC),
 dict(ms=2500, name='open ends: head shake right', ease='in-out', pose=SITD),
 dict(ms=2700, name='recover: rising, stars gone', ease='in-out', pose=RISE),
 dict(ms=2900, name='stand', pose=STAND),
]

# X offsets: hound travels down the line during the lunge (800-1100), then skids on (1100-1300)
for k in HOUND:
    k['pose'] = dict(k['pose'])
XH = {0:0, 200:0, 650:-0.1, 800:-0.15, 950:2.0, 1100:4.0, 1300:4.6, 1500:4.6, 1850:4.6, 2200:4.6, 2500:4.6, 2700:4.6, 2900:4.6}
for k in HOUND:
    k['pose']['X'] = XH[k['ms']]
