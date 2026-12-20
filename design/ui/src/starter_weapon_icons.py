#!/usr/bin/env python3
"""Emberkeep starter-weapon Fighting Bar skill icons (48x48 RGBA pixel art).

Draws the 6 missing icons for Bow, Fire Staff and Ember Censer in the same
style as design/ui/icons/swing_48.png and shield_slam_48.png:
solid shapes, a dark #14110F outline around every silhouette, flat 2-3 step
shading, warm gold / cream / wood / steel / sky blue. No danger orange or red.

Usage (from the repo root):  python3 design/ui/src/starter_weapon_icons.py
Writes design/ui/icons/<name>_48.png plus transparent 4x / 8x nearest-neighbour
previews (<name>_48_4x.png, <name>_48_8x.png), matching swing_48.png, and the
review sheet design/ui/review/starter-weapon-icons-review.png.
"""
import math, os, sys
from PIL import Image, ImageDraw, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
UI = os.path.dirname(HERE)                      # design/ui
ICONS = os.path.join(UI, 'icons')
REVIEW = os.path.join(UI, 'review')
REF = ICONS
HUD = '/workspace/ek-season1-review/auto/01-fight-hud.png'
FONT_B = '/usr/share/fonts/truetype/sand-box/google/Barlow Semi Condensed/BarlowSemiCondensed-SemiBold.ttf'
FONT_R = '/usr/share/fonts/truetype/sand-box/google/Barlow Semi Condensed/BarlowSemiCondensed-Regular.ttf'

def C(h):
    h = h.lstrip('#'); return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), 255)

OUT    = C('#14110F')
GOLD_D = C('#A8782A'); GOLD = C('#D9A441'); GOLD_L = C('#F6D98A')
CREAM  = C('#FFF4DC'); WHITE = C('#FFFDF5')
WOOD_D = C('#5C381F'); WOOD = C('#7A4E2E'); WOOD_L = C('#A06C42')
STEEL_D = C('#6C737C'); STEEL_M = C('#8E949C'); STEEL = C('#C9CDD3'); STEEL_L = C('#EEF1F4')
SKY_D  = C('#2B7BB9'); SKY = C('#58C4FF'); SKY_L = C('#AEE4FF')

N = 48
SS = 8  # supersampling for shape masks

# ---------------------------------------------------------------- helpers
def blank():
    return Image.new('L', (N * SS, N * SS), 0)

def S(p):
    return (p[0] * SS, p[1] * SS)

def m_poly(pts):
    m = blank(); ImageDraw.Draw(m).polygon([S(p) for p in pts], fill=255); return m

def m_ellipse(cx, cy, rx, ry):
    m = blank(); ImageDraw.Draw(m).ellipse([S((cx - rx, cy - ry)), S((cx + rx, cy + ry))], fill=255); return m

def m_line(pts, w):
    """thick polyline with round caps"""
    m = blank(); d = ImageDraw.Draw(m)
    d.line([S(p) for p in pts], fill=255, width=int(round(w * SS)), joint='curve')
    for p in (pts[0], pts[-1]):
        d.ellipse([S((p[0] - w / 2, p[1] - w / 2)), S((p[0] + w / 2, p[1] + w / 2))], fill=255)
    return m

def bez(p0, p1, p2, n=60):
    out = []
    for i in range(n + 1):
        t = i / n
        out.append(((1 - t) ** 2 * p0[0] + 2 * (1 - t) * t * p1[0] + t * t * p2[0],
                    (1 - t) ** 2 * p0[1] + 2 * (1 - t) * t * p1[1] + t * t * p2[1]))
    return out

def m_band(points, w0, w1):
    """ribbon along a polyline, width going from w0 to w1"""
    L = [0.0]
    for a, b in zip(points, points[1:]):
        L.append(L[-1] + math.hypot(b[0] - a[0], b[1] - a[1]))
    left, right = [], []
    n = len(points)
    for i, p in enumerate(points):
        a = points[max(i - 1, 0)]; b = points[min(i + 1, n - 1)]
        dx, dy = b[0] - a[0], b[1] - a[1]; l = math.hypot(dx, dy) or 1
        nx, ny = -dy / l, dx / l
        w = w0 + (w1 - w0) * (L[i] / (L[-1] or 1))
        left.append((p[0] + nx * w / 2, p[1] + ny * w / 2))
        right.append((p[0] - nx * w / 2, p[1] - ny * w / 2))
    return m_poly(left + right[::-1])

def m_union(*ms):
    out = blank()
    for m in ms:
        out = Image.fromarray(__import__('numpy').maximum(__import__('numpy').asarray(out), __import__('numpy').asarray(m)))
    return out

def m_sub(a, b):
    import numpy as np
    return Image.fromarray(np.where(np.asarray(b) > 127, 0, np.asarray(a)).astype('uint8'))

def m_and(a, b):
    import numpy as np
    return Image.fromarray(np.minimum(np.asarray(a), np.asarray(b)).astype('uint8'))

def halfplane(px, py, nx, ny):
    """mask of points with (p - (px,py)) . (nx,ny) >= 0"""
    import numpy as np
    ys, xs = np.mgrid[0:N * SS, 0:N * SS]
    x = (xs + 0.5) / SS; y = (ys + 0.5) / SS
    return Image.fromarray((((x - px) * nx + (y - py) * ny) >= 0).astype('uint8') * 255)

def pixels(m, thr=0.5):
    import numpy as np
    a = np.asarray(m, dtype=float).reshape(N, SS, N, SS).mean(axis=(1, 3)) / 255.0
    return a >= thr

class Layer:
    """a coloured shape; remembers its silhouette so it can be outlined"""
    def __init__(self, mask):
        self.mask = pixels(mask)
        self.col = [[None] * N for _ in range(N)]
        for y in range(N):
            for x in range(N):
                if self.mask[y][x]:
                    self.col[y][x] = None
        self.base = None

    def fill(self, c):
        for y in range(N):
            for x in range(N):
                if self.mask[y][x]:
                    self.col[y][x] = c
        return self

    def paint(self, mask, c, thr=0.5):
        pm = pixels(mask, thr)
        for y in range(N):
            for x in range(N):
                if self.mask[y][x] and pm[y][x]:
                    self.col[y][x] = c
        return self

    def px(self, pts, c):
        for (x, y) in pts:
            if 0 <= x < N and 0 <= y < N and self.mask[y][x]:
                self.col[y][x] = c
        return self

def compose(layers, outline=True, ow=1):
    """layers bottom -> top; each layer gets an outline ring where it covers
    something that is not itself (so overlapping parts stay separated)."""
    import numpy as np
    img = np.zeros((N, N, 4), dtype='uint8')
    cover = np.zeros((N, N), dtype=bool)   # pixels belonging to any drawn layer so far
    owner = []
    for lay in layers:
        m = lay.mask
        if outline:
            # ring: pixels within ow (8-neighbourhood) of the layer but not in it
            ring = np.zeros_like(m)
            src = m.copy()
            for _ in range(ow):
                d = np.zeros_like(src)
                for dy in (-1, 0, 1):
                    for dx in (-1, 0, 1):
                        sh = np.zeros_like(src)
                        ys0, ys1 = max(dy, 0), N + min(dy, 0)
                        xs0, xs1 = max(dx, 0), N + min(dx, 0)
                        sh[ys0:ys1, xs0:xs1] = src[ys0 - dy:ys1 - dy, xs0 - dx:xs1 - dx]
                        d |= sh
                ring |= d & ~m
                src = src | ring
            # don't let the ring spill off the canvas via roll wrap
            ring[0, :] &= True
            for y in range(N):
                for x in range(N):
                    if ring[y, x]:
                        img[y, x] = OUT
        for y in range(N):
            for x in range(N):
                if m[y][x] and lay.col[y][x] is not None:
                    img[y, x] = lay.col[y][x]
    return Image.fromarray(img, 'RGBA')

def frame(u_deg):
    a = math.radians(u_deg)
    u = (math.cos(a), math.sin(a))
    n = (-u[1], u[0])
    return u, n

def P(o, u, n, t, s):
    return (o[0] + t * u[0] + s * n[0], o[1] + t * u[1] + s * n[1])

# ---------------------------------------------------------------- parts
def arrow_masks(tail, tip, w=2.4, head_len=7.0, head_w=6.0, fletch_len=5.5, fletch_w=5.6):
    """returns dict of masks: shaft, head, fletch. tail/tip are (x,y); tip is the point."""
    dx, dy = tip[0] - tail[0], tip[1] - tail[1]
    L = math.hypot(dx, dy); u = (dx / L, dy / L); n = (-u[1], u[0])
    def Q(t, s):  # t measured from tip backwards
        return (tip[0] - t * u[0] + s * n[0], tip[1] - t * u[1] + s * n[1])
    head = m_poly([Q(0, 0), Q(head_len * 0.8, head_w / 2), Q(head_len, head_w / 2 - 0.6),
                   Q(head_len, -head_w / 2 + 0.6), Q(head_len * 0.8, -head_w / 2)])
    shaft = m_poly([Q(head_len - 0.5, w / 2), Q(L, w / 2), Q(L, -w / 2), Q(head_len - 0.5, -w / 2)])
    fl = m_poly([Q(L - fletch_len, w / 2 - 0.2), Q(L - 1.2, fletch_w / 2), Q(L + 1.0, fletch_w / 2),
                 Q(L - 1.0, 0), Q(L + 1.0, -fletch_w / 2), Q(L - 1.2, -fletch_w / 2),
                 Q(L - fletch_len, -w / 2 + 0.2)])
    return dict(head=head, shaft=shaft, fletch=fl, u=u, n=n, Q=Q, L=L)

def arrow_layers(tail, tip, fletch_col=CREAM, **kw):
    a = arrow_masks(tail, tip, **kw)
    u, n = a['u'], a['n']
    # light comes from the upper-left side of the arrow
    side = 1 if (n[0] * -0.7 + n[1] * -0.7) > 0 else -1
    shaft = Layer(a['shaft']).fill(WOOD)
    shaft.paint(halfplane(tail[0], tail[1], n[0] * side, n[1] * side), WOOD_L)
    shaft.paint(halfplane(tail[0] + n[0] * 0.6 * -side, tail[1] + n[1] * 0.6 * -side, -n[0] * side, -n[1] * side), WOOD_D)
    head = Layer(a['head']).fill(STEEL)
    head.paint(halfplane(tip[0], tip[1], n[0] * side, n[1] * side), STEEL_L)
    head.paint(halfplane(tip[0] - n[0] * 1.2 * side, tip[1] - n[1] * 1.2 * side, -n[0] * side, -n[1] * side), STEEL_M)
    fl = Layer(a['fletch']).fill(fletch_col)
    if fletch_col == CREAM:
        fl.paint(halfplane(tail[0], tail[1], -n[0] * side, -n[1] * side), GOLD_L)
    return [fl, shaft, head], a

def sparkle(cx, cy, r=2.2, w=1.0):
    """4-point pixel sparkle (plus shape with a bright centre)"""
    pts = []
    ri = int(round(r))
    for k in range(-ri, ri + 1):
        pts.append((int(round(cx)) + k, int(round(cy))))
        pts.append((int(round(cx)), int(round(cy)) + k))
    return pts

def spark_layer(centers, r=2):
    ms = []
    for (cx, cy) in centers:
        m = blank(); d = ImageDraw.Draw(m)
        x, y = int(round(cx)), int(round(cy))
        d.rectangle([S((x - r, y)), S((x + r + 1, y + 1))], fill=255)
        d.rectangle([S((x, y - r)), S((x + 1, y + r + 1))], fill=255)
        ms.append(m)
    lay = Layer(m_union(*ms)).fill(GOLD_L)
    for (cx, cy) in centers:
        lay.px([(int(round(cx)), int(round(cy)))], WHITE)
    return lay


# ---------------------------------------------------------------- icons
def arrow_icon():
    """Bow LMB: wooden bow drawn back, cream string, steel-tipped arrow aimed up-right."""
    u, n = frame(-45)                  # u = shooting direction (up-right)
    grip = (22.5, 26.5)
    def G(t, s):
        return P(grip, u, n, t, s)
    tipA = G(-5.5, -18.5)
    tipB = G(-5.5, 18.5)
    ctrl = G(10.0, 0.0)                 # belly of the bow bulges toward the target
    pts = bez(tipA, ctrl, tipB, 90)
    # limb thickness: thick at the grip, slim at the tips
    left, right = [], []
    m = len(pts)
    for i, p in enumerate(pts):
        a_ = pts[max(i - 1, 0)]; b_ = pts[min(i + 1, m - 1)]
        dx, dy = b_[0] - a_[0], b_[1] - a_[1]; l = math.hypot(dx, dy) or 1
        nx, ny = -dy / l, dx / l
        t = abs(i / (m - 1) - 0.5) * 2
        w = 4.4 - 2.0 * t ** 1.4
        left.append((p[0] + nx * w / 2, p[1] + ny * w / 2))
        right.append((p[0] - nx * w / 2, p[1] - ny * w / 2))
    bow = Layer(m_poly(left + right[::-1])).fill(WOOD)
    bow.paint(m_band([G(1.3, s / 10) for s in range(-200, 201)], 40, 40), WOOD_L)   # lit outer belly
    bow.paint(m_band([G(-1.5, s / 10) for s in range(-200, 201)], 40, 40), WOOD_D)  # shaded inner side
    # re-limit shading to the bow: m_band covers a big area, but paint() only touches bow pixels
    tips = Layer(m_union(m_ellipse(tipA[0], tipA[1], 2.6, 2.6), m_ellipse(tipB[0], tipB[1], 2.6, 2.6))).fill(GOLD)
    tips.px([(int(tipA[0]), int(tipA[1])), (int(tipB[0]) - 1, int(tipB[1]))], GOLD_L)
    gp = G(0.6, 0)
    gripL = Layer(m_ellipse(gp[0], gp[1], 3.3, 3.3)).fill(WOOD_D)
    gripL.px([(int(gp[0]) - 1, int(gp[1]) - 1), (int(gp[0]), int(gp[1]) - 1)], WOOD)
    nock = G(-13.0, 0.0)
    string = Layer(m_union(m_line([tipA, nock], 1.25), m_line([nock, tipB], 1.25))).fill(CREAM)
    tip = G(24.0, 0.0)
    al, _ = arrow_layers(nock, tip, fletch_col=GOLD_L, w=2.6, head_len=8.0, head_w=7.2, fletch_len=5.5, fletch_w=6.2)
    sp = spark_layer([(G(20.0, -9.0))], r=1)
    return compose([bow, tips, gripL, string] + al + [sp])


def ground_ring(cx, cy, rx, ry, w=3.0):
    outer = m_ellipse(cx, cy, rx, ry)
    inner = m_ellipse(cx, cy, rx - w, ry - w * 0.62)
    return m_sub(outer, inner), outer

def rain_icon():
    """Bow 1: three arrows showering down into a warm gold ground ring."""
    ring_m, outer = ground_ring(24.0, 37.5, 19.5, 7.2, 3.0)
    ring = Layer(ring_m).fill(GOLD)
    ring.paint(halfplane(0, 37.5, 0, -1), GOLD_L)      # far rim lit
    ring.paint(halfplane(0, 39.6, 0, 1), GOLD_D)       # near rim shaded
    glow = Layer(m_ellipse(24.0, 37.6, 16.0, 4.4)).fill(WOOD_D)
    glow.paint(m_ellipse(24.0, 37.4, 11.0, 2.8), GOLD_D)
    arrows = []
    for (tx, ty) in [(10.5, 36.5), (20.5, 38.5), (29.5, 36.5)]:
        tail = (tx + 12.5, ty - 28.0)
        al, _ = arrow_layers((tail[0], tail[1]), (tx, ty), fletch_col=CREAM, w=2.2,
                             head_len=6.6, head_w=6.6, fletch_len=7.5, fletch_w=8.0)
        arrows += al
    sp = spark_layer([(5.5, 31.0), (41.0, 30.5)], r=1)
    return compose([glow, ring] + arrows + [sp])


def flame_mask(base, tip, w, curl=0.0):
    """teardrop flame: round base at `base`, point at `tip`, optionally curling"""
    dx, dy = tip[0] - base[0], tip[1] - base[1]
    L = math.hypot(dx, dy); u = (dx / L, dy / L); n = (-u[1], u[0])
    def Q(t, s):
        return (base[0] + t * u[0] + s * n[0], base[1] + t * u[1] + s * n[1])
    left = bez(Q(0, -w / 2), Q(L * 0.45, -w / 2 - 0.3), Q(L, curl), 30)
    right = bez(Q(L, curl), Q(L * 0.55, w / 2 + 0.6), Q(0, w / 2), 30)
    back = bez(Q(0, w / 2), Q(-w * 0.55, 0), Q(0, -w / 2), 20)
    return m_poly(left + right + back)

def flame_poly(base, tip, w, curl=0.0, bulge=0.25):
    """pointed flame tongue as an explicit polygon (safe for short, wide flames)"""
    dx, dy = tip[0] - base[0], tip[1] - base[1]
    L = math.hypot(dx, dy); u = (dx / L, dy / L); n = (-u[1], u[0])
    def Q(t, s):
        return (base[0] + t * u[0] + s * n[0], base[1] + t * u[1] + s * n[1])
    return m_poly([Q(-w * 0.25, 0), Q(-w * 0.1, -w * 0.42), Q(L * bulge, -w * 0.5),
                   Q(L * 0.62, -w * 0.34 + curl * 0.5), Q(L, curl),
                   Q(L * 0.62, w * 0.36 + curl * 0.5), Q(L * bulge, w * 0.5),
                   Q(-w * 0.1, w * 0.42)])

def fire_bolt_icon():
    """Fire Staff LMB: cream-cored golden fire bolt streaking up-right, flame tail licking behind."""
    u, n = frame(-40)
    o = (27.0, 22.0)
    def G(t, s):
        return P(o, u, n, t, s)
    body = flame_poly(G(-2.0, 0), G(21.0, 0), 15.0)
    tail = m_poly([G(0, -6.0), G(-7, -7.5), G(-13.5, -10.5), G(-10.5, -4.5), G(-16.5, -3.0),
                   G(-11.0, 0.0), G(-15.5, 3.5), G(-9.0, 4.5), G(-11.5, 9.0), G(-5.0, 6.5), G(0, 6.0)])
    outer = m_union(body, tail)
    fire = Layer(outer).fill(GOLD)
    fire.paint(m_sub(outer, halfplane(*G(0, 3.2), -n[0], -n[1])), GOLD_D)
    fire.paint(m_union(flame_poly(G(-1.0, -0.4), G(16.0, 0), 9.4),
                       m_poly([G(0, -3.4), G(-6, -3.6), G(-9.5, -4.6), G(-7, -1.0), G(-9.5, 1.4), G(-4, 2.6), G(0, 3.2)])), GOLD_L)
    fire.paint(flame_poly(G(0.0, -0.4), G(11.5, 0), 5.6), CREAM)
    fire.paint(flame_poly(G(1.0, -0.4), G(8.0, 0), 3.0), WHITE)
    motes = spark_layer([G(-19.0, -8.0)], r=1)
    dot1 = Layer(m_ellipse(*G(-21.0, -1.5), 1.5, 1.5)).fill(GOLD_L)
    dot2 = Layer(m_ellipse(*G(-16.5, 6.0), 1.3, 1.3)).fill(CREAM)
    return compose([fire, motes, dot1, dot2])

def flame_tongue(base, tip, w, bend=0.0, n=40):
    """smooth curved flame tongue: rounded base at base, a fine point at tip,
    sides bowing outward, centreline bending sideways by bend."""
    dx, dy = tip[0] - base[0], tip[1] - base[1]
    L = math.hypot(dx, dy); u = (dx / L, dy / L); nn = (-u[1], u[0])
    def Q(t, s):
        return (base[0] + t * u[0] + s * nn[0], base[1] + t * u[1] + s * nn[1])
    left, right = [], []
    for i in range(n + 1):
        t = i / n
        c = bend * t * t                       # centreline drift
        hw = (w / 2) * (1 - t ** 2.1) ** 0.62   # half width tapers to the tip
        left.append(Q(t * L, c - hw))
        right.append(Q(t * L, c + hw))
    back = [Q(-w * 0.30, 0.0)]
    return m_poly(left + right[::-1] + back)

def burning_ground_icon():
    """Fire Staff 1: warm gold ground patch with lively cream-and-gold flame tongues."""
    ring_m, outer = ground_ring(24.0, 38.5, 20.0, 7.0, 3.0)
    ring = Layer(ring_m).fill(GOLD)
    ring.paint(halfplane(0, 38.5, 0, -1), GOLD_L)
    ring.paint(halfplane(0, 40.6, 0, 1), GOLD_D)
    patch = Layer(m_ellipse(24.0, 38.6, 16.6, 4.2)).fill(GOLD_D)
    patch.paint(m_ellipse(24.0, 38.4, 11.0, 2.6), GOLD)
    flame = flame_mask
    # back flames: smaller, darker, curving outward
    backL = Layer(flame_tongue((15.0, 39.0), (12.0, 19.0), 8.5, bend=-4.5)).fill(GOLD)
    backL.paint(halfplane(12.5, 0, -1, 0), GOLD_D)
    backR = Layer(flame_tongue((33.0, 39.0), (36.0, 18.5), 8.5, bend=4.5)).fill(GOLD)
    backR.paint(halfplane(35.5, 0, 1, 0), GOLD_D)
    # tall centre flame
    mid = Layer(flame((24.0, 39.0), (25.5, 7.0), 13.0, 1.0)).fill(GOLD_L)
    mid.paint(halfplane(27.5, 0, 1, 0), GOLD)
    core = Layer(flame((24.0, 39.0), (24.5, 17.0), 7.4)).fill(CREAM)
    core.paint(flame((24.0, 39.0), (24.2, 25.0), 3.8), WHITE)
    # front side tongues, curving gently outward
    fl = Layer(flame_tongue((16.5, 39.5), (14.0, 25.0), 5.4, bend=-2.6)).fill(GOLD_L)
    fr = Layer(flame_tongue((31.5, 39.5), (34.0, 24.5), 5.4, bend=2.6)).fill(GOLD_L)
    sp = spark_layer([(7.0, 14.0), (41.5, 13.0)], r=1)
    return compose([patch, ring, backL, backR, mid, fl, fr, core, sp])

def ember_wave_icon():
    """Ember Censer LMB: brass censer on a chain, swinging at the left, sending a crescent wave of embers forward."""
    def ring_link(cx, cy, rx, ry):
        return m_sub(m_ellipse(cx, cy, rx, ry), m_ellipse(cx, cy, rx - 1.5, ry - 1.5))
    # chain: two brass links rising to a small hanging ring
    chain = Layer(m_union(ring_link(10.5, 4.4, 2.1, 2.2),
                          m_line([(10.5, 6.3), (10.5, 8.4)], 1.8),
                          ring_link(10.5, 9.8, 2.1, 2.3))).fill(GOLD)
    chain.paint(m_and(m_ellipse(10.5, 7.0, 20, 20), halfplane(11.4, 0, 1, 0)), GOLD_D)
    # lid: domed brass cap with a small knob and a band of glowing vent holes
    knob = Layer(m_ellipse(10.5, 12.0, 1.6, 1.4)).fill(GOLD_L)
    lid_m = m_union(m_and(m_ellipse(10.5, 18.0, 7.6, 6.4), halfplane(0, 18.0, 0, -1)),
                    m_poly([(2.9, 17.0), (18.1, 17.0), (18.1, 18.6), (2.9, 18.6)]))
    lid = Layer(lid_m).fill(GOLD)
    lid.paint(m_ellipse(7.4, 14.6, 2.6, 2.2), GOLD_L)     # highlight on the dome
    lid.paint(m_and(lid_m, halfplane(14.6, 0, 1, 0)), GOLD_D)
    lid.paint(m_poly([(2.9, 17.2), (18.1, 17.2), (18.1, 18.6), (2.9, 18.6)]), GOLD_D)  # rim band
    vents = Layer(m_union(*[m_poly([(x - 0.8, 14.4), (x + 0.8, 14.4), (x + 0.8, 16.4), (x - 0.8, 16.4)])
                            for x in (6.6, 10.5, 14.4)])).fill(CREAM)
    # bowl: rounded brass cup under the lid, with a foot
    bowl_m = m_union(m_poly([(3.6, 19.4), (17.4, 19.4), (16.6, 22.0), (14.6, 24.6), (12.4, 25.8), (8.6, 25.8), (6.4, 24.6), (4.4, 22.0)]),
                     m_poly([(8.4, 25.4), (12.6, 25.4), (13.0, 27.0), (8.0, 27.0)]))
    bowl = Layer(bowl_m).fill(GOLD)
    bowl.paint(m_and(bowl_m, halfplane(0, 22.6, 0, 1)), GOLD_D)
    bowl.paint(m_poly([(5.2, 19.8), (7.6, 19.8), (7.0, 23.6), (5.6, 22.4)]), GOLD_L)
    bowl.paint(m_poly([(3.6, 19.4), (17.4, 19.4), (17.4, 20.4), (3.6, 20.4)]), GOLD_L)  # lit lip
    # crescent wave of embers sweeping to the right
    cx, cy = 13.0, 25.5
    A0, A1 = -62.0, 62.0
    def crescent(ro_max, wmax, inset=0.0):
        pts_o, pts_i = [], []
        steps = 60
        for i in range(steps + 1):
            t = i / steps
            a = math.radians(A0 + (A1 - A0) * t)
            w = wmax * math.sin(math.pi * t) ** 0.6
            ro = ro_max - inset
            ri = ro - max(w - 2 * inset, 0.3)
            pts_o.append((cx + ro * math.cos(a), cy + ro * math.sin(a)))
            pts_i.append((cx + ri * math.cos(a), cy + ri * math.sin(a)))
        return m_poly(pts_o + pts_i[::-1])
    wave = Layer(crescent(22.5, 6.0)).fill(GOLD)
    wave.paint(crescent(21.4, 6.0, 0.0), GOLD_L)
    wave.paint(crescent(20.2, 6.0, 0.6), CREAM)
    # ember motes flying ahead of the wave
    e1 = Layer(m_ellipse(34.5, 6.0, 1.6, 1.6)).fill(GOLD_L)
    e2 = Layer(m_ellipse(41.5, 25.5, 2.0, 2.0)).fill(CREAM)
    e3 = Layer(m_ellipse(34.5, 44.5, 1.6, 1.6)).fill(GOLD_L)
    return compose([chain, knob, bowl, lid, vents, wave, e1, e2, e3])

def cross_mask(cx, cy, arm, w):
    m = blank(); d = ImageDraw.Draw(m)
    d.rectangle([S((cx - w / 2, cy - arm)), S((cx + w / 2, cy + arm))], fill=255)
    d.rectangle([S((cx - arm, cy - w / 2)), S((cx + arm, cy + w / 2))], fill=255)
    return m

def ring_of_embers_icon():
    """Ember Censer 1: glowing sky-blue healing ring, cream/sky healing cross, gold ember motes rising."""
    cx, cy = 24.0, 29.0
    ring_m, outer = ground_ring(cx, cy, 20.0, 11.0, 4.0)
    ring = Layer(ring_m).fill(SKY)
    ring.paint(halfplane(0, cy, 0, -1), SKY_L)          # far rim bright
    ring.paint(halfplane(0, cy + 3.0, 0, 1), SKY_D)     # near rim deeper
    # soft glow inside the ring
    inner = Layer(m_ellipse(cx, cy, 15.8, 7.0)).fill(SKY_D)
    # healing cross standing in the middle
    cross = Layer(cross_mask(24.0, 19.5, 9.0, 6.0)).fill(CREAM)
    # symmetric soft sky shading on the lower tips only (left/right mirrored about x = 23.5)
    cross.paint(m_and(halfplane(0, 26.0, 0, 1), m_union(halfplane(22.0, 0, -1, 0), halfplane(25.0, 0, 1, 0))), SKY_L)
    cross.px([(23, 19), (24, 19), (23, 20), (24, 20)], WHITE)
    # ember motes rising around the rim
    m1 = Layer(m_ellipse(8.0, 15.0, 2.0, 2.0)).fill(GOLD)
    m1.px([(8, 15)], GOLD_L)
    m2 = Layer(m_ellipse(39.5, 13.5, 2.2, 2.2)).fill(GOLD_L)
    m2.px([(39, 13)], CREAM)
    m3 = Layer(m_ellipse(14.0, 6.5, 1.5, 1.5)).fill(GOLD_L)
    m4 = Layer(m_ellipse(34.0, 5.0, 1.4, 1.4)).fill(CREAM)
    sp = spark_layer([(42.5, 22.0)], r=1)
    return compose([inner, ring, cross, m1, m2, m3, m4, sp])

# ---------------------------------------------------------------- review sheet
def _font(path, size):
    try:
        return ImageFont.truetype(path, size)
    except OSError:
        return ImageFont.load_default()

def _slot(icon, key, name, active=False):
    """1x Fighting Bar slot mockup: 60x60 dark #1E1A16 slot with warm-gold border,
    48x48 icon, key badge overlapping the bottom edge, skill name underneath."""
    S_ = 60
    P_ = 80  # slot pitch: room for long skill names
    im = Image.new('RGBA', (P_, S_ + 34), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    x0, y0 = (P_ - S_) // 2, 2
    d.rounded_rectangle([x0 - 1, y0 - 1, x0 + S_, y0 + S_], radius=7, fill=C('#14110F'))
    border = C('#F6D98A') if active else C('#8A6A32')
    d.rounded_rectangle([x0, y0, x0 + S_ - 1, y0 + S_ - 1], radius=6, fill=border)
    inner = C('#D9A441') if active else None
    d.rounded_rectangle([x0 + 2, y0 + 2, x0 + S_ - 3, y0 + S_ - 3], radius=5, fill=C('#1E1A16'))
    if inner:
        d.rounded_rectangle([x0 + 2, y0 + 2, x0 + S_ - 3, y0 + S_ - 3], radius=5, outline=inner)
    off = (S_ - 48) // 2
    im.alpha_composite(icon.convert('RGBA'), (x0 + off, y0 + off))
    # key badge
    kf = _font(FONT_B, 15)
    tw = d.textlength(key, font=kf)
    bw = max(int(tw) + 12, 22)
    bx = x0 + S_ // 2 - bw // 2; by = y0 + S_ - 9
    d.rounded_rectangle([bx, by, bx + bw, by + 17], radius=3, fill=C('#14110F'), outline=C('#8A6A32'))
    d.text((bx + bw / 2, by + 8), key, font=kf, fill=C('#D9A441'), anchor='mm')
    nf = _font(FONT_B, 13)
    d.text((P_ / 2, by + 27), name, font=nf, fill=C('#B9B1A4'), anchor='mm',
           stroke_width=1, stroke_fill=C('#14110F'))
    return im

def review_sheet(outdir):
    rows = [
        ('Sword & Shield', 'existing reference',
         [('Swing', 'LMB', Image.open(os.path.join(REF, 'swing_48.png'))),
          ('Shield Slam', '1', Image.open(os.path.join(REF, 'shield_slam_48.png')))]),
        ('Bow', 'new',
         [('Arrow', 'LMB', Image.open(os.path.join(ICONS, 'arrow_48.png'))),
          ('Rain of Arrows', '1', Image.open(os.path.join(ICONS, 'rain_of_arrows_48.png')))]),
        ('Fire Staff', 'new',
         [('Fire Bolt', 'LMB', Image.open(os.path.join(ICONS, 'fire_bolt_48.png'))),
          ('Burning Ground', '1', Image.open(os.path.join(ICONS, 'burning_ground_48.png')))]),
        ('Ember Censer', 'new',
         [('Ember Wave', 'LMB', Image.open(os.path.join(ICONS, 'ember_wave_48.png'))),
          ('Ring of Embers', '1', Image.open(os.path.join(ICONS, 'ring_of_embers_48.png')))]),
    ]
    dodge = Image.open(os.path.join(REVIEW, 'starter_weapon_icons_dodge_48.png'))
    W, H = 1180, 1330
    sheet = Image.new('RGBA', (W, H), C('#1E1A16'))
    d = ImageDraw.Draw(sheet)
    d.text((W / 2, 44), 'Starter Weapon Skill Icons — Design Review (48×48 pixel art)',
           font=_font(FONT_B, 36), fill=C('#FFF4DC'), anchor='mm')
    d.text((W / 2, 80), 'Bow, Fire Staff & Ember Censer (new) beside the shipped Sword & Shield icons  ·  warm gold / cream / sky blue, no danger orange',
           font=_font(FONT_R, 19), fill=C('#B9B1A4'), anchor='mm')
    top, rh = 136, 294
    col_label, col_a, col_b, col_bar = 36, 236, 470, 724
    hf = _font(FONT_B, 17)
    d.text((col_a + 96, top - 4), 'Skill icons at 4× (nearest-neighbour)', font=hf, fill=C('#D9A441'), anchor='mm')
    d.text((col_bar + 120, top - 4), 'Fighting Bar at 1× (LMB · 1 · Shift)', font=hf, fill=C('#D9A441'), anchor='mm')
    for i, (weapon, tag, skills) in enumerate(rows):
        y = top + 14 + i * rh
        d.rounded_rectangle([20, y, W - 20, y + rh - 14], radius=12, fill=C('#262019'), outline=C('#3A3126'))
        d.text((col_label, y + 112), weapon, font=_font(FONT_B, 30), fill=C('#F6D98A'), anchor='lm')
        d.text((col_label, y + 142), tag, font=_font(FONT_R, 17), fill=C('#B9B1A4'), anchor='lm')
        for (label, key, icon), x in zip(skills, (col_a, col_b)):
            icon = icon.convert('RGBA')
            big = icon.resize((192, 192), Image.NEAREST)
            d.rounded_rectangle([x - 4, y + 22, x + 195, y + 221], radius=6, outline=C('#3A3126'), fill=C('#2A241E'))
            sheet.alpha_composite(big, (x, y + 26))
            d.text((x + 96, y + 244), label, font=_font(FONT_B, 24), fill=C('#FFF4DC'), anchor='mm')
            d.text((x + 96, y + 266), f'[{key}]  48×48', font=_font(FONT_R, 15), fill=C('#B9B1A4'), anchor='mm')
        slots = [_slot(skills[0][2], 'LMB', skills[0][0]),
                 _slot(skills[1][2], '1', skills[1][0]),
                 _slot(dodge, 'Shift', 'Dodge', active=True)]
        sx = col_bar + 4
        for s in slots:
            sheet.alpha_composite(s, (sx, y + 92))
            sx += s.width
        d.text((col_bar + 120, y + 210), 'icons shown at native 48×48 in 60×60 slots',
               font=_font(FONT_R, 15), fill=C('#8E857A'), anchor='mm')
    out = os.path.join(outdir, 'starter-weapon-icons-review.png')
    sheet.save(out)
    return out

if __name__ == '__main__':
    for name, fn in [('arrow', arrow_icon), ('rain_of_arrows', rain_icon), ('fire_bolt', fire_bolt_icon), ('burning_ground', burning_ground_icon), ('ember_wave', ember_wave_icon), ('ring_of_embers', ring_of_embers_icon)]:
        im = fn(); im.save(os.path.join(ICONS, f'{name}_48.png'))
        im.resize((192, 192), Image.NEAREST).save(os.path.join(ICONS, f'{name}_48_4x.png'))
        im.resize((384, 384), Image.NEAREST).save(os.path.join(ICONS, f'{name}_48_8x.png'))
    print('review sheet:', review_sheet(REVIEW))
