import copy
BD = {'Lift': 0.8125, 'ScaleY': 1, 'TeleA': 1}
def legs(f, b, fo=0):
    d = {}
    for s, sg in (('leg_fr', 1), ('leg_fl', -1), ('leg_br', 1), ('leg_bl', -1)):
        d[s] = {'Pitch': f if s[4] == 'f' else b, 'Tilt': fo * sg}
    return d
REST = {'Lift': 0.8125}
TELL = {'Lift': 0.66, 'Bones': {**legs(-75, 75), 'head': {'Pitch': -40}}}
TUCK = {'Lift': 0.60, 'Bones': {**legs(-90, 90), 'head': {'Pitch': -50}}}
TUCKW = {'Lift': 0.60, 'Root': {'Tilt': 12}, 'Bones': {**legs(-90, 90), 'head': {'Pitch': -50}}}
TUCKW2 = {'Lift': 0.60, 'Root': {'Tilt': -12}, 'Bones': {**legs(-90, 90), 'head': {'Pitch': -50}}}
ROLL = lambda ang: {'Lift': 0.95, 'Root': {'Pitch': ang}, 'Bones': {**legs(-90, 90), 'head': {'Pitch': -50}}}
HIT = {'Lift': 0.95, 'Root': {'Pitch': -720}, 'Bones': {**legs(-90, 90), 'head': {'Pitch': -50}}}
TIP = {'Lift': 1.0, 'Root': {'Tilt': 110, 'Pitch': -720}, 'Bones': {**legs(-50, 50, 25), 'head': {'Pitch': -10}}}
def belly(legwave, tilt, phase, stars=1, yaw=0):
    return {'Lift': 1.0, 'Root': {'Tilt': tilt, 'Pitch': -720, 'Yaw': yaw}, 'Bones': {**legs(-20 + legwave, 20 - legwave, 50), 'head': {'Pitch': 30}}, 'Stars': stars, 'StarPhase': phase}
UP1 = {'Lift': 0.85, 'Root': {'Tilt': 60, 'Pitch': -720}, 'Bones': {**legs(-40, 40), 'head': {'Pitch': 0}}, 'Stars': 0, 'StarPhase': 3.0}

BRAMBLE = [
 dict(ms=0,    name='rest, strip appears', ease='out', pose=REST, TeleOn=True),
 dict(ms=200,  name='tell: tucking (most of it)', ease='in-out', pose=TELL, TeleOn=True),
 dict(ms=400,  name='tucked, wobble right', ease='in-out', pose=TUCKW, TeleOn=True),
 dict(ms=600,  name='tucked, wobble left: roll starts', ease='in', pose=TUCKW2, TeleOn=True),
 dict(ms=800,  name='rolling, flash starts 850', ease='linear', pose=ROLL(-360), TeleOn=True),
 dict(ms=1000, name='roll ends and HIT: fill full', ease='out', pose=HIT, TeleOn=True, TeleFlash=True),
 dict(ms=1200, name='tips over', ease='out', pose=TIP, TeleOn=False),
 dict(ms=1400, name='open: belly up', ease='in-out', pose=belly(0, 180, 0.0)),
 dict(ms=1700, name='open: legs paddle, rock', ease='in-out', pose=belly(15, 170, 0.4, yaw=8)),
 dict(ms=2000, name='open: legs paddle, rock', ease='in-out', pose=belly(-10, 190, 0.8, yaw=-8)),
 dict(ms=2300, name='open: legs paddle, rock', ease='in-out', pose=belly(15, 170, 1.2, yaw=8)),
 dict(ms=2500, name='open ends', ease='in-out', pose=belly(0, 180, 1.45, stars=0.5)),
 dict(ms=2750, name='recover: rolling back onto its feet, stars gone', ease='in-out', pose=UP1),
 dict(ms=3000, name='rest', pose={'Lift': 0.8125, 'Root': {'Pitch': -720}}),
]
XB = {0: 0, 200: 0, 400: 0, 600: 0, 800: 3.0, 1000: 5.8}
for k in BRAMBLE:
    k['pose'] = copy.deepcopy(k['pose']); k['pose']['X'] = XB.get(k['ms'], 5.8)
