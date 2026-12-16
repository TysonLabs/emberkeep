import sys, re
sys.path.insert(0,'.')
def fmt(v):
    s = f'{v:.3f}'.rstrip('0').rstrip('.')
    return '0' if s in ('-0','') else s
def group(b):
    return re.sub(r'_[rl]$','',b)
def table(keys, title):
    out = [f'### {title}', '', '| ms | Moment | Part | Values | Ease to next |', '|---|---|---|---|---|']
    for k in keys:
        p = k['pose']
        rows = []
        bones = p.get('Bones', {})
        done = set()
        for b, vals in bones.items():
            g = group(b)
            if g in done: continue
            done.add(g)
            pair = [x for x in bones if group(x) == g]
            same = all(bones[x] == vals for x in pair)
            name = g + (' (both sides)' if len(pair) > 1 and same else '')
            if len(pair) > 1 and not same:
                for x in pair:
                    rows.append((x, ', '.join(f'{ax.lower()} {fmt(y)}°' for ax, y in bones[x].items())))
                continue
            if all(y == 0 for y in vals.values()):
                continue
            rows.append((name, ', '.join(f'{ax.lower()} {fmt(y)}°' for ax, y in vals.items())))
        if p.get('Root') and any(v != 0 for v in p['Root'].values()):
            rows.append(('root (whole body)', ', '.join(f'{ax.lower()} {fmt(x)}°' for ax, x in p['Root'].items())))
        for s, lab, unit in (('Lift','body height',' blocks'),('X','forward',' blocks'),('ScaleY','squash/stretch','×'),('Stars','stars opacity',''),('StarPhase','stars turn',' turns'),('Dust','dust','')):
            if s in p:
                rows.append((lab, fmt(p[s]) + unit))
        if not rows:
            rows.append(('all parts', 'rest (0°)'))
        ease = k.get('ease', '—')
        for i, (b, vv) in enumerate(rows):
            out.append(f"| {k['ms'] if i==0 else ''} | {k['name'] if i==0 else ''} | {b} | {vv} | {ease if i==0 else ''} |")
    return '\n'.join(out) + '\n'
from keys2 import HOUND
from keys_sp import SPROUT
from keys_bb import BRAMBLE
open('tables.md','w').write(table(HOUND,'Cinderhound keys') + '\n' + table(SPROUT,'Sproutling keys') + '\n' + table(BRAMBLE,'Brambleback keys'))
