"""EMB-18 teaching card: three pictures, 'Go!'. Also the later-visit Start screen with 'How to play'."""
from parts import *
import telegraph as T

SHEET = SHEETS + 'sproutling_sparring_sheet.png'

def pic_ground():
    """picture 1: Sproutling Seedling Hop at 850 ms, flash, three-quarter view, lower (side) half"""
    return Image.open(SHEET).convert('RGBA').crop((1346, 492, 1786, 784))

def pic_stars():
    """picture 2: Sproutling open wobble at 1450 ms with stars, side view"""
    return Image.open(SHEET).convert('RGBA').crop((454, 1258, 894, 1550))

def fit_cover(img, w, h):
    """scale to cover w x h and centre-crop"""
    s = max(w / img.size[0], h / img.size[1])
    im = img.resize((int(round(img.size[0] * s)), int(round(img.size[1] * s))), Image.LANCZOS)
    x = (im.size[0] - w) // 2; y = (im.size[1] - h) // 2
    return im.crop((x, y, x + w, y + h))

def pic_dodge(w=320, h=220):
    """picture 3: simple icon. Top-down ember circle (flash look) with the player dot inside,
    the roll arrow leaving it, the Dodge slot roll mark and the Shift key cap."""
    S = 2
    bg = pic_stars().getpixel((10, 280))
    im = Image.new('RGBA', (w * S, h * S), bg)
    # ground grid lines, faint, like the sheets
    d = ImageDraw.Draw(im, 'RGBA')
    # telegraph circle, top-down, radius 1.5 blocks, flash
    ppb = 44  # px per block
    ox, oy = 124 / ppb, 104 / ppb   # circle centre at (104, 104) px
    grid, pxb, size = T.topdown_grid((w / ppb, h / ppb), ppb * S, (-ox, -oy))
    tg = T.render(grid, pxb, size, [T.Shape('circle', 0, 0, r=1.5)], 1.0, flash=True)
    tg = tg.resize((w * S, h * S), Image.LANCZOS)
    im.alpha_composite(tg)
    im = im.resize((w, h), Image.LANCZOS)
    c = C(im)
    # player dot inside the circle
    c.circle(120, 110, 12, fill=K.hexc('#14110F'))
    c.circle(120, 110, 9, fill=TEXT)
    # exit arrow from the dot out to the upper right, pale cream with dark outline
    for col, wd, hd in [(GROUND, 14, 28), (K.hexc('#FFF4DC'), 7, 21)]:
        arrow(c, 136, 102, 236, 54, col=col, width=wd, head=hd)
    # roll arrow (Dodge slot mark) and Shift cap
    paste(c, roll(GOLD), 246, 116, 60)
    keycap(c, 276, 192, 'Shift', h=32, size=20)
    # rounded frame
    return im

def frame(c, x, y, w, h, img):
    paste(c, img, x, y, w, h)
    c.rr(x, y, w, h, 6, outline=BORDER, width=1)

def teaching():
    im = plate(); sparring_hud(im, waves_done=0, dodges=0)
    scrim(im)
    c = C(im)
    panel(c, 96, 96, 1088, 520)
    pw, ph = 320, 220
    xs = [128, 480, 832]
    pics = [fit_cover(pic_ground(), pw, ph), fit_cover(pic_stars(), pw, ph), pic_dodge(pw, ph)]
    caps = ['Step out of orange!', 'Hit after it attacks!', 'Roll to safety!']
    for i in range(3):
        # number badge
        frame(c, xs[i], 128, pw, ph, pics[i])
        c.circle(xs[i] + 22, 150, 16, fill=K.hexc('#14110F', 0xF0), outline=GOLD, width=2)
        c.text(xs[i] + 22, 150, str(i + 1), 20, True, GOLD, anchor='mm')
        c.text(xs[i] + pw / 2, 380, caps[i], 28, True, TEXT, anchor='mm')
    button(c, 520, 520, 240, 64, 'Go!', 'primary', size=28, focus=True)
    return im

def ready_later():
    im = plate(); sparring_hud(im, waves_done=0, dodges=0)
    scrim(im)
    c = C(im)
    px, py, pw, ph = 380, 160, 520, 392
    panel(c, px, py, pw, ph)
    title(c, 640, 224, 'Ready to spar?', 40)
    for i, n in enumerate(['sproutling', 'cinderhound', 'brambleback']):
        paste(c, portrait(n, 48), 640 - 80 + i * 56, 276, 48)
    button(c, 500, 324, 280, 64, 'Start', 'primary', size=24, icon=crossed_swords(48), focus=True)
    button(c, 530, 400, 220, 48, 'Back to hearth', 'quiet', size=20)
    # text button: underlined gold words, hit area 160 x 48
    t = 'How to play'
    tw = c.tw(t, 20)
    c.text(640, 480, t, 20, True, GOLD, anchor='mm')
    c.rect(640 - tw / 2, 492, tw, 1, GOLD)
    return im

if __name__ == '__main__':
    teaching().save(OUT + 'sparring_teaching_1280x720.png')
    ready_later().save(OUT + 'sparring_ready_later_1280x720.png')
    print('ok')
