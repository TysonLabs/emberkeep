"""Emberkeep Epic #604 — Loot UI mockups + rarity beam VFX spec sheet."""
import math, sys
sys.path.insert(0, '/workspace/ek-vfx-design/design/loot/src')
from PIL import Image, ImageDraw, ImageFont, ImageFilter, ImageEnhance
import loot_icons as LI

ROOT = '/workspace/ek-vfx-design'
CINZEL = ROOT + '/cmd/internal/ui/fonts/Cinzel-Bold.ttf'
INTER = '/usr/share/fonts/truetype/sand-box/google/Inter/Inter-VariableFont_opsz,wght.ttf'

def hx(h, a=255):
    h = h.lstrip('#'); return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), a)

SLATE = hx('#14161C'); SLATE2 = hx('#161820'); RAISED = hx('#1C1F29'); WELL = hx('#0F1116')
HAIR = hx('#8C7642'); HAIR_SOFT = hx('#8C7642', 120)
GOLD = hx('#D9B25E'); TEXT = hx('#E6EAF2'); DIM = hx('#9AA3B4'); FAINT = hx('#6C7486')
COPPER = hx('#C8742C'); ONLIGHT = hx('#FFF4E6')
UP = hx('#3CD070'); DOWN = hx('#F0717A')
RAR = {'Common': '#E6EAF2', 'Uncommon': '#3CD070', 'Rare': '#4BA3FF', 'Epic': '#A56BFF', 'Legendary': '#F5C451'}
RKEY = {'Common': 'common', 'Uncommon': 'uncommon', 'Rare': 'rare', 'Epic': 'epic', 'Legendary': 'legendary'}

S = 2
_fc = {}
def inter(size, weight='Regular'):
    k = (size, weight)
    if k not in _fc:
        f = ImageFont.truetype(INTER, size); f.set_variation_by_name(weight); _fc[k] = f
    return _fc[k]
def cinzel(size):
    k = ('c', size)
    if k not in _fc:
        _fc[k] = ImageFont.truetype(CINZEL, size)
    return _fc[k]

class D:
    def __init__(s, im):
        s.im = im; s.d = ImageDraw.Draw(im, 'RGBA')
    def rr(s, x, y, w, h, r=12, fill=None, outline=None, width=1):
        s.d.rounded_rectangle([x*S, y*S, (x+w)*S-1, (y+h)*S-1], radius=r*S, fill=fill, outline=outline, width=max(1, int(round(width*S))))
    def rect(s, x, y, w, h, fill):
        s.d.rectangle([x*S, y*S, (x+w)*S-1, (y+h)*S-1], fill=fill)
    def line(s, pts, fill, width=1):
        s.d.line([(p[0]*S, p[1]*S) for p in pts], fill=fill, width=max(1, int(round(width*S))))
    def ellipse(s, x0, y0, x1, y1, fill=None, outline=None, width=1):
        s.d.ellipse([x0*S, y0*S, x1*S, y1*S], fill=fill, outline=outline, width=max(1, int(round(width*S))))
    def poly(s, pts, fill=None, outline=None):
        s.d.polygon([(p[0]*S, p[1]*S) for p in pts], fill=fill, outline=outline)
    def text(s, x, y, t, size=16, weight='Regular', fill=TEXT, anchor='la'):
        s.d.text((x*S, y*S), t, font=inter(int(round(size*S)), weight), fill=fill, anchor=anchor)
    def tw(s, t, size=16, weight='Regular'):
        return s.d.textlength(t, font=inter(int(round(size*S)), weight))/S
    def title(s, x, y, t, size=30, fill=GOLD, anchor='la'):
        s.d.text((x*S, y*S), t, font=cinzel(int(round(size*S))), fill=fill, anchor=anchor)
    def shadow(s, x, y, w, h, r=12, reach=18, alpha=0.55, dy=8):
        lay = Image.new('RGBA', s.im.size, (0, 0, 0, 0)); ld = ImageDraw.Draw(lay)
        ld.rounded_rectangle([x*S, (y+dy)*S, (x+w)*S, (y+h+dy)*S], radius=r*S, fill=(0, 0, 0, int(255*alpha)))
        lay = lay.filter(ImageFilter.GaussianBlur(reach*S/2))
        s.im.alpha_composite(lay); s.d = ImageDraw.Draw(s.im, 'RGBA')
    def paste(s, icon, x, y, size):
        ic = icon.resize((int(round(size*S)), int(round(size*S))), Image.NEAREST)
        s.im.alpha_composite(ic, (int(round(x*S)), int(round(y*S))))
        s.d = ImageDraw.Draw(s.im, 'RGBA')
    def refresh(s):
        s.d = ImageDraw.Draw(s.im, 'RGBA')

def icon64(p):
    return p.im.resize((64, 64), Image.NEAREST)

def arrow(d, cx, cy, up=True, size=14, color=None):
    c = color or (UP if up else DOWN)
    h = size; w = size * 1.1
    if up:
        pts = [(cx, cy - h/2), (cx + w/2, cy + h/10), (cx + w/5, cy + h/10), (cx + w/5, cy + h/2), (cx - w/5, cy + h/2), (cx - w/5, cy + h/10), (cx - w/2, cy + h/10)]
    else:
        pts = [(cx, cy + h/2), (cx + w/2, cy - h/10), (cx + w/5, cy - h/10), (cx + w/5, cy - h/2), (cx - w/5, cy - h/2), (cx - w/5, cy - h/10), (cx - w/2, cy - h/10)]
    d.poly(pts, fill=c)

def glow(im, draw_fn, blur, alpha=1.0):
    lay = Image.new('RGBA', im.size, (0, 0, 0, 0))
    draw_fn(ImageDraw.Draw(lay, 'RGBA'))
    if alpha < 1:
        a = lay.getchannel('A').point(lambda v: int(v * alpha)); lay.putalpha(a)
    lay = lay.filter(ImageFilter.GaussianBlur(blur * S))
    im.alpha_composite(lay)

def cover_bg(w, h, dark=0.5, blur=1.5, crop_box=None):
    im = Image.open(ROOT + '/design/ui/review/ingame_hud_minimal_v1.jpg').convert('RGB')
    if crop_box:
        im = im.crop(crop_box)
    sw, sh = im.size
    sc = max(w / sw, h / sh)
    im = im.resize((int(sw*sc)+1, int(sh*sc)+1), Image.LANCZOS)
    ox = (im.size[0] - w)//2; oy = (im.size[1] - h)//2
    im = im.crop((ox, oy, ox + w, oy + h))
    if blur:
        im = im.filter(ImageFilter.GaussianBlur(blur))
    im = ImageEnhance.Brightness(im).enhance(dark)
    return im.convert('RGBA')

def rounded_mask(w, h, r):
    m = Image.new('L', (w, h), 0)
    ImageDraw.Draw(m).rounded_rectangle([0, 0, w-1, h-1], radius=r, fill=255)
    return m

# ------------------------------------------------------------------ beams
def light_beam(im, cx, base_y, height, width, color, strength=1.0, sparkles=0, seed=1):
    """Vertical rarity beam rising from base_y. Coordinates in 1x units."""
    col = hx(color)
    top = base_y - height
    # outer glow
    def outer(ld):
        ld.polygon([((cx - width*1.6)*S, base_y*S), ((cx + width*1.6)*S, base_y*S), ((cx + width*0.9)*S, top*S), ((cx - width*0.9)*S, top*S)], fill=col[:3] + (int(110*strength),))
    glow(im, outer, 22 * strength + 6, 1.0)
    # column with vertical fade: build on a layer
    lay = Image.new('RGBA', im.size, (0, 0, 0, 0))
    px = lay.load()
    x0 = int((cx - width*1.2)*S); x1 = int((cx + width*1.2)*S)
    y0 = int(top*S); y1 = int(base_y*S)
    for y in range(max(0, y0), min(im.size[1], y1)):
        t = (y - y0) / max(1, (y1 - y0))          # 0 top -> 1 base
        fade = t ** 1.35
        halfw = (width*0.55 + width*0.35 * t) * S
        for x in range(max(0, x0), min(im.size[0], x1)):
            dx = abs(x + 0.5 - cx*S) / max(1, halfw)
            if dx >= 1.25:
                continue
            core = max(0.0, 1 - dx*dx)
            edge = max(0.0, 1 - dx / 1.25) ** 1.5
            a = (core ** 3) * 235 + edge * 90
            a *= fade * strength
            wht = (core ** 6)
            r = int(col[0] + (255 - col[0]) * wht * 0.85)
            g = int(col[1] + (255 - col[1]) * wht * 0.85)
            b = int(col[2] + (255 - col[2]) * wht * 0.85)
            px[x, y] = (r, g, b, int(min(255, a)))
    lay = lay.filter(ImageFilter.GaussianBlur(1.2*S))
    im.alpha_composite(lay)
    # ground pool
    def pool(ld):
        ld.ellipse([(cx - width*2.4)*S, (base_y - width*0.55)*S, (cx + width*2.4)*S, (base_y + width*0.55)*S], fill=col[:3] + (int(150*strength),))
    glow(im, pool, 10, 1)
    dd = ImageDraw.Draw(im, 'RGBA')
    dd.ellipse([(cx - width*1.3)*S, (base_y - width*0.28)*S, (cx + width*1.3)*S, (base_y + width*0.28)*S], fill=col[:3] + (int(120*strength),))
    # sparkles rising
    import random
    rnd = random.Random(seed)
    for i in range(sparkles):
        sx = cx + rnd.uniform(-width*1.3, width*1.3)
        sy = base_y - rnd.uniform(0.08, 0.95) * height
        rr = rnd.uniform(1.5, 3.2)
        a = int(rnd.uniform(150, 255))
        dd.ellipse([(sx-rr)*S, (sy-rr)*S, (sx+rr)*S, (sy+rr)*S], fill=(255, 255, 255, a))
        if rr > 2.4:
            dd.line([(sx-rr*2.2)*S, sy*S, (sx+rr*2.2)*S, sy*S], fill=col[:3] + (160,), width=S)
            dd.line([sx*S, (sy-rr*2.2)*S, sx*S, (sy+rr*2.2)*S], fill=col[:3] + (160,), width=S)

def fountain(im, cx, base_y, color, icon, scale=2.2, spread=70, peak=120, n=7, seed=3):
    """Loot fountain: item pops up and arcs out, with particle trail."""
    import random
    rnd = random.Random(seed)
    col = hx(color)
    dd = ImageDraw.Draw(im, 'RGBA')
    # burst at source
    def burst(ld):
        ld.ellipse([(cx-26)*S, (base_y-30)*S, (cx+26)*S, (base_y+8)*S], fill=col[:3] + (170,))
    glow(im, burst, 12)
    dd = ImageDraw.Draw(im, 'RGBA')
    # arc path of particles (dots along a parabola to the right)
    for i in range(n):
        t = (i + 1) / (n + 1)
        x = cx + spread * t
        y = base_y - 4 * peak * t * (1 - t) - 10
        r = 3.2 - 1.6 * t
        dd.ellipse([(x-r)*S, (y-r)*S, (x+r)*S, (y+r)*S], fill=col[:3] + (int(230 - 90*t),))
    # small spark bits
    for i in range(n * 2):
        x = cx + rnd.uniform(-spread*0.4, spread*1.1)
        y = base_y - rnd.uniform(10, peak * 1.05)
        r = rnd.uniform(1.2, 2.4)
        dd.ellipse([(x-r)*S, (y-r)*S, (x+r)*S, (y+r)*S], fill=(255, 255, 255, rnd.randint(120, 220)))
    # landed item to the side, sitting in its beam base
    if icon is not None:
        sz = int(32 * scale)
        ic = icon.resize((sz*S, sz*S), Image.NEAREST)
        im.alpha_composite(ic, (int((cx + spread - sz/2)*S), int((base_y - sz + 6)*S)))

# ------------------------------------------------------------------ paperdoll
def slot(d, x, y, s, icon, label, rarity=None, selected=False):
    rc = hx(RAR[rarity]) if rarity else hx('#3A3F4D')
    d.rr(x, y, s, s, 10, fill=WELL, outline=rc, width=2 if rarity else 1)
    if icon is not None:
        d.paste(icon, x + s*0.13, y + s*0.13, s*0.74)
    if selected:
        d.rr(x-4, y-4, s+8, s+8, 13, outline=GOLD, width=2)
    # rarity pip bottom-right: badge shape so colour isn't the only cue
    if rarity:
        b = LI.rarity_badge(RKEY[rarity]).im.resize((int(18*S), int(18*S)), Image.NEAREST)
        d.im.alpha_composite(b, (int((x + s - 14)*S), int((y + s - 14)*S)))
        d.refresh()
    d.text(x + s/2, y + s + 8, label, 14, 'Medium', DIM, anchor='ma')

def button(d, x, y, w, h, label, primary=False, icon=None, size=17):
    if primary:
        d.rr(x, y, w, h, 10, fill=COPPER)
        fg = ONLIGHT
    else:
        d.rr(x, y, w, h, 10, fill=RAISED, outline=hx('#3A3F4D'), width=1)
        fg = TEXT
    tw = d.tw(label, size, 'SemiBold')
    iw = 30 if icon is not None else 0
    sx = x + (w - tw - iw) / 2
    if icon is not None:
        d.paste(icon, sx - 2, y + (h - 26)/2, 26)
    d.text(sx + iw, y + h/2, label, size, 'SemiBold', fg, anchor='lm')

def character_panel(d, X, Y, W, H):
    d.shadow(X, Y, W, H, 12, 30, 0.6, 10)
    d.rr(X, Y, W, H, 12, fill=hx('#14161C', 244), outline=HAIR, width=1)
    d.title(X + 32, Y + 22, 'CHARACTER', 32)
    d.text(X + 262, Y + 37, 'Keeper  ·  Ashen Obsidian set', 16, 'Regular', DIM)
    cx, cy = X + W - 48, Y + 28
    d.rr(cx, cy, 28, 28, 8, fill=RAISED, outline=hx('#343947'))
    d.line([(cx+9, cy+9), (cx+19, cy+19)], DIM, 2); d.line([(cx+19, cy+9), (cx+9, cy+19)], DIM, 2)
    d.line([(X+32, Y+76), (X+W-32, Y+76)], HAIR_SOFT, 1)

    # left: paperdoll, classic RuneScape arrangement
    LX = X + 36
    d.text(LX, Y + 94, 'EQUIPPED GEAR', 14, 'SemiBold', GOLD)
    lw = d.tw('EQUIPPED GEAR', 14, 'SemiBold')
    d.text(LX + lw + 14, Y + 94, '10 slots · swap any time, no class lock', 14, 'Regular', FAINT)
    s = 80
    colx = [LX + 4, LX + 150, LX + 296]
    rowy = [Y + 132 + i * 118 for i in range(5)]
    I = lambda k: icon64(LI.gear_icon(k, 'ashen_obsidian'))
    # keeper figure behind, centred on middle column, spanning rows 0..3
    kp = Image.open('/workspace/ek-menu-mockups/keeper_portrait.png').convert('RGBA')
    kh = 372; kw = int(kp.size[0] * kh / kp.size[1])
    kp = kp.resize((kw, kh), Image.LANCZOS)
    fig_cx = colx[1] + s/2
    fig_top = rowy[0] + 96
    d.im.alpha_composite(kp, (int((fig_cx - kw/2)*S), int(fig_top*S)))
    d.refresh()
    d.ellipse(fig_cx - 70, fig_top + kh - 6, fig_cx + 70, fig_top + kh + 12, fill=(0, 0, 0, 110))

    slot(d, colx[1], rowy[0], s, I('helm'), 'Helm', 'Rare')
    slot(d, colx[0], rowy[1], s, I('cape'), 'Cape', 'Uncommon')
    slot(d, colx[2], rowy[1], s, icon64(LI.amulet('ashen_obsidian')), 'Amulet', 'Rare')
    slot(d, colx[0], rowy[2], s, I('sword'), 'Main Hand', 'Epic')
    slot(d, colx[1], rowy[2], s, I('chest'), 'Chest', 'Rare')
    slot(d, colx[2], rowy[2], s, icon64(LI.shield('ashen_obsidian')), 'Off-Hand', 'Epic', selected=True)
    slot(d, colx[1], rowy[3], s, I('legs'), 'Legs', 'Rare')
    slot(d, colx[0], rowy[4], s, I('gloves'), 'Gloves', 'Uncommon')
    slot(d, colx[1], rowy[4], s, I('boots'), 'Boots', 'Uncommon')
    slot(d, colx[2], rowy[4], s, icon64(LI.ring('ashen_obsidian')), 'Ring', 'Rare')

    # divider
    DX = X + 470
    d.line([(DX, Y + 96), (DX, Y + H - 32)], hx('#2A2E3A'), 1)

    # right: stats
    RX = DX + 32
    RW = X + W - 32 - RX
    d.text(RX, Y + 94, 'STATS', 14, 'SemiBold', GOLD)
    tw3 = (RW - 24) / 3
    stats = [('Attack', '42', 'sword'), ('Defense', '58', 'shield'), ('Health', '160', 'heart')]
    for i, (nm, val, ic) in enumerate(stats):
        sx = RX + i * (tw3 + 12)
        d.rr(sx, Y + 122, tw3, 104, 10, fill=RAISED, outline=hx('#2E3340'))
        d.text(sx + tw3/2, Y + 138, nm.upper(), 13, 'SemiBold', DIM, anchor='ma')
        d.text(sx + tw3/2, Y + 160, val, 40, 'Bold', TEXT, anchor='ma')

    # active perks
    PY = Y + 250
    d.text(RX, PY, 'ACTIVE PERKS', 14, 'SemiBold', GOLD)
    perks = [
        ('Ashen Edge', 'Main Hand · Epic', 'Every 5th hit strikes twice.', 'Epic'),
        ('Obsidian Guard', 'Off-Hand · Epic', 'Blocking reflects a small hit back.', 'Epic'),
    ]
    for i, (nm, src, desc, rar) in enumerate(perks):
        py = PY + 28 + i * 74
        d.rr(RX, py, RW, 64, 10, fill=RAISED, outline=hx(RAR[rar]), width=1)
        b = LI.rarity_badge(RKEY[rar]).im.resize((int(26*S), int(26*S)), Image.NEAREST)
        d.im.alpha_composite(b, (int((RX + 16)*S), int((py + 19)*S))); d.refresh()
        d.text(RX + 54, py + 11, nm, 18, 'SemiBold', TEXT)
        sw = d.tw(nm, 18, 'SemiBold')
        d.text(RX + 54 + sw + 12, py + 15, src, 13, 'Regular', FAINT)
        d.text(RX + 54, py + 36, desc, 15, 'Regular', DIM)

    # selected item
    SY = PY + 28 + 2 * 74 + 18
    d.text(RX, SY, 'SELECTED ITEM', 14, 'SemiBold', GOLD)
    iy = SY + 28
    IH = 150
    d.rr(RX, iy, RW, IH, 10, fill=WELL, outline=hx(RAR['Epic']), width=1)
    d.rr(RX + 16, iy + 18, 84, 84, 10, fill=SLATE2, outline=hx('#2E3340'))
    d.paste(icon64(LI.shield('ashen_obsidian')), RX + 24, iy + 26, 68)
    d.text(RX + 116, iy + 16, 'Ashen Obsidian Shield', 21, 'SemiBold', TEXT)
    b = LI.rarity_badge('epic').im.resize((int(18*S), int(18*S)), Image.NEAREST)
    d.im.alpha_composite(b, (int((RX + 116)*S), int((iy + 52)*S))); d.refresh()
    d.text(RX + 140, iy + 50, 'Epic  ·  Off-Hand / Shield  ·  Ashen Obsidian tier', 14, 'Medium', hx(RAR['Epic']))
    cols = [('Attack', '+3'), ('Defense', '+18'), ('Health', '+20')]
    for i, (nm, v) in enumerate(cols):
        sx = RX + 116 + i * 118
        d.text(sx, iy + 80, nm, 13, 'Medium', DIM)
        d.text(sx, iy + 98, v, 20, 'Bold', TEXT)
    d.text(RX + 16, iy + 118, 'Perk: Obsidian Guard — Blocking reflects a small hit back.', 14, 'Regular', DIM)

    # actions
    BY = iy + IH + 22
    bw = (RW - 14) / 2
    button(d, RX, BY, bw, 52, 'Salvage', primary=False, icon=icon64(LI.salvage_hammer()))
    button(d, RX + bw + 14, BY, bw, 52, 'Display on Armor Stand', primary=True, icon=icon64(LI.armor_stand()))
    d.text(RX, BY + 64, 'Salvage turns extra gear into zone crafting materials.', 14, 'Regular', FAINT)
    d.text(RX, BY + 86, 'Display puts it on a Home Keep armor stand. Gear is never lost on knockout.', 14, 'Regular', FAINT)

    # rarity key fills the lower panel and explains slot borders
    KY = BY + 132
    d.line([(RX, KY - 18), (RX + RW, KY - 18)], hx('#2A2E3A'), 1)
    d.text(RX, KY, 'RARITY KEY  ·  SLOT BORDER + BADGE SHAPE', 14, 'SemiBold', GOLD)
    keys = [('common', 'Common', 'White'), ('uncommon', 'Uncommon', 'Emerald'), ('rare', 'Rare', 'Sky Blue'), ('epic', 'Epic', 'Royal Purple'), ('legendary', 'Legendary', 'Hearth-Gold')]
    kw = RW / 5
    for i, (k, nm, cn) in enumerate(keys):
        kx = RX + i * kw
        col = hx(RAR['Legendary' if k == 'legendary' else nm])
        d.rr(kx, KY + 30, 52, 52, 9, fill=WELL, outline=col, width=2)
        b = LI.rarity_badge(k).im.resize((int(30*S), int(30*S)), Image.NEAREST)
        d.im.alpha_composite(b, (int((kx + 11)*S), int((KY + 41)*S))); d.refresh()
        d.text(kx, KY + 92, nm, 14, 'SemiBold', col)
        d.text(kx, KY + 112, cn, 13, 'Regular', FAINT)
    d.text(RX, KY + 146, 'Perks appear on Rare, Epic and Legendary pieces only. No level gates: wear it as soon as you earn it.', 14, 'Regular', FAINT)

# ------------------------------------------------------------------ compare card
def compare_scene(base, d, X, Y, W, H):
    # world crop
    bg = cover_bg(W*S, H*S, dark=0.62, blur=0.6, crop_box=(0, 0, 900, 600))
    bg = bg.resize((W*S, H*S), Image.LANCZOS)
    m = rounded_mask(W*S, H*S, 12*S)
    base.paste(bg, (X*S, Y*S), m)
    d.refresh()
    d.rr(X, Y, W, H, 12, outline=HAIR, width=1)

    # drop: hearth-gold beam + shield on the ground, right side
    gx = X + W - 250
    gy = Y + H - 150
    light_beam(base, gx, gy, 520, 34, RAR['Legendary'], strength=1.0, sparkles=26, seed=7)
    d.refresh()
    # fountain particles from a spot left of the drop
    import random
    rnd = random.Random(11)
    col = hx(RAR['Legendary'])
    for i in range(9):
        t = (i + 1) / 10
        px_ = gx - 150 + 150 * t
        py_ = gy - 4 * 110 * t * (1 - t) - 6
        r = 3.4 - 1.5 * t
        d.ellipse(px_-r, py_-r, px_+r, py_+r, fill=col[:3] + (int(230 - 80*t),))
    for i in range(16):
        px_ = gx - 150 + rnd.uniform(-30, 160)
        py_ = gy - rnd.uniform(10, 120)
        r = rnd.uniform(1.2, 2.6)
        d.ellipse(px_-r, py_-r, px_+r, py_+r, fill=(255, 246, 214, rnd.randint(120, 230)))
    sh = icon64(LI.shield('heartfire_dragonscale')).resize((int(92*S), int(92*S)), Image.NEAREST)
    base.alpha_composite(sh, (int((gx - 46)*S), int((gy - 86)*S)))
    d.refresh()
    # drop name tag
    tag = 'Heartfire Dragon Scale Shield'
    tw = d.tw(tag, 15, 'SemiBold')
    d.rr(gx - tw/2 - 26, gy + 16, tw + 44, 30, 8, fill=hx('#14161C', 225), outline=hx(RAR['Legendary']))
    b = LI.rarity_badge('legendary').im.resize((int(16*S), int(16*S)), Image.NEAREST)
    base.alpha_composite(b, (int((gx - tw/2 - 18)*S), int((gy + 23)*S))); d.refresh()
    d.text(gx - tw/2 + 4, gy + 31, tag, 15, 'SemiBold', hx(RAR['Legendary']), anchor='lm')

    # compare card
    CW, CH = 560, 600
    CX = X + 56
    CY = Y + 118
    d.shadow(CX, CY, CW, CH, 12, 26, 0.6, 8)
    d.rr(CX, CY, CW, CH, 12, fill=hx('#14161C', 246), outline=hx(RAR['Legendary']), width=2)
    # pointer toward the drop
    d.poly([(CX + CW - 1, CY + 250), (CX + CW + 18, CY + 266), (CX + CW - 1, CY + 282)], fill=hx('#14161C', 246))
    d.line([(CX + CW, CY + 250), (CX + CW + 18, CY + 266), (CX + CW, CY + 282)], hx(RAR['Legendary']), 2)

    # header
    b = LI.rarity_badge('legendary').im.resize((int(22*S), int(22*S)), Image.NEAREST)
    base.alpha_composite(b, (int((CX + 24)*S), int((CY + 24)*S))); d.refresh()
    d.text(CX + 54, CY + 35, 'LEGENDARY  ·  BOSS DROP', 14, 'Bold', hx(RAR['Legendary']), anchor='lm')
    pill = 'Only you can see this'
    pw = d.tw(pill, 13, 'Medium') + 20
    d.rr(CX + CW - 24 - pw, CY + 22, pw, 26, 13, fill=RAISED, outline=hx('#343947'))
    d.text(CX + CW - 24 - pw/2, CY + 35, pill, 13, 'Medium', DIM, anchor='mm')
    base.alpha_composite(icon64(LI.shield('heartfire_dragonscale')).resize((int(76*S), int(76*S)), Image.NEAREST), (int((CX + 24)*S), int((CY + 62)*S)))
    d.refresh()
    d.text(CX + 114, CY + 66, 'Heartfire Dragon Scale Shield', 25, 'Bold', TEXT)
    d.text(CX + 114, CY + 102, 'Off-Hand / Shield  ·  Heartfire Dragonscale', 15, 'Regular', DIM)

    # compare table
    TY = CY + 160
    d.line([(CX + 24, TY), (CX + CW - 24, TY)], hx('#2A2E3A'), 1)
    d.text(CX + 24, TY + 14, 'COMPARED WITH EQUIPPED', 12, 'SemiBold', FAINT)
    # equipped chip
    base.alpha_composite(icon64(LI.shield('ashen_obsidian')).resize((int(30*S), int(30*S)), Image.NEAREST), (int((CX + 24)*S), int((TY + 36)*S)))
    d.refresh()
    d.text(CX + 62, TY + 51, 'Ashen Obsidian Shield', 16, 'SemiBold', TEXT, anchor='lm')
    b = LI.rarity_badge('epic').im.resize((int(16*S), int(16*S)), Image.NEAREST)
    base.alpha_composite(b, (int((CX + 62 + d.tw('Ashen Obsidian Shield', 16, 'SemiBold') + 10)*S), int((TY + 43)*S))); d.refresh()
    ex = CX + 62 + d.tw('Ashen Obsidian Shield', 16, 'SemiBold') + 32
    d.text(ex, TY + 51, 'Epic', 14, 'Medium', hx(RAR['Epic']), anchor='lm')

    rows = [('Attack', 3, 6), ('Defense', 18, 30), ('Health', 20, 14)]
    ry = TY + 84
    d.text(CX + CW - 150, ry - 4, 'NEW', 12, 'SemiBold', FAINT, anchor='ra')
    d.text(CX + CW - 250, ry - 4, 'NOW', 12, 'SemiBold', FAINT, anchor='ra')
    for i, (nm, old, new) in enumerate(rows):
        y = ry + 16 + i * 58
        if i % 2 == 0:
            d.rr(CX + 16, y - 6, CW - 32, 52, 8, fill=hx('#1C1F29', 200))
        d.text(CX + 28, y + 20, nm, 20, 'SemiBold', TEXT, anchor='lm')
        d.text(CX + CW - 250, y + 20, str(old), 22, 'Medium', DIM, anchor='rm')
        d.text(CX + CW - 150, y + 20, str(new), 26, 'Bold', TEXT, anchor='rm')
        diff = new - old
        up = diff > 0
        arrow(d, CX + CW - 112, y + 20, up=up, size=24)
        d.text(CX + CW - 92, y + 20, ('+' if up else '−') + str(abs(diff)), 24, 'Bold', UP if up else DOWN, anchor='lm')

    # perk
    PY = ry + 16 + 3 * 58 + 8
    d.rr(CX + 16, PY, CW - 32, 70, 10, fill=hx('#2A2416', 230), outline=hx(RAR['Legendary']), width=1)
    b = LI.rarity_badge('legendary').im.resize((int(26*S), int(26*S)), Image.NEAREST)
    base.alpha_composite(b, (int((CX + 32)*S), int((PY + 22)*S))); d.refresh()
    d.text(CX + 70, PY + 14, 'PERK · DRAGON SCALE', 13, 'Bold', hx(RAR['Legendary']))
    d.text(CX + 70, PY + 36, 'Blocks Heartfire breath while raised.', 18, 'SemiBold', TEXT)

    # footer hint
    d.text(CX + CW/2, CY + CH - 26, 'Walk over it to pick up   ·   I  Compare in Inventory', 13, 'Regular', FAINT, anchor='mm')

    # scene caption
    d.rr(X + 24, Y + 22, 330, 34, 8, fill=hx('#14161C', 220), outline=HAIR_SOFT)
    d.text(X + 40, Y + 39, 'IN THE WORLD  ·  PERSONAL DROP', 13, 'SemiBold', GOLD, anchor='lm')

# ------------------------------------------------------------------ beam spec row
BEAMS = [
    dict(key='common', name='Common', color='#E6EAF2', h=2.0, w=14, strength=0.68, sparkles=0, chime='Soft single tap', pitch='Low', fountain='Small pop, 3–4 motes'),
    dict(key='uncommon', name='Uncommon', color='#3CD070', h=2.8, w=17, strength=0.7, sparkles=4, chime='Two-note rise', pitch='Mid-low', fountain='Pop, 5–6 motes'),
    dict(key='rare', name='Rare', color='#4BA3FF', h=3.6, w=20, strength=0.82, sparkles=9, chime='Bright three-note chime', pitch='Mid', fountain='Pop + short arc, 8 motes'),
    dict(key='epic', name='Epic', color='#A56BFF', h=4.6, w=24, strength=0.92, sparkles=16, chime='Shimmering chord', pitch='Mid-high', fountain='High arc, 12 motes + trail'),
    dict(key='legendary', name='Legendary / Boss', color='#F5C451', h=6.0, w=30, strength=1.0, sparkles=28, chime='Warm hearth bell + choir', pitch='High', fountain='Big fountain, 18 motes + sparks'),
]

def beams_panel(base, d, X, Y, W, H):
    d.rr(X, Y, W, H, 12, fill=hx('#101218'), outline=HAIR, width=1)
    d.title(X + 32, Y + 20, 'RARITY LIGHT BEAMS', 28)
    d.text(X + 372, Y + 34, 'Drop VFX spec · beam height, glow and fountain grow with rarity · colour is never the only signal', 16, 'Regular', DIM)

    top = Y + 84
    n = 5
    cw = (W - 64) / n
    ground = Y + 440
    px_per_block = 62
    for i, b in enumerate(BEAMS):
        cx0 = X + 32 + i * cw
        ccx = cx0 + cw/2 - 30
        if i:
            d.line([(cx0, top + 6), (cx0, Y + H - 28)], hx('#232734'), 1)
        col = hx(b['color'])
        # backdrop glow haze
        light_beam(base, ccx, ground, b['h'] * px_per_block, b['w'], b['color'], b['strength'], b['sparkles'], seed=i + 3)
        d.refresh()
        # fountain arc + item
        import random
        rnd = random.Random(20 + i)
        spread = 62
        peak = 50 + i * 16
        nm = 3 + i * 2
        for k in range(nm):
            t = (k + 1) / (nm + 1)
            x = ccx - spread + spread * t * 0.0 + (spread * t) * 0  # placeholder
        # arc from left source to beam base
        src = ccx - spread
        for k in range(nm):
            t = (k + 1) / (nm + 1)
            x = src + spread * t
            y = ground - 4 * peak * t * (1 - t) - 4
            r = 3.0 - 1.2 * t
            d.ellipse(x-r, y-r, x+r, y+r, fill=col[:3] + (int(235 - 70*t),))
        for k in range(nm + 2):
            x = src + rnd.uniform(-14, spread + 10)
            y = ground - rnd.uniform(6, peak * 1.1)
            r = rnd.uniform(1.0, 2.2)
            d.ellipse(x-r, y-r, x+r, y+r, fill=(255, 255, 255, rnd.randint(110, 210)))
        # source puff
        d.ellipse(src - 10, ground - 8, src + 10, ground + 4, fill=col[:3] + (90,))
        # item at beam base
        ic = LI.shield('heartfire_dragonscale') if b['key'] == 'legendary' else LI.shield('ashen_obsidian')
        sz = 54
        base.alpha_composite(icon64(ic).resize((int(sz*S), int(sz*S)), Image.NEAREST), (int((ccx - sz/2)*S), int((ground - sz + 8)*S)))
        d.refresh()
        # ground line
        d.line([(cx0 + 16, ground + 2), (cx0 + cw - 16, ground + 2)], hx('#2C3140'), 1)

        # height ruler on right of beam
        rx = cx0 + cw - 62
        bh = b['h'] * px_per_block
        d.line([(rx, ground), (rx, ground - bh)], hx('#4A5060'), 1)
        d.line([(rx - 6, ground), (rx + 6, ground)], hx('#4A5060'), 1)
        d.line([(rx - 6, ground - bh), (rx + 6, ground - bh)], hx('#4A5060'), 1)
        d.text(rx + 10, ground - bh/2, f"{b['h']:.1f}", 14, 'SemiBold', DIM, anchor='lm')
        d.text(rx + 10, ground - bh/2 + 17, 'blocks', 11, 'Regular', FAINT, anchor='lm')

        # labels under ground
        ly = ground + 22
        bb = LI.rarity_badge(b['key']).im.resize((int(26*S), int(26*S)), Image.NEAREST)
        name = b['name']
        nw = d.tw(name, 22, 'Bold')
        sx = cx0 + cw/2 - (nw + 34)/2
        base.alpha_composite(bb, (int(sx*S), int((ly + 2)*S))); d.refresh()
        d.text(sx + 34, ly + 15, name, 22, 'Bold', col, anchor='lm')
        d.text(cx0 + cw/2, ly + 44, b['color'], 14, 'Medium', DIM, anchor='ma')

        specs = [
            ('Beam height', f"{b['h']:.1f} blocks"),
            ('Glow', ['Soft', 'Gentle', 'Clear', 'Strong', 'Brilliant'][i]),
            ('Fountain', b['fountain']),
            ('Chime', b['chime']),
        ]
        for k, (a, v) in enumerate(specs):
            yy = ly + 74 + k * 26
            d.text(cx0 + 28, yy, a, 14, 'Medium', FAINT)
            d.text(cx0 + cw - 28, yy, v, 14, 'SemiBold', TEXT, anchor='ra')

def build():
    W, H = 2560, 1990
    base = Image.new('RGBA', (W*S, H*S), hx('#0B0C10'))
    # subtle backdrop
    bg = cover_bg(W*S, 1240*S, dark=0.38, blur=3, crop_box=(0, 0, 1000, 560))
    base.paste(bg, (0, 0))
    fade = Image.new('RGBA', base.size, (0, 0, 0, 0))
    fd = ImageDraw.Draw(fade)
    for y in range(0, 1240*S):
        a = int(255 * min(1, max(0, (y - 900*S) / (340*S))))
        fd.line([(0, y), (W*S, y)], fill=(11, 12, 16, a))
    base.alpha_composite(fade)
    d = D(base)

    # sheet header
    d.title(56, 34, 'EMBERKEEP', 26, GOLD)
    d.title(250, 30, 'Loot UI & Rarity Beams', 38, TEXT)
    d.text(56, 84, 'Epic #604  ·  Loot & Gear System  ·  Design review mockup, not in game yet  ·  Brand: modern slate (#540 / #542)', 17, 'Regular', DIM)
    d.rr(W - 56 - 250, 40, 250, 40, 10, fill=hx('#14161C', 230), outline=HAIR)
    d.text(W - 56 - 125, 60, 'Review draft · Dec 25, 2026', 15, 'Medium', GOLD, anchor='mm')

    # section labels
    d.text(56, 128, 'A', 18, 'Bold', GOLD)
    d.text(80, 128, '10-SLOT CHARACTER PAPERDOLL  [P]', 16, 'SemiBold', TEXT)
    d.text(1304, 128, 'B', 18, 'Bold', GOLD)
    d.text(1328, 128, '1-SECOND GROUND COMPARE CARD', 16, 'SemiBold', TEXT)

    character_panel(d, 56, 160, 1216, 1000)
    compare_scene(base, d, 1304, 160, 1200, 1000)
    d.refresh()

    d.text(56, 1184, 'C', 18, 'Bold', GOLD)
    d.text(80, 1184, '5 RARITY LIGHT BEAMS + LOOT FOUNTAIN', 16, 'SemiBold', TEXT)
    beams_panel(base, d, 56, 1216, 2448, 680)
    d.refresh()

    # footer notes
    d.text(56, 1914, 'Rarity colours: Common #E6EAF2 · Uncommon #3CD070 · Rare #4BA3FF · Epic #A56BFF · Legendary / Boss Hearth-Gold #F5C451.   Orange #FF8A24 and red #FF5A1F stay reserved for danger.', 15, 'Regular', DIM)
    d.text(56, 1944, 'Compare down-arrows use a soft rose #F0717A plus a down-arrow shape and a minus sign, so they never read as a danger cue. Beam heights are measured in world blocks; glow and fountain counts are art targets for review.', 15, 'Regular', FAINT)

    out = base.resize((W, H), Image.LANCZOS).convert('RGB')
    out.save(ROOT + '/tmp_renders/loot_ui_and_beams_mockup.png', optimize=True)
    print('saved', out.size)

if __name__ == '__main__':
    build()
