"""EMB-18 in-run HUD states: wave banners, wave clear, you did it, dots, +1, Nice moves, Up you get, co-op friend view."""
from parts import *

CREAM = K.hexc('#FFF4DC')

def banner(c, text, pics, tag=None, cy=104, size=40, colour=GOLD, lead=None):
    """centred banner panel. pics: list of creature names drawn as 40 px portraits."""
    tw = title_w(c, text, size)
    pw_pics = len(pics) * 40 + max(0, len(pics) - 1) * 8
    tagw = (c.tw(tag, 20) + 20) if tag else 0
    leadw = (lead.size[0] + 12) if lead is not None else 0
    W_ = 24 + leadw + (pw_pics + 16 if pics else 0) + tw + (12 + tagw if tag else 0) + 24
    h = 64
    x = 640 - W_ / 2; y = cy - h / 2
    c.shadow(x, y, W_, h, 6, 8, 0.4, 2)
    c.rr(x, y, W_, h, 6, fill=K.hexc('#1C1814', 0xDB), outline=BORDER, width=1)
    cx = x + 24
    if lead is not None:
        paste(c, lead, cx, cy - lead.size[1] / 2, lead.size[0]); cx += leadw
    for p in pics:
        paste(c, portrait(p, 40), cx, cy - 20, 40); cx += 48
    if pics: cx += 8
    title(c, cx, cy, text, size, colour, anchor='lm')
    cx += tw
    if tag:
        cx += 12
        c.rr(cx, cy - 14, tagw, 28, 6, fill=EMBER)
        c.text(cx + tagw / 2, cy, tag, 20, True, ONLIGHT, anchor='mm')
    return (x, y, W_, h)

def float_plus(c, x, y, n=1):
    """clean-dodge +1: roll arrow 28 px and +1 in 28 px gold, outlined"""
    paste(c, roll(GOLD), x, y - 14, 28)
    c.text(x + 32, y, '+%d' % n, 28, True, GOLD, anchor='lm', outline=GROUND, ow=3)

def nice(c, cx, cy):
    t = 'Nice moves!'
    tw = c.tw(t, 24)
    w = tw + 32
    c.rr(cx - w / 2, cy - 20, w, 40, 6, fill=K.hexc('#1C1814', 0xDB), outline=GOLD, width=1)
    c.text(cx, cy, t, 24, True, GOLD, anchor='mm')

def up_you_get(c):
    """downed player: words over the middle, no scrim, no timer"""
    t = 'Up you get!'
    tw = title_w(c, t, 56)
    w = tw + 80
    x = 640 - w / 2; y = 236
    c.shadow(x, y, w, 96, 6, 8, 0.4, 2)
    c.rr(x, y, w, 96, 6, fill=K.hexc('#1C1814', 0xDB), outline=GOLD, width=2)
    title(c, 640, y + 48, t, 56, CREAM)

def cream_heart(size=32):
    S = 4; n = size * S
    im = Image.new('RGBA', (n, n), (0, 0, 0, 0)); d = ImageDraw.Draw(im)
    k = n / 24
    d.polygon([(x * k, y * k) for x, y in [(12, 22), (1, 11), (1, 6), (5, 2), (9, 2), (12, 6), (15, 2), (19, 2), (23, 6), (23, 11)]], fill=(20, 17, 15, 255))
    d.polygon([(x * k, y * k) for x, y in [(12, 19), (3, 10), (3, 7), (6, 4), (9, 4), (12, 8), (15, 4), (18, 4), (21, 7), (21, 10)]], fill=(255, 244, 220, 255))
    return im.resize((size, size), Image.LANCZOS)

def friend_marker(c, cx, cy, name):
    """co-op friend view: 32 px cream heart and the downed player's name above their head"""
    paste(c, cream_heart(32), cx - 16, cy - 16, 32)
    c.text(cx, cy + 30, name, 18, True, CREAM, anchor='mm', outline=GROUND, ow=2)

def base(**kw):
    im = plate(); sparring_hud(im, **kw); return im

def dots_strip():
    crops = []
    for done, total, lab in [(0, 3, 'Wave 1'), (1, 3, 'Wave 2'), (2, 3, 'Wave 3'), (3, 4, 'Wave 4 (Bonus)'), (3, 3, 'All done')]:
        im = base(waves_done=done, dodges=0, total=total)
        crops.append((lab, im.crop((772, 612, 884, 640))))
    return crops

def states():
    S = []
    im = base(waves_done=0, dodges=0); c = C(im)
    banner(c, 'Wave 1', ['sproutling', 'sproutling']); S.append(('A  "Wave 1": two Sproutlings. Dot 1 current', im))

    im = base(waves_done=1, dodges=2); c = C(im)
    banner(c, 'Wave 2', ['cinderhound']); S.append(('B  "Wave 2": one Cinderhound. Dot 1 filled, dot 2 current', im))

    im = base(waves_done=2, dodges=4); c = C(im)
    banner(c, 'Wave 3', ['cinderhound', 'sproutling', 'sproutling']); S.append(('C  "Wave 3": Cinderhound and two Sproutlings', im))

    im = base(waves_done=3, dodges=5, total=4); c = C(im)
    banner(c, 'Wave 4', ['brambleback'], tag='Bonus!'); S.append(('D  Stretch wave: "Wave 4" with "Bonus!", four dots', im))

    im = base(waves_done=1, dodges=3); c = C(im)
    banner(c, 'Wave clear!', [], colour=CREAM, lead=stars3(40)); S.append(('E  After waves 1 to 3: three stars and "Wave clear!"', im))

    im = base(waves_done=3, dodges=8); c = C(im)
    banner(c, 'You did it!', [], colour=CREAM, lead=ember(40)); S.append(('F  After the last wave: an ember and "You did it!"', im))

    im = base(waves_done=2, dodges=4, pop=True); c = C(im)
    float_plus(c, 800, 596)
    nice(c, 824, 540); S.append(('G  Clean dodge: counter pops, roll arrow (not a boot) and "+1" rise; "Nice moves!" on 3 in a row', im))

    im = base(waves_done=1, dodges=2, health_share=0.0, hn='0 / 100', low=True); c = C(im)
    up_you_get(c); S.append(('H  Downed player: "Up you get!". No count, no timer, nothing lost', im))

    im = base(waves_done=1, dodges=3); c = C(im)
    friend_marker(c, 640, 340, 'Keeper')
    S.append(('I  Co-op friend view: 32 px cream heart and name over the downed player (proposed)', im))

    cols = 2; fw, fh = 640, 360; cap = 32; gap = 16; top = 56
    rows = (len(S) + cols - 1) // cols
    strip_h = 136
    sheet = Image.new('RGBA', (gap + cols * (fw + gap), top + rows * (fh + cap + gap) + strip_h), (20, 17, 15, 255))
    d = ImageDraw.Draw(sheet)
    d.text((gap, 16), 'EMB-18 Sparring in-run HUD states (design review, 16 December 2026)', font=font(26), fill=TEXT)
    for i, (label, img) in enumerate(S):
        x = gap + (i % cols) * (fw + gap); y = top + (i // cols) * (fh + cap + gap)
        sheet.alpha_composite(img.resize((fw, fh), Image.LANCZOS), (x, y))
        d.text((x, y + fh + 6), label, font=font(17), fill=TEXT)
    y = top + rows * (fh + cap + gap)
    d.text((gap, y), 'J  Wave dots as the run goes (full size, 3x zoom). Filled gold = done, cream ring = current, dim ring = to come', font=font(17), fill=TEXT)
    x = gap
    for lab, cr in dots_strip():
        z = cr.resize((cr.size[0] * 3, cr.size[1] * 3), Image.NEAREST)
        sheet.paste(z, (x, y + 28))
        d.text((x, y + 28 + z.size[1] + 4), lab, font=font(15), fill=TEXT)
        x += z.size[0] + 40
    return sheet, S

if __name__ == '__main__':
    sheet, S = states()
    sheet.convert('RGB').save(OUT + 'sparring_hud_states_sheet.png')
    S[8][1].save(OUT + 'sparring_hud_friend_view_1280x720.png')
    print('ok', sheet.size)
