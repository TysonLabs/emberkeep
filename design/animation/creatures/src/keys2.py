from keys import hb, STAND, TELL
import copy
def cp(p, **kw):
    q = copy.deepcopy(p); q.update(kw); return q

CROUCH = {'Bones': hb(body=22, head=-14, jaw=-20, tail=10, tipt=5, L=(22,-75,-45,80)), 'Lift': 1.10}
AIR = {'Bones': hb(body=-8, head=-5, jaw=-42, tail=15, tipt=8, L=(60,-10,-60,20)), 'Lift': 1.45}
SNAP = {'Bones': hb(body=10, head=-8, jaw=-4, tail=5, L=(40,-20,-50,60)), 'Lift': 1.10}
SKID = {'Bones': hb(body=-14, head=-22, hyaw=10, jaw=-22, tail=-20, L=(45,-15,45,25), fo=20, ho=15), 'Lift': 1.12, 'Dust': 0.8}
def sit(hyaw, body, phase, stars=1, dust=0):
    return {'Bones': hb(body=body, head=-15 if hyaw < 0 else -13, hyaw=hyaw, jaw=-30, tail=-10, L=(20,0,-40,90)), 'Lift': 1.20, 'Stars': stars, 'StarPhase': phase, 'Dust': dust}
RISE = {'Bones': hb(body=-10, head=-6, jaw=-10, tail=-4, L=(10,0,-20,40)), 'Lift': 1.26, 'Stars': 0, 'StarPhase': 2.2}

# travel: the line is 6 blocks from the hound's middle at the start. The middle
# moves 4.0 blocks so the jaws reach the far end (head is ~1.9 ahead of the middle).
XH = {0:0, 200:0, 550:-0.1, 680:1.6, 800:4.0, 1000:4.5, 1300:4.5, 1650:4.5, 2000:4.5, 2200:4.5, 2400:4.5, 2600:4.5}

HOUND = [
 dict(ms=0,    name='stand, telegraph appears', ease='out',    pose=STAND, TeleOn=True),
 dict(ms=200,  name='tell: crouch (most of it)', ease='in-out', pose=TELL, TeleOn=True),
 dict(ms=550,  name='crouch held: lunge starts', ease='out',   pose=CROUCH, TeleOn=True),
 dict(ms=680,  name='lunge: in the air, flash starts 650', ease='in', pose=AIR, TeleOn=True, TeleFlash=True),
 dict(ms=800,  name='snap and hit: fill full', ease='out',     pose=SNAP, TeleOn=True, TeleFlash=True),
 dict(ms=1000, name='skid: slides, legs splay', ease='out',    pose=SKID, TeleOn=False),
 dict(ms=1300, name='open: sits back, head down', ease='linear', pose=sit(-28,-25,0.0,dust=0.2)),
 dict(ms=1650, name='open: head shake right', ease='linear',   pose=sit(28,-23,0.5)),
 dict(ms=2000, name='open: head shake left', ease='linear',    pose=sit(-28,-25,1.0)),
 dict(ms=2200, name='open ends', ease='in-out',               pose=sit(20,-24,1.3)),
 dict(ms=2400, name='recover: rising, stars gone', ease='in-out', pose=RISE),
 dict(ms=2600, name='stand', pose=STAND),
]
for k in HOUND:
    k['pose'] = cp(k['pose'], X=XH[k['ms']])

def tele_state(ms, windup, keys_end_fade=200):
    """returns (on, progress, flash, alpha) per telegraphs_v1"""
    if ms < 0 or ms > windup + 200:
        return False, 0, False, 1
    if ms <= windup:
        return True, ms / windup, ms >= windup - 150, 1
    if ms <= windup + 80:
        return True, 1, True, 1
    return True, 1, True, max(0.0, 1 - (ms - windup - 80) / 120)
