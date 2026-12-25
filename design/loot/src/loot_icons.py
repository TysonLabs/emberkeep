"""Emberkeep loot icon pack (Epic #604). 32x32 logical pixel art, exported at 64x64 (2x nearest)."""
from PIL import Image, ImageDraw

OUT = (14, 16, 22, 255)  # dark slate outline

def hx(h, a=255):
    h = h.lstrip('#'); return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), a)

class Pix:
    def __init__(s, n=32):
        s.n = n
        s.im = Image.new('RGBA', (n, n), (0, 0, 0, 0))
        s.p = s.im.load()
    def set(s, x, y, c):
        if 0 <= x < s.n and 0 <= y < s.n:
            s.p[x, y] = c if isinstance(c, tuple) else hx(c)
    def get(s, x, y):
        if 0 <= x < s.n and 0 <= y < s.n:
            return s.p[x, y]
        return (0, 0, 0, 0)
    def rect(s, x0, y0, x1, y1, c):
        for y in range(y0, y1 + 1):
            for x in range(x0, x1 + 1):
                s.set(x, y, c)
    def rows(s, art, pal, ox=0, oy=0):
        for j, row in enumerate(art):
            for i, ch in enumerate(row):
                if ch != '.' and ch != ' ':
                    s.set(ox + i, oy + j, pal[ch])
    def poly(s, pts, c):
        m = Image.new('L', (s.n, s.n), 0)
        ImageDraw.Draw(m).polygon(pts, fill=255)
        mp = m.load()
        for y in range(s.n):
            for x in range(s.n):
                if mp[x, y]:
                    s.set(x, y, c)
    def ellipse(s, box, c):
        m = Image.new('L', (s.n, s.n), 0)
        ImageDraw.Draw(m).ellipse(box, fill=255)
        mp = m.load()
        for y in range(s.n):
            for x in range(s.n):
                if mp[x, y]:
                    s.set(x, y, c)
    def line(s, a, b, c, w=1):
        m = Image.new('L', (s.n, s.n), 0)
        ImageDraw.Draw(m).line([a, b], fill=255, width=w)
        mp = m.load()
        for y in range(s.n):
            for x in range(s.n):
                if mp[x, y]:
                    s.set(x, y, c)
    def outline(s, c=OUT, diag=False):
        src = s.im.copy().load()
        nb = [(-1, 0), (1, 0), (0, -1), (0, 1)] + ([(-1, -1), (1, 1), (-1, 1), (1, -1)] if diag else [])
        for y in range(s.n):
            for x in range(s.n):
                if src[x, y][3] == 0:
                    for dx, dy in nb:
                        xx, yy = x + dx, y + dy
                        if 0 <= xx < s.n and 0 <= yy < s.n and src[xx, yy][3] > 0:
                            s.p[x, y] = c; break
    def export(s, path, scale=2):
        s.im.resize((s.n * scale, s.n * scale), Image.NEAREST).save(path)
        return s.im.resize((s.n * scale, s.n * scale), Image.NEAREST)

# ---------- tier palettes (light, mid, dark, accent) ----------
TIERS = [
    # key, label, zone
    ('meadow_copper', 'Meadow Copper', 'Mossy Meadowlands'),
    ('crag_crystal', 'Crag Iron / Crystal', 'Goblin Crags'),
    ('bog_hide', 'Bog-Hide / Moss-Iron', 'The Bubbling Bog'),
    ('amber_gilt', 'Amber-Gilt', 'Whispering Amberwood'),
    ('ashen_obsidian', 'Ashen Obsidian', "Dragon's Mountain Keep"),
    ('heartfire_dragonscale', 'Heartfire Dragonscale', 'Heartfire Dragon Raid'),
]
PAL = {
    'meadow_copper': dict(L='#F2B27E', M='#C87A45', D='#7E4526', A='#8CCB5A', AL='#C4EC8E', AD='#4E8A32'),
    'crag_crystal':  dict(L='#D6DEE8', M='#8E9BAA', D='#525D6B', A='#6FE0F5', AL='#D4FAFF', AD='#2A9CC4'),
    'bog_hide':      dict(L='#A98A5A', M='#7A5E38', D='#4A3720', A='#6E8C4A', AL='#9DBA6A', AD='#3F5A2A'),
    'amber_gilt':    dict(L='#FFD98A', M='#E0A02E', D='#9A6414', A='#A8703A', AL='#D09A5E', AD='#6E4420'),
    'ashen_obsidian':dict(L='#6E7488', M='#3C4050', D='#1E2029', A='#9AA3B8', AL='#D0D6E4', AD='#565C70'),
    'heartfire_dragonscale': dict(L='#5A4A3A', M='#332A24', D='#1C1714', A='#F5C451', AL='#FFE9A8', AD='#B8862A'),
}

def sparkle(p, x, y, c):
    p.set(x, y, c); p.set(x - 1, y, c); p.set(x + 1, y, c); p.set(x, y - 1, c); p.set(x, y + 1, c)

# ---------- amulets ----------
def amulet(tier):
    P = PAL[tier]; p = Pix()
    # chain: two strands from top corners meeting at the bail
    chain = '#C9B27A' if tier != 'ashen_obsidian' else '#8E96A8'
    chainD = '#7E6A3E' if tier != 'ashen_obsidian' else '#565C70'
    for i in range(9):
        y = 2 + i
        xl = 6 + i; xr = 25 - i
        p.set(xl, y, chain if i % 2 == 0 else chainD)
        p.set(xr, y, chain if i % 2 == 0 else chainD)
        if i % 2 == 1:
            p.set(xl + 1, y, chainD); p.set(xr - 1, y, chainD)
    # bail
    p.rect(14, 11, 17, 13, P['D'])
    p.rect(15, 11, 16, 12, P['L'])
    if tier == 'meadow_copper':
        # round copper medallion with a moss-leaf stamp
        p.ellipse((8, 13, 23, 28), P['M'])
        p.ellipse((9, 14, 20, 24), P['L'])
        p.ellipse((10, 15, 21, 26), P['M'])
        p.poly([(16, 16), (20, 20), (16, 25), (12, 20)], P['A'])
        p.line((16, 17), (16, 24), P['AD'])
        p.set(14, 19, P['AL'])
    elif tier == 'crag_crystal':
        # iron setting holding a hanging crystal point
        p.poly([(9, 14), (22, 14), (22, 18), (9, 18)], P['M'])
        p.rect(9, 14, 22, 14, P['L'])
        p.poly([(11, 18), (20, 18), (16, 29), (15, 29)], P['A'])
        p.poly([(12, 18), (15, 18), (15, 26)], P['AL'])
        p.poly([(17, 19), (20, 18), (16, 29)], P['AD'])
    elif tier == 'bog_hide':
        # moss-iron ring with a hide-wrapped charm and moss tuft
        p.ellipse((8, 13, 23, 28), P['A'])
        p.ellipse((11, 16, 20, 25), (0, 0, 0, 0))
        p.ellipse((12, 17, 19, 24), P['M'])
        p.rect(13, 18, 15, 20, P['L'])
        p.line((12, 22), (19, 22), P['D'])
        p.set(9, 15, P['AL']); p.set(21, 26, P['AL'])
    elif tier == 'amber_gilt':
        # gilt sunburst setting with amber cabochon
        for (x, y) in [(15, 13), (16, 13), (8, 20), (8, 21), (23, 20), (23, 21), (15, 29), (16, 29), (10, 15), (21, 15), (10, 27), (21, 27)]:
            p.set(x, y, P['L'])
        p.ellipse((9, 14, 22, 28), P['D'])
        p.ellipse((10, 15, 21, 27), P['M'])
        p.ellipse((12, 17, 19, 24), '#FFC24A')
        p.ellipse((13, 18, 16, 21), '#FFF0B8')
        p.set(18, 23, '#B86E12')
    elif tier == 'ashen_obsidian':
        # dark obsidian kite pendant with cold steel edge
        p.poly([(16, 13), (24, 19), (16, 29), (8, 19)], P['A'])
        p.poly([(16, 15), (22, 19), (16, 27), (10, 19)], P['M'])
        p.poly([(16, 15), (16, 27), (10, 19)], P['D'])
        p.line((13, 18), (15, 16), P['AL'])
        p.set(18, 22, P['L'])
    elif tier == 'heartfire_dragonscale':
        # dragon-scale pendant with a glowing hearth core
        p.poly([(9, 14), (22, 14), (23, 20), (16, 29), (8, 20)], P['A'])
        p.poly([(10, 15), (21, 15), (21, 19), (16, 26), (10, 19)], P['L'])
        p.poly([(11, 16), (20, 16), (20, 19), (16, 25), (11, 19)], P['M'])
        p.ellipse((13, 17, 18, 22), P['A'])
        p.set(15, 19, P['AL']); p.set(16, 19, P['AL'])
        for x in (9, 22):
            p.set(x, 14, P['A'])
    p.outline()
    return p

# ---------- rings ----------
def ring(tier):
    P = PAL[tier]; p = Pix()
    # band: upright circle, hole in the middle, lit from upper left
    p.ellipse((6, 12, 25, 30), P['M'])
    p.ellipse((11, 17, 20, 26), (0, 0, 0, 0))
    for y in range(12, 31):
        for x in range(6, 26):
            c = p.get(x, y)
            if not c[3]:
                continue
            if x <= 12 and y <= 24 and not (x >= 10 and y >= 17 and x <= 20):
                p.set(x, y, P['L'])
            elif x >= 20 and y >= 20:
                p.set(x, y, P['D'])
    # inner rim shadow
    for (x, y) in [(15, 17), (16, 17), (12, 21), (12, 22)]:
        if p.get(x, y)[3]:
            p.set(x, y, P['D'])
    if tier == 'meadow_copper':
        # copper band with a small round moss cabochon in a copper bezel
        p.ellipse((11, 5, 20, 14), P['D'])
        p.ellipse((12, 6, 19, 13), P['M'])
        p.ellipse((13, 7, 18, 12), P['A'])
        p.set(14, 8, P['AL']); p.set(15, 8, P['AL'])
    elif tier == 'crag_crystal':
        # iron band, crystal point set upright in iron prongs
        p.poly([(12, 13), (13, 5), (16, 1), (19, 5), (20, 13)], P['A'])
        p.poly([(14, 6), (16, 3), (16, 12), (13, 12)], P['AL'])
        p.poly([(17, 5), (19, 6), (19, 12), (17, 12)], P['AD'])
        p.rect(11, 12, 20, 14, P['D'])
        p.rect(11, 12, 14, 12, P['L'])
        p.set(10, 13, P['L']); p.set(21, 13, P['L'])
    elif tier == 'bog_hide':
        # moss-iron band bound with hide cord, mossy stone on top
        for (x, y) in [(8, 24), (10, 27), (15, 29), (20, 28), (23, 25)]:
            p.set(x, y, P['L']); p.set(x + 1, y, P['D'])
        p.ellipse((11, 5, 20, 14), P['AD'])
        p.ellipse((12, 6, 19, 13), P['A'])
        p.set(14, 7, P['AL']); p.set(15, 7, P['AL']); p.set(17, 11, P['AD'])
    elif tier == 'amber_gilt':
        # gilt band with a square amber stone held by four gilt prongs
        p.rect(11, 4, 20, 13, P['D'])
        p.rect(12, 5, 19, 12, '#F2B23A')
        p.rect(13, 6, 15, 8, '#FFE9A8')
        p.rect(17, 10, 19, 12, '#C07A14')
        for (x, y) in [(11, 4), (20, 4), (11, 13), (20, 13)]:
            p.set(x, y, P['AL'])
    elif tier == 'ashen_obsidian':
        # dark band with a cut obsidian diamond and steel prongs
        p.poly([(16, 2), (22, 8), (16, 14), (10, 8)], P['A'])
        p.poly([(16, 4), (20, 8), (16, 12), (12, 8)], P['M'])
        p.poly([(16, 4), (16, 12), (12, 8)], P['D'])
        p.line((14, 7), (15, 5), P['AL'])
        p.set(18, 9, P['L'])
    elif tier == 'heartfire_dragonscale':
        # dark scale band studded with gold, dragon-eye gem
        for (x, y) in [(8, 21), (9, 25), (13, 28), (18, 28), (22, 25), (23, 21)]:
            p.set(x, y, P['A'])
        p.ellipse((11, 4, 20, 14), P['AD'])
        p.ellipse((12, 5, 19, 13), P['A'])
        p.rect(15, 6, 16, 12, '#2A1A0A')
        p.set(13, 6, P['AL'])
    p.outline()
    return p

def mat_meadow_copper():
    p = Pix(); P = PAL['meadow_copper']
    rock = dict(L='#9A8E80', M='#6E645A', D='#443E38')
    p.poly([(4, 20), (8, 12), (16, 9), (25, 12), (28, 20), (25, 27), (8, 28)], rock['M'])
    p.poly([(8, 13), (16, 10), (24, 13), (20, 17), (11, 17)], rock['L'])
    p.poly([(5, 22), (10, 27), (25, 27), (28, 21), (22, 24), (10, 24)], rock['D'])
    # copper veins / nuggets
    for (x, y) in [(11, 18), (12, 18), (12, 19), (13, 19), (18, 16), (19, 16), (19, 17), (20, 17), (20, 18), (15, 22), (16, 22), (16, 23), (22, 21), (23, 21)]:
        p.set(x, y, P['M'])
    p.set(11, 18, P['L']); p.set(18, 16, P['L']); p.set(15, 22, P['L'])
    # moss flecks
    p.set(7, 17, P['A']); p.set(8, 17, P['AL']); p.set(25, 16, P['A']); p.set(9, 25, P['A'])
    p.outline(); return p

def mat_crag_crystal():
    p = Pix(); P = PAL['crag_crystal']
    rock = dict(L='#8E97A4', M='#5E6774', D='#3A414C')
    p.poly([(5, 24), (9, 21), (23, 21), (28, 24), (26, 28), (7, 28)], rock['M'])
    p.rect(8, 22, 22, 22, rock['L'])
    # big shard
    p.poly([(15, 2), (20, 8), (20, 22), (11, 22), (11, 8)], P['A'])
    p.poly([(15, 3), (15, 21), (12, 21), (12, 8)], P['AL'])
    p.poly([(17, 6), (19, 8), (19, 21), (17, 21)], P['AD'])
    # side shards
    p.poly([(6, 12), (10, 15), (10, 23), (5, 23), (4, 16)], P['AD'])
    p.poly([(6, 13), (7, 16), (6, 22), (5, 22)], P['A'])
    p.poly([(23, 11), (27, 14), (27, 23), (22, 23), (22, 15)], P['A'])
    p.poly([(25, 14), (26, 15), (26, 22), (25, 22)], P['AL'])
    p.outline(); return p

def mat_bog_hide():
    p = Pix(); P = PAL['bog_hide']
    # stretched hide with four leg flaps and a wavy edge
    p.poly([(3, 7), (8, 9), (12, 6), (19, 6), (23, 9), (28, 7), (27, 12), (29, 16), (26, 19),
            (28, 24), (23, 23), (20, 27), (16, 25), (11, 27), (8, 23), (3, 24), (5, 19), (2, 15), (5, 11)], P['M'])
    p.poly([(6, 10), (11, 8), (13, 11), (9, 14), (5, 13)], P['L'])
    p.poly([(19, 8), (23, 10), (25, 9), (25, 12), (20, 12)], P['L'])
    p.poly([(5, 20), (9, 22), (11, 25), (8, 23), (4, 23)], P['D'])
    p.poly([(22, 20), (26, 22), (23, 22), (20, 25)], P['D'])
    # stitching holes along the edge
    for (x, y) in [(8, 11), (15, 8), (23, 11), (26, 16), (23, 21), (16, 24), (8, 21), (5, 16)]:
        p.set(x, y, P['D'])
    # moss-iron plate riveted in the middle
    p.rect(12, 13, 21, 21, P['AD'])
    p.rect(13, 14, 20, 20, P['A'])
    p.rect(13, 14, 16, 15, P['AL'])
    for (x, y) in [(13, 14), (20, 14), (13, 20), (20, 20)]:
        p.set(x, y, '#D6DEC0')
    p.line((16, 16), (18, 18), P['AD'])
    # moss tufts
    p.set(9, 17, P['AL']); p.set(10, 18, P['A']); p.set(8, 18, P['A'])
    p.outline(); return p

def mat_amber_sap():
    p = Pix(); P = PAL['amber_gilt']
    # lantern-wood bark chunk
    p.rect(5, 18, 26, 28, P['AD'])
    p.rect(6, 19, 25, 20, P['A'])
    for x in (9, 14, 20, 24):
        p.line((x, 21), (x, 27), P['D'])
    # amber sap drop
    p.poly([(16, 3), (22, 12), (24, 17), (21, 22), (11, 22), (8, 17), (10, 12)], '#E89A22')
    p.poly([(16, 4), (12, 12), (10, 17), (12, 21), (15, 21), (14, 12)], '#FFC85A')
    p.ellipse((12, 9, 15, 13), '#FFF2C0')
    p.poly([(19, 14), (22, 17), (20, 21), (18, 21)], '#B86A10')
    # drip on bark
    p.rect(15, 22, 17, 24, '#E89A22')
    p.outline(); return p

def mat_ashen_ingot():
    p = Pix(); P = PAL['ashen_obsidian']
    # isometric ingot
    p.poly([(6, 14), (12, 9), (27, 9), (21, 14)], P['L'])     # top
    p.poly([(6, 14), (21, 14), (21, 23), (6, 23)], P['M'])     # front
    p.poly([(21, 14), (27, 9), (27, 18), (21, 23)], P['D'])    # side
    p.line((8, 13), (13, 10), P['AL'])
    p.line((7, 16), (7, 21), P['A'])
    # glassy fracture glints
    p.line((11, 17), (14, 20), P['A']); p.set(16, 18, P['AL']); p.set(17, 19, P['A'])
    p.set(24, 13, P['A'])
    # ash flecks
    p.set(10, 21, '#8A8F9E')
    p.outline(); return p

def mat_dragon_scale():
    p = Pix(); P = PAL['heartfire_dragonscale']
    # large scale: rounded top, pointed bottom
    p.poly([(16, 2), (25, 6), (28, 14), (25, 22), (16, 30), (7, 22), (4, 14), (7, 6)], P['D'])
    p.poly([(16, 4), (24, 7), (26, 14), (23, 21), (16, 27), (9, 21), (6, 14), (8, 7)], P['M'])
    p.poly([(16, 4), (9, 7), (7, 14), (10, 20), (16, 25)], P['L'])
    p.poly([(16, 6), (11, 9), (9, 14), (12, 19), (16, 23)], P['M'])
    # gold rim
    for (x, y) in [(16, 2), (25, 6), (28, 14), (7, 6), (4, 14)]:
        pass
    p.line((16, 3), (24, 6), P['A']); p.line((16, 3), (8, 6), P['A'])
    p.line((26, 9), (27, 14), P['AD']); p.line((5, 9), (5, 14), P['AD'])
    # ridges
    p.line((16, 8), (16, 26), P['D'])
    p.line((12, 10), (13, 20), P['D']); p.line((20, 10), (19, 20), P['D'])
    # hearth glow at the heart
    p.ellipse((13, 14, 19, 20), P['AD'])
    p.ellipse((14, 15, 18, 19), P['A'])
    p.set(15, 16, P['AL']); p.set(16, 16, P['AL'])
    p.outline(); return p

# ---------- utility ----------
def salvage_hammer():
    p = Pix()
    wood = dict(L='#C8956A', M='#9A6840', D='#64401F')
    steel = dict(L='#D6DEE8', M='#8E9BAA', D='#525D6B')
    # handle diagonal from bottom-left to top-right
    p.line((7, 27), (19, 12), wood['M'], 4)
    p.line((6, 26), (18, 11), wood['L'], 1)
    p.rect(5, 26, 8, 29, wood['D'])
    # hammer head across the top
    p.poly([(13, 6), (27, 3), (29, 9), (28, 13), (15, 14), (12, 10)], steel['M'])
    p.poly([(14, 6), (27, 4), (28, 7), (15, 9)], steel['L'])
    p.poly([(15, 12), (28, 11), (28, 13), (15, 14)], steel['D'])
    # claw notch on right side
    p.poly([(27, 3), (30, 5), (28, 8)], (0, 0, 0, 0))
    # copper band where head meets handle
    p.line((15, 11), (19, 14), '#C87A45', 2)
    p.outline(); return p

def armor_stand():
    p = Pix()
    wood = dict(L='#C8956A', M='#8E5E38', D='#5A3A20')
    cloth = dict(L='#5E6678', M='#414859', D='#2A2F3C')
    gold = '#C8A45A'
    # base: cross feet
    p.rect(6, 28, 25, 29, wood['M'])
    p.rect(6, 28, 25, 28, wood['L'])
    p.rect(13, 27, 18, 30, wood['D'])
    # post
    p.rect(14, 19, 17, 28, wood['M'])
    p.rect(14, 19, 14, 28, wood['L'])
    p.rect(17, 19, 17, 28, wood['D'])
    # torso form
    p.poly([(9, 9), (22, 9), (21, 15), (19, 20), (12, 20), (10, 15)], cloth['M'])
    p.poly([(10, 10), (14, 10), (13, 18), (11, 15)], cloth['L'])
    p.poly([(18, 10), (21, 10), (20, 15), (19, 19), (18, 19)], cloth['D'])
    # shoulders / arm pegs
    p.rect(5, 9, 26, 11, wood['M'])
    p.rect(5, 9, 26, 9, wood['L'])
    p.rect(5, 11, 26, 11, wood['D'])
    p.rect(4, 8, 5, 12, wood['D']); p.rect(26, 8, 27, 12, wood['D'])
    # neck + head knob
    p.rect(14, 6, 17, 9, wood['M'])
    p.ellipse((12, 1, 19, 7), wood['M'])
    p.set(14, 2, wood['L']); p.set(15, 2, wood['L']); p.set(14, 3, wood['L'])
    # gold belt line on the torso
    p.line((11, 16), (20, 16), gold)
    p.outline(); return p

RARITY = [
    ('common', 'Common', '#E6EAF2'),
    ('uncommon', 'Uncommon', '#3CD070'),
    ('rare', 'Rare', '#4BA3FF'),
    ('epic', 'Epic', '#A56BFF'),
    ('legendary', 'Legendary', '#F5C451'),
]

def _shade(c, f):
    return tuple(max(0, min(255, int(v * f))) for v in c[:3]) + (255,)

def rarity_badge(key):
    col = hx(dict((k, c) for k, _, c in RARITY)[key])
    L = _shade(col, 1.25); D = _shade(col, 0.62)
    p = Pix()
    if key == 'common':      # circle
        p.ellipse((7, 7, 24, 24), col); p.ellipse((10, 9, 17, 15), L)
    elif key == 'uncommon':  # rounded shield
        p.poly([(7, 6), (24, 6), (24, 17), (16, 26), (7, 17)], col)
        p.poly([(9, 8), (15, 8), (15, 16), (9, 16)], L)
    elif key == 'rare':      # diamond
        p.poly([(16, 3), (28, 16), (16, 29), (4, 16)], col)
        p.poly([(16, 6), (16, 16), (8, 16)], L)
        p.poly([(16, 16), (25, 16), (16, 26)], D)
    elif key == 'epic':      # hexagon
        p.poly([(16, 3), (27, 9), (27, 22), (16, 28), (5, 22), (5, 9)], D)
        p.poly([(16, 5), (25, 10), (25, 21), (16, 26), (7, 21), (7, 10)], col)
        p.poly([(16, 6), (9, 10), (9, 15), (16, 12)], L)
    elif key == 'legendary': # star
        import math
        pts = []
        for i in range(10):
            r = 14 if i % 2 == 0 else 6
            a = -math.pi / 2 + i * math.pi / 5
            pts.append((16 + r * math.cos(a), 16.5 + r * math.sin(a)))
        p.poly(pts, col)
        p.poly([(16, 4), (16, 16), (10, 14)], L)
    p.outline()
    return p

# ---------- gear icons used inside the UI mockups ----------
def shield(tier):
    P = PAL[tier]; p = Pix()
    if tier == 'heartfire_dragonscale':
        # kite shield of overlapping dragon scales with a gold rim and hearth core
        p.poly([(5, 4), (26, 4), (26, 16), (16, 29), (5, 16)], P['A'])
        p.poly([(7, 6), (24, 6), (24, 16), (16, 26), (7, 16)], P['M'])
        # scale rows
        for ry, xs in [(8, (9, 13, 17, 21)), (12, (11, 15, 19)), (16, (13, 17)), (20, (15,))]:
            for x in xs:
                p.ellipse((x - 2, ry - 2, x + 2, ry + 2), P['L'])
                p.ellipse((x - 1, ry - 1, x + 1, ry + 1), P['M'])
        p.ellipse((13, 10, 18, 15), P['AD'])
        p.ellipse((14, 11, 17, 14), P['A'])
        p.set(15, 12, P['AL'])
    else:
        # ashen obsidian heater shield with steel cross bands
        p.poly([(5, 4), (26, 4), (26, 15), (16, 29), (5, 15)], P['A'])
        p.poly([(7, 6), (24, 6), (24, 15), (16, 26), (7, 15)], P['M'])
        p.poly([(8, 7), (15, 7), (15, 24), (8, 15)], P['D'])
        p.rect(7, 11, 24, 12, P['A'])
        p.rect(15, 6, 16, 24, P['A'])
        p.line((9, 8), (12, 8), P['AL'])
        p.set(20, 8, P['L'])
    p.outline(); return p

def gear_icon(kind, tier):
    """Simple slot icons for the paperdoll: helm, chest, legs, boots, gloves, cape, sword."""
    P = PAL[tier]; p = Pix()
    if kind == 'helm':
        p.poly([(8, 16), (8, 10), (11, 6), (20, 6), (23, 10), (23, 16), (23, 24), (19, 24), (19, 18), (12, 18), (12, 24), (8, 24)], P['M'])
        p.poly([(10, 9), (12, 7), (19, 7), (15, 10), (10, 12)], P['L'])
        p.rect(12, 15, 19, 16, P['D'])
        p.rect(8, 17, 23, 17, P['A'])
        p.rect(15, 2, 16, 6, P['A'])
    elif kind == 'chest':
        p.poly([(6, 8), (12, 6), (19, 6), (25, 8), (26, 13), (22, 14), (22, 26), (9, 26), (9, 14), (5, 13)], P['M'])
        p.poly([(12, 7), (15, 7), (12, 12), (9, 11)], P['L'])
        p.rect(9, 19, 22, 20, P['A'])
        p.line((15, 8), (15, 18), P['D']); p.line((16, 8), (16, 18), P['L'])
        p.rect(6, 8, 9, 10, P['A']); p.rect(22, 8, 25, 10, P['A'])
    elif kind == 'legs':
        p.poly([(9, 5), (22, 5), (23, 27), (17, 27), (16, 14), (14, 27), (8, 27)], P['M'])
        p.rect(9, 5, 22, 7, P['A'])
        p.line((11, 9), (10, 25), P['L'])
        p.line((20, 9), (21, 25), P['D'])
    elif kind == 'boots':
        # left boot
        p.rect(5, 6, 13, 21, P['M'])
        p.poly([(5, 20), (13, 20), (17, 23), (17, 27), (4, 27), (4, 22)], P['M'])
        p.rect(5, 6, 13, 8, P['A'])
        p.line((6, 10), (6, 19), P['L'])
        p.rect(4, 26, 17, 27, P['D'])
        # right boot, set back
        p.rect(18, 9, 25, 21, P['D'])
        p.poly([(18, 20), (25, 20), (29, 23), (29, 27), (18, 27)], P['D'])
        p.rect(18, 9, 25, 11, P['A'])
        p.rect(18, 26, 29, 27, '#15171D')
        p.line((19, 13), (19, 19), P['M'])
    elif kind == 'gloves':
        p.poly([(9, 12), (9, 6), (12, 6), (12, 11), (13, 4), (16, 4), (16, 11), (17, 5), (20, 5), (20, 12), (22, 9), (24, 10), (23, 17), (22, 26), (10, 26), (9, 18), (6, 15), (7, 13)], P['M'])
        p.rect(10, 21, 22, 24, P['A'])
        p.line((11, 13), (11, 19), P['L'])
    elif kind == 'cape':
        p.poly([(12, 4), (19, 4), (21, 7), (25, 25), (21, 27), (16, 25), (11, 27), (6, 25), (10, 7)], P['M'])
        p.poly([(12, 6), (15, 6), (12, 25), (8, 25)], P['L'])
        p.poly([(18, 7), (20, 7), (23, 25), (21, 26), (17, 24)], P['D'])
        p.rect(10, 3, 21, 6, P['A'])
        p.rect(14, 4, 17, 5, P['AL'])
    elif kind == 'sword':
        p.poly([(22, 3), (26, 3), (26, 7), (13, 20), (10, 17)], '#D6DEE8')
        p.poly([(23, 4), (25, 4), (12, 18), (11, 17)], '#F4F7FB')
        p.line((24, 6), (13, 18), P['A'])
        p.line((7, 15), (15, 23), P['A'], 2)
        p.line((6, 21), (10, 25), '#7A5230', 3)
        p.rect(4, 25, 7, 28, P['A'])
    p.outline(); return p

ALL = {}
for key, label, zone in TIERS:
    ALL[f'amulet_{key}'] = (amulet(key), f'{label} Amulet', 'Amulet')
    ALL[f'ring_{key}'] = (ring(key), f'{label} Ring', 'Ring')
MATS = [
    ('material_meadow_copper_ore', mat_meadow_copper, 'Meadow Copper Ore', 'Mossy Meadowlands'),
    ('material_crag_crystal_shard', mat_crag_crystal, 'Crag Crystal Shard', 'Goblin Crags'),
    ('material_bog_hide_moss_iron', mat_bog_hide, 'Bog-Hide & Moss-Iron', 'The Bubbling Bog'),
    ('material_amber_sap', mat_amber_sap, 'Amber Sap', 'Whispering Amberwood'),
    ('material_ashen_obsidian_ingot', mat_ashen_ingot, 'Ashen Obsidian Ingot', "Dragon's Mountain Keep"),
    ('material_heartfire_dragon_scale', mat_dragon_scale, 'Heartfire Dragon Scale', 'Heartfire Dragon Raid'),
]
for k, fn, label, zone in MATS:
    ALL[k] = (fn(), label, zone)
ALL['utility_salvage_hammer'] = (salvage_hammer(), 'Salvage Hammer', 'Salvage')
ALL['utility_armor_stand'] = (armor_stand(), 'Armor Stand Display', 'Display')
for k, label, col in RARITY:
    ALL[f'rarity_badge_{k}'] = (rarity_badge(k), f'{label} Badge', 'Rarity')

if __name__ == '__main__':
    import os
    d = '/workspace/ek-vfx-design/design/icons/loot'
    os.makedirs(d, exist_ok=True)
    for k, (p, _, _) in ALL.items():
        p.export(os.path.join(d, k + '_64.png'))
    for t in ('ashen_obsidian', 'heartfire_dragonscale'):
        shield(t).export(os.path.join(d, f'shield_{t}_64.png'))
    for g in ('helm', 'chest', 'legs', 'boots', 'gloves', 'cape', 'sword'):
        gear_icon(g, 'ashen_obsidian').export(os.path.join(d, f'_ui_{g}_ashen_obsidian_64.png'))
    print(len(ALL), 'icons')
