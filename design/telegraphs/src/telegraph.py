"""Emberkeep ember ground telegraphs (EMB-16): shape drawing on any ground-plane mapping.

Original work for Emberkeep, drawn with Python, Pillow and numpy. All sizes in blocks
(1 block = 0.5 m = 8 small cubes). See ../telegraphs_v1.md.

Every mask comes from a signed distance field in blocks, so edge widths are exact in
world units both top-down and projected onto the game camera.
"""
import math
import numpy as np
from PIL import Image

def hexc(h):
    h = h.lstrip('#'); return np.array([int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16)], float)

# colours
EMBER = hexc('#FF8A24')        # enemy fill, spikes, inner ember line
FLASH = hexc('#FF5A1F')        # review 16 Dec: hot red-orange fill in the final 150 ms
FLASH_EDGE = hexc('#FF5A1F')   # review 16 Dec: ember line and spikes in the final 150 ms
DARK = hexc('#14110F')         # outer edge
PALE = hexc('#FFF4DC')         # pale edge and leading edge of the fill
GOLD = hexc('#D9A441')         # player/friendly shapes, for comparison

# edge widths in blocks (proposed), measured outward from / inward to the true boundary
W_EMBER = 0.05     # ember line just outside the boundary
W_PALE = 0.05      # pale line outside that
W_DARK = 0.06      # dark line outside that
W_EMBER_IN = 0.03  # thin ember line just inside the boundary
SPIKE_LEN = 0.30
SPIKE_BASE = 0.26
SPIKE_GAP = 0.75
W_LEAD = 0.07      # pale leading edge of the growing fill (circles)
W_LEAD_RECT = 0.05 # review 16 Dec: rectangles
STRIPE_W = 0.22
STRIPE_PERIOD = 0.55

# alphas 0..1
A_WASH = 0.18
A_FILL = 0.47
A_STRIPE_ADD = 0.22
A_EDGE = 0.95
A_DARK = 0.92
A_WASH_FLASH = 0.32
A_FILL_FLASH = 0.75
W_PALE_FLASH = 0.10   # review 16 Dec: pale line doubles in the flash
LEAD_RECTS = 'none'   # 'thin' (0.05) or 'none'
A_LEAD = 0.86

SS = 3  # supersampling


class Shape:
    """kind 'circle' (r), 'rect' (length, width; from origin along +u), 'ring' (r_in, r_out),
    'sector' (r, arc deg). ox, oy origin in blocks; ang direction in radians."""
    def __init__(self, kind, ox=0.0, oy=0.0, ang=0.0, **kw):
        self.kind, self.ox, self.oy, self.ang = kind, ox, oy, ang
        self.__dict__.update(kw)

    def local(self, x, y):
        dx, dy = x - self.ox, y - self.oy
        c, s = math.cos(self.ang), math.sin(self.ang)
        return dx * c + dy * s, -dx * s + dy * c

    def sdf(self, x, y):
        """signed distance to the boundary, blocks, negative inside"""
        u, v = self.local(x, y)
        k = self.kind
        if k == 'circle':
            return np.hypot(u, v) - self.r
        if k == 'ring':
            d = np.hypot(u, v)
            return np.maximum(self.r_in - d, d - self.r_out)
        if k == 'rect':
            L, w = self.length, self.width / 2
            qu, qv = np.maximum(-u, u - L), np.abs(v) - w
            out = np.hypot(np.maximum(qu, 0), np.maximum(qv, 0))
            ins = np.minimum(np.maximum(qu, qv), 0)
            return out + ins
        if k == 'sector':
            d = np.hypot(u, v)
            h = math.radians(self.arc / 2)
            # distance to arc and to the two straight sides
            a = np.arctan2(v, u)
            in_ang = np.abs(a) <= h
            d_arc = np.where(in_ang, np.abs(d - self.r), np.hypot(u - self.r * math.cos(h), np.abs(v) - self.r * math.sin(h)))
            # distance to sides
            def side(sgn):
                cx, cy = math.cos(sgn * h), math.sin(sgn * h)
                t = np.clip(u * cx + v * cy, 0, self.r)
                return np.hypot(u - t * cx, v - t * cy)
            dist = np.minimum(d_arc, np.minimum(side(1), side(-1)))
            inside = in_ang & (d <= self.r)
            return np.where(inside, -dist, dist)
        raise ValueError(k)

    def fill_level(self, x, y):
        """0 at the origin of the fill, 1 at the far edge"""
        u, v = self.local(x, y)
        k = self.kind
        if k in ('circle', 'sector'):
            return np.hypot(u, v) / self.r
        if k == 'rect':
            return np.clip(u, 0, None) / self.length
        if k == 'ring':
            m = (self.r_in + self.r_out) / 2
            return np.abs(np.hypot(u, v) - m) / ((self.r_out - self.r_in) / 2)

    def fill_scale(self):
        """blocks per unit of fill_level"""
        k = self.kind
        if k in ('circle', 'sector'): return self.r
        if k == 'rect': return self.length
        if k == 'ring': return (self.r_out - self.r_in) / 2


def spikes_sdf(sh, x, y):
    """approx signed distance to the union of inward spikes (triangles)"""
    best = np.full(np.shape(x), 1e9)
    c, s = math.cos(sh.ang), math.sin(sh.ang)
    for (bx, by, nx, ny) in boundary_points(sh):
        # triangle: base on the boundary, tip SPIKE_LEN inward
        px, py = x - bx, y - by
        along = px * nx + py * ny            # inward direction
        across = np.abs(-px * ny + py * nx)
        half = SPIKE_BASE / 2 * np.clip(1 - along / SPIKE_LEN, 0, None)
        d = np.maximum(np.maximum(-along - 0.02, along - SPIKE_LEN), across - half)
        best = np.minimum(best, d)
    return best


def boundary_points(sh):
    """(x, y, inward nx, inward ny) for spikes, world coords"""
    pts = []
    c, s = math.cos(sh.ang), math.sin(sh.ang)
    def Wp(u, v, nu, nv):
        return (sh.ox + u * c - v * s, sh.oy + u * s + v * c, nu * c - nv * s, nu * s + nv * c)
    k = sh.kind
    if k == 'circle':
        n = max(8, int(round(2 * math.pi * sh.r / SPIKE_GAP)))
        for i in range(n):
            a = 2 * math.pi * (i + 0.5) / n
            pts.append(Wp(sh.r * math.cos(a), sh.r * math.sin(a), -math.cos(a), -math.sin(a)))
    elif k == 'ring':
        for r, sgn in ((sh.r_out, -1), (sh.r_in, 1)):
            n = max(6, int(round(2 * math.pi * r / SPIKE_GAP)))
            for i in range(n):
                a = 2 * math.pi * (i + 0.5) / n
                pts.append(Wp(r * math.cos(a), r * math.sin(a), sgn * math.cos(a), sgn * math.sin(a)))
    elif k == 'rect':
        L, w = sh.length, sh.width / 2
        n = max(2, int(round(L / SPIKE_GAP)))
        for i in range(n):
            u = L * (i + 0.5) / n
            pts.append(Wp(u, w, 0, -1)); pts.append(Wp(u, -w, 0, 1))
        m = max(1, int(round(2 * w / SPIKE_GAP)))
        for i in range(m):
            v = -w + 2 * w * (i + 0.5) / m
            pts.append(Wp(L, v, -1, 0))
    elif k == 'sector':
        n = max(3, int(round(math.radians(sh.arc) * sh.r / SPIKE_GAP)))
        for i in range(n):
            a = math.radians(-sh.arc / 2 + sh.arc * (i + 0.5) / n)
            pts.append(Wp(sh.r * math.cos(a), sh.r * math.sin(a), -math.cos(a), -math.sin(a)))
    return pts


def _cov(d, px_blocks):
    """coverage of d<=0 with ~1 output-pixel antialiasing; px_blocks = blocks per output pixel"""
    return np.clip(0.5 - d / np.maximum(px_blocks, 1e-6), 0, 1)


def render(world_xy, px_blocks, size, shapes, progress, flash=None, friendly=False,
           stripes=False, spikes=True, fade=1.0):
    """world_xy: (X, Y) arrays of world coords (blocks) for each supersampled pixel.
    px_blocks: blocks per supersampled pixel (array or scalar). size: (W, H) output.
    Returns an RGBA image."""
    X, Y = world_xy
    if not isinstance(progress, (list, tuple)): progress = [progress] * len(shapes)
    if flash is None: flash = [False] * len(shapes)
    if not isinstance(flash, (list, tuple)): flash = [flash] * len(shapes)
    H, W = X.shape
    acc = np.zeros((H, W, 4))

    def over(col, a):
        a = np.clip(a, 0, 1) * fade
        src_a = a
        dst_a = acc[..., 3]
        out_a = src_a + dst_a * (1 - src_a)
        for i in range(3):
            acc[..., i] = np.where(out_a > 0, (col[i] * src_a + acc[..., i] * dst_a * (1 - src_a)) / np.maximum(out_a, 1e-9), 0)
        acc[..., 3] = out_a

    fields = [(sh, p, fl, sh.sdf(X, Y)) for sh, p, fl in zip(shapes, progress, flash)]

    # 1. wash inside each outline (overlaps: highest alpha wins)
    wash = np.zeros((H, W))
    for sh, p, fl, d in fields:
        wash = np.maximum(wash, _cov(d, px_blocks) * (A_WASH_FLASH if fl else A_WASH))
    over(EMBER if not friendly else GOLD, wash)

    # 2. growing fills (overlaps: highest alpha wins)
    fill_rgb = np.zeros((H, W, 3)); fill_a = np.zeros((H, W))
    lead = np.zeros((H, W))
    for sh, p, fl, d in fields:
        if p <= 0: continue
        ins = _cov(d, px_blocks)
        lvl = sh.fill_level(X, Y)
        filled = ins * (lvl <= p)
        a = filled * (A_FILL_FLASH if fl else A_FILL)
        if stripes and not friendly:
            st = (((X + Y) / STRIPE_PERIOD) % 1.0) < (STRIPE_W / STRIPE_PERIOD)
            a = a + filled * st * A_STRIPE_ADD
        take = a > fill_a
        fill_a = np.where(take, a, fill_a)
        col = FLASH if fl else (EMBER if not friendly else GOLD)
        fill_rgb = np.where(take[..., None], col, fill_rgb)
        if p < 1.0:
            wl = W_LEAD
            if sh.kind == 'rect':
                if LEAD_RECTS == 'none': continue
                wl = W_LEAD_RECT
            ld = np.abs(lvl - p) * sh.fill_scale() - wl / 2
            lead = np.maximum(lead, ins * _cov(ld, px_blocks))
    fa = np.clip(fill_a, 0, 1) * fade
    dst_a = acc[..., 3]
    out_a = fa + dst_a * (1 - fa)
    for i in range(3):
        acc[..., i] = np.where(out_a > 0, (fill_rgb[..., i] * fa + acc[..., i] * dst_a * (1 - fa)) / np.maximum(out_a, 1e-9), 0)
    acc[..., 3] = out_a
    over(PALE, lead * A_LEAD)

    # 3. edges and spikes, drawn per shape on top of all fills
    for sh, p, fl, d in fields:
        if not friendly and spikes:
            spk = spikes_sdf(sh, X, Y)
            sd = np.minimum(d, spk)
        else:
            sd = d
        wp = W_PALE_FLASH if fl else W_PALE
        over(DARK, _cov(sd - (W_EMBER + wp + W_DARK), px_blocks) * _cov(-(sd - (W_EMBER + wp)), px_blocks) * A_DARK)
        over(PALE, _cov(sd - (W_EMBER + wp), px_blocks) * _cov(-(sd - W_EMBER), px_blocks) * A_EDGE)
        ecol = FLASH_EDGE if fl else (EMBER if not friendly else GOLD)
        band = _cov(sd - W_EMBER, px_blocks) * _cov(-(sd + W_EMBER_IN), px_blocks)
        if not friendly and spikes:
            band = np.maximum(band, _cov(spk, px_blocks) * _cov(d, px_blocks))  # spike bodies, inside only
        over(ecol, band * A_EDGE)

    img = Image.fromarray(np.dstack([np.clip(acc[..., :3], 0, 255), np.clip(acc[..., 3] * 255, 0, 255)]).astype('uint8'), 'RGBA')
    return img.resize(size, Image.LANCZOS)


def topdown_grid(size_blocks, px_per_block, origin_blocks):
    """world grid for a top-down image; origin_blocks = world coords at the image centre-top-left? 
    origin_blocks is the world point at pixel (0,0). +x right, +y down."""
    W = int(round(size_blocks[0] * px_per_block)); H = int(round(size_blocks[1] * px_per_block))
    xs = (np.arange(W * SS) + 0.5) / (px_per_block * SS) + origin_blocks[0]
    ys = (np.arange(H * SS) + 0.5) / (px_per_block * SS) + origin_blocks[1]
    X, Y = np.meshgrid(xs, ys)
    return (X, Y), np.full(X.shape, 1.0 / (px_per_block * SS)), (W, H)
