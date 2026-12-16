"""EMB-18: 'Ready to spar?' start screen and the teaching card, 1280x720 over the real grounds plate."""
from parts import *

def ready(back_focus=False):
    im = plate(); sparring_hud(im, waves_done=0, dodges=0)
    scrim(im)
    c = C(im)
    # panel 520 x 296, centred
    px, py, pw, ph = 380, 200, 520, 296
    panel(c, px, py, pw, ph)
    title(c, 640, 256, 'Ready to spar?', 40)
    # small row of the three wave creatures, decorative, tells what is coming
    for i, n in enumerate(['sproutling', 'cinderhound', 'brambleback']):
        paste(c, portrait(n, 48), 640 - 80 + i * 56, 292, 48)
    button(c, 500, 356, 280, 64, 'Start', 'primary', size=24, icon=crossed_swords(48), focus=True)
    button(c, 530, 432, 220, 48, 'Back to hearth', 'quiet', size=20)
    return im

def arrow_pair(c, cx, cy):
    pass

def teach_pic_ground():
    """picture 1: the Sproutling circle at its flash, side view, from the EMB-17 sheet"""
    cell = creature_cell('sproutling', 3, 's')   # 850 ms, top of arc, flash
    return cell.crop((20, 0, 440, 292))

def teach_pic_stars():
    cell = creature_cell('sproutling', 1, 's')
    # column 1 of group 2 is 'open' 1450 ms? columns: 0 rest,1 ..., check by view
    return cell

if __name__ == '__main__':
    ready().save(OUT + 'sparring_ready_1280x720.png')
    print('ok')
