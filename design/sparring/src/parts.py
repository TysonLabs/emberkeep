"""EMB-18 Sparring screens: shared drawing parts on top of the UI kit helpers
(kit.py, bar.py, hud.py, glyphs.py, icons.py copied from design/ui/src, EMB-15).
Original work for Emberkeep. Sizes are design units: px at 1280x720, UI scale 100%."""
import os, math
from PIL import Image, ImageDraw, ImageFont, ImageFilter
import kit as K
from kit import *
from bar import *
from glyphs import swing, roll, heart
from icons import shield_slam

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, '..', '..', '..'))
FONTS = os.path.join(ROOT, 'cmd', 'internal', 'ui', 'fonts') + '/'
SHEETS = os.path.join(ROOT, 'design', 'animation', 'creatures', 'review') + '/'
OUT = os.path.abspath(os.path.join(HERE, '..', 'review')) + '/'
W, H = 1280, 720

def cinzel(size):
    return ImageFont.truetype(FONTS + 'Cinzel-Bold.ttf', size)

def title(c, x, y, t, size=32, fill=GOLD, anchor='mm'):
    f = cinzel(max(1, int(round(size * c.s))))
    c.d.text((c.X(x), c.Y(y)), t, font=f, fill=fill, anchor=anchor)

def title_w(c, t, size=32):
    return c.d.textlength(t, font=cinzel(max(1, int(round(size * c.s))))) / c.s

def plate():
    return Image.open(os.path.join(HERE, 'plate_no_hud.png')).convert('RGBA')

def scrim(im, a=0x73):
    im.alpha_composite(Image.new('RGBA', im.size, (0, 0, 0, a)))

def panel(c, x, y, w, h):
    c.shadow(x, y, w, h, 6, 8, 0.4, 2)
    c.rr(x, y, w, h, 6, fill=K.hexc('#1C1814', 0xDB), outline=BORDER, width=1)

def lit(col, by):
    return tuple(int(v + (255 - v) * by) for v in col[:3]) + (col[3],)

COPPER = K.hexc('#C8742C')

def button(c, x, y, w, h, label, kind='quiet', state='normal', size=20, icon=None, focus=False):
    """kit Button look. state: normal, hover, pressed, disabled. focus: keyboard focus ring."""
    if kind == 'primary':
        body, edge, word = COPPER, GOLD, ONLIGHT
    else:
        body, edge, word = RAISED, BORDER, TEXT
    if state == 'hover': body, edge = lit(body, 0.14), GOLD
    if state == 'pressed': body, edge = lit(body, 0.06), GOLD; y = y + 1
    if state == 'disabled':
        body, edge, word = RAISED, BORDER[:3] + (int(255 * 0.45),), DIM
    c.shadow(x, y, w, h, 6, 8, 0.4, 2)
    c.rr(x, y, w, h, 6, fill=body, outline=edge, width=1)
    tw = c.tw(label, size)
    iw = 0
    if icon is not None:
        s = int(round(48 * c.s)); iw = 48 + 10
    tx = x + (w - tw - iw) / 2 + iw
    if icon is not None:
        ic = icon if state != 'disabled' else fade(icon, 0.6)
        c.im.alpha_composite(ic.resize((s, s), Image.LANCZOS), (int(round(c.X(tx - iw))), int(round(c.Y(y + h / 2 - 24)))))
        c.d = ImageDraw.Draw(c.im, 'RGBA')
    c.text(tx, y + h / 2, label, size, True, word, anchor='lm')
    if focus:
        c.rr(x - 3, y - 3, w + 6, h + 6, 9, outline=GOLD, width=2)

def fade(img, a):
    ic = img.copy(); al = ic.getchannel('A').point(lambda v: int(v * a)); ic.putalpha(al); return ic

def keycap(c, cx, cy, key, h=28, size=18, col=GOLD):
    """centred key cap; returns width"""
    w = max(h, c.tw(key, size) + 16)
    c.rr(cx - w / 2, cy - h / 2, w, h, 4, fill=K.hexc('#14110F', 0xF0), outline=BORDER, width=1)
    c.text(cx, cy, key, size, True, col, anchor='mm')
    return w

# ---------- icons (original, drawn with shapes) ----------
def star(d, cx, cy, r, fill, outline=None, ow=0, rot=-90):
    pts = []
    for i in range(10):
        a = math.radians(rot + i * 36)
        rr = r if i % 2 == 0 else r * 0.45
        pts.append((cx + rr * math.cos(a), cy + rr * math.sin(a)))
    if outline:
        d.polygon(pts, fill=fill, outline=outline, width=ow)
    else:
        d.polygon(pts, fill=fill)

def stars3(size=96):
    """three pale stars, the EMB-17 open cue"""
    S = 4; im = Image.new('RGBA', (size * S, size * S), (0, 0, 0, 0)); d = ImageDraw.Draw(im)
    for cx, cy, r in [(0.27, 0.62, 0.2), (0.52, 0.36, 0.27), (0.78, 0.6, 0.2)]:
        star(d, cx * size * S, cy * size * S, r * size * S, (255, 244, 220, 255), (20, 17, 15, 255), int(2.5 * S))
    return im.resize((size, size), Image.LANCZOS)

def ember(size=64, lit_=True):
    """a Sparring score ember: flame shape. lit: ember orange core, gold body; unlit: dark well with dim edge."""
    S = 4; n = size * S
    im = Image.new('RGBA', (n, n), (0, 0, 0, 0)); d = ImageDraw.Draw(im)
    def flame(scale, col, dy=0):
        pts = []
        N = 80
        for i in range(N + 1):
            t = i / N  # 0 top to 1 bottom
            # width profile: narrow tip, wide lower belly
            wdt = math.sin(math.pi * min(1, t * 0.92 + 0.04)) ** 0.8
            pts.append((0.5 + 0.34 * wdt * scale, 0.06 + 0.88 * t))
        for i in range(N, -1, -1):
            t = i / N
            wdt = math.sin(math.pi * min(1, t * 0.92 + 0.04)) ** 0.8
            pts.append((0.5 - 0.34 * wdt * scale, 0.06 + 0.88 * t))
        # curl the tip to the right
        pts = [((x + 0.10 * (1 - (y)) ** 3), y + dy) for x, y in pts]
        d.polygon([(x * n, y * n) for x, y in pts], fill=col)
    if lit_:
        flame(1.08, (20, 17, 15, 255))
        flame(1.0, (217, 164, 65, 255))
        flame(0.62, (255, 138, 36, 255), 0.12)
        flame(0.32, (255, 244, 220, 255), 0.3)
    else:
        flame(1.08, (107, 90, 58, 255))
        flame(0.92, (26, 21, 18, 255))
    return im.resize((size, size), Image.LANCZOS)

def crossed_swords(size=28, col=(26, 18, 10, 255)):
    """two crossed swords: blade, crossguard, grip and pommel, with a gap where they cross."""
    S = 4; n = size * S
    im = Image.new('RGBA', (n, n), (0, 0, 0, 0))
    def one():
        m = Image.new('RGBA', (n, n), (0, 0, 0, 0)); d = ImageDraw.Draw(m)
        cx = n * 0.5
        bw = n * 0.075
        d.polygon([(cx, n * 0.02), (cx + bw, n * 0.12), (cx + bw, n * 0.58), (cx - bw, n * 0.58), (cx - bw, n * 0.12)], fill=col)
        d.rounded_rectangle([cx - n * 0.27, n * 0.57, cx + n * 0.27, n * 0.68], radius=n * 0.04, fill=col)
        d.rectangle([cx - n * 0.045, n * 0.66, cx + n * 0.045, n * 0.86], fill=col)
        d.ellipse([cx - n * 0.075, n * 0.84, cx + n * 0.075, n * 0.98], fill=col)
        return m
    a = one().rotate(32, resample=Image.BICUBIC)
    b = one().rotate(-32, resample=Image.BICUBIC)
    from PIL import ImageChops as IC
    gap = a.getchannel('A').filter(ImageFilter.MaxFilter(int(S * 1.25) * 2 + 1))
    bb = b.copy(); bb.putalpha(IC.subtract(bb.getchannel('A'), gap))
    im.alpha_composite(bb); im.alpha_composite(a)
    return im.resize((size, size), Image.LANCZOS)

def arrow(c, x0, y0, x1, y1, col=TEXT, width=4, head=12):
    c.d.line([c.X(x0), c.Y(y0), c.X(x1), c.Y(y1)], fill=col, width=max(1, int(width * c.s)))
    a = math.atan2(y1 - y0, x1 - x0)
    p = [(x1, y1), (x1 - head * math.cos(a - 0.45), y1 - head * math.sin(a - 0.45)), (x1 - head * math.cos(a + 0.45), y1 - head * math.sin(a + 0.45))]
    c.d.polygon([(c.X(x), c.Y(y)) for x, y in p], fill=col)

def paste(c, img, x, y, w, h=None):
    h = h or int(round(img.size[1] * w / img.size[0]))
    c.im.alpha_composite(img.resize((int(round(w * c.s)), int(round(h * c.s))), Image.LANCZOS), (int(round(c.X(x))), int(round(c.Y(y)))))
    c.d = ImageDraw.Draw(c.im, 'RGBA')
    return h

# ---------- creature pictures from the EMB-17 sheets ----------
# sheet grid: columns of (400 or 440) with 6 px gaps; quarter view rows, then side view rows.
GRID = {
    'cinderhound': dict(cols=[8, 414, 820, 1226], cw=400, q=(64, 531), s=(1237, 1430)),
    'sproutling':  dict(cols=[8, 454, 900, 1346], cw=440, q=(64, 492), s=(1258, 1550)),
    'brambleback': dict(cols=[8, 454, 900, 1346], cw=440, q=(64, 449), s=(1163, 1470)),
}

def creature_cell(name, col, view='s'):
    g = GRID[name]
    im = Image.open(SHEETS + name + '_sparring_sheet.png').convert('RGBA')
    y0, y1 = g[view]
    return im.crop((g['cols'][col], y0, g['cols'][col] + g['cw'], y1))

def portrait(name, size=48):
    """small round portrait for wave banners: side view, rest pose (column 0)"""
    cell = creature_cell(name, 0, 'q')
    # tight crop around the creature, chosen by eye on each sheet
    box = {'cinderhound': (56, 108, 192, 204), 'sproutling': (156, 116, 236, 212), 'brambleback': (84, 112, 196, 204)}[name]
    cr = cell.crop(box)
    side = max(cr.size)
    sq = Image.new('RGBA', (side, side), cr.getpixel((2, 2)))
    sq.alpha_composite(cr, ((side - cr.size[0]) // 2, (side - cr.size[1]) // 2))
    sq = sq.resize((size * 2, size * 2), Image.LANCZOS)
    m = Image.new('L', sq.size, 0); ImageDraw.Draw(m).ellipse([0, 0, sq.size[0] - 1, sq.size[1] - 1], fill=255)
    out = Image.new('RGBA', sq.size, (0, 0, 0, 0)); out.paste(sq, (0, 0), m)
    ImageDraw.Draw(out).ellipse([1, 1, sq.size[0] - 2, sq.size[1] - 2], outline=GOLD, width=4)
    return out.resize((size, size), Image.LANCZOS)

# ---------- bottom HUD (EMB-15, approved) ----------
import hud as HUD
from hud import names
def sparring_hud(im, waves_done=0, dodges=0, pop=False, health_share=1.0, hn='100 / 100', low=False, total=3, slam='ready', secs=None, share=0):
    c = C(im)
    SY = 616
    xs = [536, 608, 680]
    for x in xs: c.shadow(x, SY, SLOT, SLOT, RAD, 8, 0.45, 3)
    slot(c, xs[0], SY, swing(), 'LMB', 'ready')
    slot(c, xs[1], SY, shield_slam(), '1', slam, secs=secs, share=share)
    slot(c, xs[2], SY, roll(GOLD), 'Shift', 'ready', glow=True)
    names(c, xs[0], 'Swing'); names(c, xs[1], 'Shield slam'); names(c, xs[2], 'Dodge')
    health(c, 214, SY + 22, health_share, hn, low)
    waves(c, 784, SY + 8, waves_done, total)
    dodge_counter(c, 784, SY + 36, dodges, pop)
    return im
