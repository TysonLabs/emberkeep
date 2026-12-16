# Sproutling (stand-in) keys. Lift is the body joint height; rest 0.25.
SD = {'Lift': 0.25, 'ScaleY': 1, 'TeleA': 1}
REST = {'Lift': 0.25, 'ScaleY': 1.0}
TELL = {'Lift': 0.25, 'ScaleY': 0.72, 'Bones': {'sprout': {'Pitch': -35}}}
SQUASH = {'Lift': 0.25, 'ScaleY': 0.58, 'Bones': {'sprout': {'Pitch': -60}}}
LAUNCH = {'Lift': 0.45, 'ScaleY': 1.25, 'Bones': {'sprout': {'Pitch': 20}, 'foot_r': {'Pitch': 30}, 'foot_l': {'Pitch': 30}}}
APEX = {'Lift': 1.9, 'ScaleY': 1.05, 'Root': {'Pitch': -20}, 'Bones': {'sprout': {'Pitch': 10}}}
LAND = {'Lift': 0.25, 'ScaleY': 0.62, 'Bones': {'sprout': {'Pitch': -55}}}

def wob(tilt, phase, stars=1, sy=0.92):
    return {'Lift': 0.25, 'ScaleY': sy, 'Root': {'Tilt': tilt}, 'Bones': {'sprout': {'Tilt': -1.6 * tilt}}, 'Stars': stars, 'StarPhase': phase}

RISE = {'Lift': 0.25, 'ScaleY': 1.0, 'Root': {'Tilt': 0}, 'Stars': 0, 'StarPhase': 2.6}

SPROUT = [
 dict(ms=0,    name='rest, circle appears', ease='out', pose=REST, TeleOn=True),
 dict(ms=200,  name='tell: squash (most of it)', ease='in-out', pose=TELL, TeleOn=True),
 dict(ms=600,  name='squash held: leap starts', ease='out', pose=SQUASH, TeleOn=True),
 dict(ms=700,  name='leap: push off, stretched', ease='out', pose=LAUNCH, TeleOn=True),
 dict(ms=850,  name='leap: top of the arc, flash', ease='in', pose=APEX, TeleOn=True, TeleFlash=True),
 dict(ms=1000, name='land and HIT: fill full', ease='out', pose=LAND, TeleOn=True, TeleFlash=True),
 dict(ms=1150, name='open: wobble right', ease='in-out', pose=wob(22, 0.0)),
 dict(ms=1450, name='open: wobble left', ease='in-out', pose=wob(-22, 0.35)),
 dict(ms=1750, name='open: wobble right', ease='in-out', pose=wob(20, 0.7)),
 dict(ms=2050, name='open: wobble left', ease='in-out', pose=wob(-20, 1.05)),
 dict(ms=2300, name='open ends: wobble settling', ease='in-out', pose=wob(8, 1.35, stars=0.6, sy=0.96)),
 dict(ms=2500, name='recover: stars gone', ease='in-out', pose=RISE),
 dict(ms=2700, name='rest', pose=REST),
]
# travel: hops onto the circle, whose centre is 4 blocks ahead (proposed spot)
XS = {0: 0, 200: 0, 600: 0, 700: 0.45, 850: 1.7, 1000: 3.0}
for k in SPROUT:
    k['pose'] = dict(k['pose']); k['pose']['X'] = XS.get(k['ms'], 3.0)
