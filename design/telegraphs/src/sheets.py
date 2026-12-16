"""EMB-16 review sheets: 3 Sparring shapes x 0%, 50%, 90% (flash), 100% on sand and on a dark stone stand-in.
Usage: python3 sheets.py sand|stone [--stripes] [out.png]"""
import sys, os
import numpy as np
from PIL import Image, ImageDraw, ImageFont, ImageEnhance
import telegraph as T

HERE = os.path.dirname(os.path.abspath(__file__))
FONT = '/workspace/ek-ab/cmd/internal/ui/fonts/'
def font(sz, bold=True):
    return ImageFont.truetype(FONT + ('BarlowSemiCondensed-SemiBold.ttf' if bold else 'BarlowSemiCondensed-Regular.ttf'), sz)

PPB = 44  # px per block, top-down
SHAPES = [
    ('Sproutling: Seedling Hop', 'circle, r 1.5 blocks (24 small cubes)', 'wind-up 1,000 ms', T.Shape('circle', r=1.5), (4.6, 4.0)),
    ('Cinderhound: Ember Lunge', 'rectangle 6 x 1.5 blocks, from its middle', 'wind-up 800 ms', T.Shape('rect', ox=-3.0, length=6.0, width=1.5), (7.6, 3.0)),
    ('Brambleback: Bramble Roll', 'rectangle 8 x 2 blocks, from its middle', 'wind-up 1,000 ms', T.Shape('rect', ox=-4.0, length=8.0, width=2.0), (9.6, 3.4)),
]
COLS = [(0.0, False, '0%: wind-up starts'), (0.5, False, '50% filled'), (0.9, True, '90%: final 150 ms flash'), (1.0, True, '100%: hit lands')]

def sand_bg(w, h):
    cap = Image.open(os.path.join(HERE, 'capture_grounds_main_28b74cb.png')).convert('RGB')
    tile = cap.crop((100, 620, 400, 700))
    out = Image.new('RGB', (w, h))
    tw, th = tile.size
    for y in range(0, h, th):
        for x in range(0, w, tw):
            t = tile
            if (x // tw) % 2: t = t.transpose(Image.FLIP_LEFT_RIGHT)
            if (y // th) % 2: t = t.transpose(Image.FLIP_TOP_BOTTOM)
            out.paste(t, (x, y))
    return out.convert('RGBA')

def stone_bg(w, h):
    """training-grounds stone ring, darkened to stand in for dungeon stone (no dungeon yet)"""
    cap = Image.open(os.path.join(HERE, 'capture_grounds_main_28b74cb.png')).convert('RGB')
    tile = cap.crop((0, 440, 70, 540))
    out = Image.new('RGB', (w, h))
    tw, th = tile.size
    for y in range(0, h, th):
        for x in range(0, w, tw):
            t = tile
            if (x // tw) % 2: t = t.transpose(Image.FLIP_LEFT_RIGHT)
            if (y // th) % 2: t = t.transpose(Image.FLIP_TOP_BOTTOM)
            out.paste(t, (x, y))
    a = np.asarray(out).astype(float)
    lum = a.mean(axis=2, keepdims=True)
    a = lum * 0.42 + (a - lum) * 0.5   # darker, less colour
    a = a * np.array([0.98, 0.97, 1.0])
    return Image.fromarray(np.clip(a, 0, 255).astype('uint8'), 'RGB').convert('RGBA')

def sheet(kind, stripes=False):
    label_w = 250
    gap = 14
    head = 124
    col_w = int(9.6 * PPB) + 20
    row_hs = [int(s[4][1] * PPB) + 20 for s in SHAPES]
    W = label_w + 4 * col_w + 5 * gap
    H = head + sum(row_hs) + 4 * gap + 40
    bg = sand_bg(W, H) if kind == 'sand' else stone_bg(W, H)
    # darken the header band slightly for text
    d = ImageDraw.Draw(bg, 'RGBA')
    d.rectangle([0, 0, W, head - 8], fill=(20, 17, 15, 215))
    title = 'Ember ground telegraphs v1 (EMB-16): ' + ('training grounds sand' if kind == 'sand' else 'dark stone (stand-in, no dungeon yet)')
    d.text((20, 12), title, font=font(30), fill=(255, 244, 220, 255))
    sub = 'Top-down, %d px per block. Fill grows from the origin to the edge, linear in time. Wind-ups: content proposal, per spring-enemy-attack-specs.md. %s' % (PPB, 'With diagonal stripes.' if stripes else 'No stripes: the double edge carries the outline.')
    d.text((20, 52), sub, font=font(19, False), fill=(236, 228, 214, 255))
    y = head
    for (name, desc, wind, sh, (bw, bh)), rh in zip(SHAPES, row_hs):
        d.text((18, y + rh / 2 - 34), name, font=font(22), fill=(20, 17, 15, 255), stroke_width=3, stroke_fill=(255, 244, 220, 255))
        d.text((18, y + rh / 2 - 6), desc, font=font(17, False), fill=(20, 17, 15, 255), stroke_width=3, stroke_fill=(255, 244, 220, 255))
        d.text((18, y + rh / 2 + 16), wind, font=font(17, False), fill=(20, 17, 15, 255), stroke_width=3, stroke_fill=(255, 244, 220, 255))
        for i, (p, fl, lab) in enumerate(COLS):
            x = label_w + gap + i * (col_w + gap)
            g, pb, sz = T.topdown_grid((bw, bh), PPB, (-bw / 2, -bh / 2))
            im = T.render(g, pb, sz, [sh], p, flash=fl, stripes=stripes)
            bg.alpha_composite(im, (int(x + (col_w - sz[0]) / 2), int(y + (rh - sz[1]) / 2)))
            if y == head:
                tw = d.textlength(lab, font=font(21))
                d.text((x + (col_w - tw) / 2, head - 30), lab, font=font(21), fill=(255, 210, 122, 255))
        y += rh + gap
    foot = 'Origin of each fill: circle = its centre; rectangles = the creature\'s middle (left end). Outline shown from the start of the wind-up.'
    d.text((20, H - 32), foot, font=font(18, False), fill=(20, 17, 15, 255), stroke_width=3, stroke_fill=(255, 244, 220, 255))
    return bg.convert('RGB')

if __name__ == '__main__':
    kind = sys.argv[1]
    stripes = '--stripes' in sys.argv
    outs = [a for a in sys.argv[2:] if not a.startswith('--')]
    out = outs[0] if outs else os.path.join(HERE, '..', 'review', 'telegraphs_%s_sheet.png' % kind)
    sheet(kind, stripes).save(out)
    print(out)
