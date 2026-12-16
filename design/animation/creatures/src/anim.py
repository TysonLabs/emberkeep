import math, copy

def ease(kind, u):
    u = max(0.0, min(1.0, u))
    if kind == 'linear': return u
    if kind == 'in': return u*u
    if kind == 'out': return 1-(1-u)*(1-u)
    if kind == 'hold': return 0.0
    return u*u*(3-2*u)  # in-out

SCALARS = ['Lift','X','Z','ScaleY','Stars','StarPhase','Dust','TeleP','TeleA']

def flat(p):
    d = {}
    for b, v in p.get('Bones', {}).items():
        for ax in ('Pitch','Tilt','Yaw'):
            d[(b, ax)] = v.get(ax, 0.0)
    for ax in ('Pitch','Tilt','Yaw'):
        d[('root', ax)] = p.get('Root', {}).get(ax, 0.0)
    for s in SCALARS:
        if s in p: d[s] = p[s]
    return d

def sample(keys, ms, defaults):
    """keys: list of dicts with ms, ease, pose. returns a frame dict."""
    ks = sorted(keys, key=lambda k: k['ms'])
    if ms <= ks[0]['ms']:
        a = b = ks[0]; u = 0
    elif ms >= ks[-1]['ms']:
        a = b = ks[-1]; u = 0
    else:
        for i in range(len(ks)-1):
            if ks[i]['ms'] <= ms <= ks[i+1]['ms']:
                a, b = ks[i], ks[i+1]; break
        span = b['ms'] - a['ms']
        u = ease(a.get('ease', 'in-out'), (ms - a['ms'])/span if span else 0)
    fa, fb = flat(a['pose']), flat(b['pose'])
    names = set(fa) | set(fb)
    out = {}
    for n in names:
        dflt = defaults.get(n, 0.0) if isinstance(n, str) else 0.0
        va = fa.get(n, dflt)
        vb = fb.get(n, dflt)
        out[n] = va + (vb-va)*u
    # telegraph flags from the latest key at or before ms
    cur = ks[0]
    for k in ks:
        if k['ms'] <= ms: cur = k
    fr = {'Bones': {}, 'Root': {}, 'Name': str(ms)}
    for n, v in out.items():
        if isinstance(n, str):
            fr[n] = v
        elif n[0] == 'root':
            fr['Root'][n[1]] = v
        else:
            fr['Bones'].setdefault(n[0], {})[n[1]] = v
    for flag in ('TeleOn', 'TeleFlash'):
        fr[flag] = cur.get(flag, cur['pose'].get(flag, False))
    return fr
