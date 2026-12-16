"""EMB-18 end screen at 1, 2 and 3 embers."""
from parts import *

CREAM = K.hexc('#FFF4DC')
LINES = {1: 'Well done, keeper!', 2: 'Great dodging!', 3: 'Amazing! All three embers!'}

def roll_icon(size, col=GOLD):
    return roll(col).resize((size, size), Image.LANCZOS)

def goal_row(c, cx, y, have, need):
    """picture goal for Again: need small roll arrows, the first 'have' in gold, then 'have / need'"""
    s, gap = 24, 4
    txt = '%d / %d' % (have, need)
    tw = c.tw(txt, 24)
    W_ = need * s + (need - 1) * gap + 12 + tw
    x = cx - W_ / 2
    for i in range(need):
        paste(c, roll_icon(s, GOLD if i < have else DIM), x + i * (s + gap), y, s)
    c.text(x + need * s + (need - 1) * gap + 12, y + s / 2, txt, 24, True, TEXT, anchor='lm')

def end_screen(lit, dodges, goal=None, states=('normal', 'normal')):
    im = plate(); sparring_hud(im, waves_done=3, dodges=dodges)
    scrim(im)
    c = C(im)
    px, py, pw, ph = 360, 112, 560, 480
    panel(c, px, py, pw, ph)
    title(c, 640, 164, 'Sparring done!', 40)
    # embers: 3 x 96 px, gap 24, centred, top 204
    for i in range(3):
        paste(c, ember(96, i < lit), 640 - 168 + i * 120, 204, 96)
    # clean-dodge total: roll arrow 40 px and the number, no words
    n = str(dodges)
    tw = c.tw(n, 36)
    x = 640 - (40 + 10 + tw) / 2
    paste(c, roll_icon(40), x, 320, 40)
    c.text(x + 50, 340, n, 36, True, TEXT, anchor='lm')
    if goal:
        goal_row(c, 640, 372, dodges, goal)
    c.text(640, 432, LINES[lit], 28, True, CREAM, anchor='mm')
    button(c, 500, 464, 280, 64, 'Again', 'primary', size=24, focus=states[0] == 'focus',
           state='normal' if states[0] == 'focus' else states[0])
    button(c, 530, 540, 220, 48, 'Back to hearth', 'quiet', size=20, state=states[1])
    return im

if __name__ == '__main__':
    P = [(1, 2, 4), (2, 6, 8), (3, 9, None)]
    frames = [end_screen(l, d, g) for l, d, g in P]
    for (l, d, g), f in zip(P, frames):
        if l == 3: f.save(OUT + 'sparring_end_3_embers_1280x720.png')
    cols = 3; fw, fh = 640, 360; cap = 34; gap = 16; top = 56
    sheet = Image.new('RGBA', (gap + cols * (fw + gap), top + fh + cap + gap), (20, 17, 15, 255))
    dd = ImageDraw.Draw(sheet)
    dd.text((gap, 16), 'EMB-18 Sparring end screen: 1, 2 and 3 embers (design review, 16 December 2026)', font=font(26), fill=TEXT)
    labs = ['A  1 ember, 2 clean dodges. Goal row: 2 / 4 for the next ember',
            'B  2 embers, 6 clean dodges. Goal row: 6 / 8 for the next ember',
            'C  3 embers, 9 clean dodges. No goal row (all three earned)']
    for i, f in enumerate(frames):
        x = gap + i * (fw + gap)
        sheet.alpha_composite(f.resize((fw, fh), Image.LANCZOS), (x, top))
        dd.text((x, top + fh + 8), labs[i], font=font(17), fill=TEXT)
    sheet.convert('RGB').save(OUT + 'sparring_end_sheet.png')
    print('ok')
