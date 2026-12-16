import json, subprocess, sys, os
from PIL import Image, ImageDraw, ImageFont
sys.path.insert(0, '/workspace/ek-emb17-work')
from anim import sample
from keys2 import tele_state
FONT = '/workspace/ek-emb17/cmd/internal/ui/fonts/BarlowSemiCondensed-SemiBold.ttf'
FONT2 = '/workspace/ek-emb17/cmd/internal/ui/fonts/BarlowSemiCondensed-Regular.ttf'

def render_frames(creature, frames, out, W, H, angle, span, middle, lookx, tele, rise=0.3):
    job = {"Creature": creature, "W": W, "H": H, "Angle": angle, "Rise": rise, "Span": span, "Middle": middle, "LookX": lookx, "Frames": frames, "Out": out}
    if tele: job["Telegraph"] = tele
    json.dump(job, open(out + '.json', 'w'))
    subprocess.run(f'/workspace/ek-emb17-bin/render < {out}.json', shell=True, stderr=subprocess.DEVNULL)
    return [Image.open(f'{out}_{i:02d}.png').convert('RGB') for i in range(len(frames))]

def build(creature, keys, defaults, times, labels, windup, tele, out, title, subtitle, views, W=400, H=330, cols=4, tele_x=None, crop=None):
    rows_imgs = []
    for vi, v in enumerate(views):
        frames = []
        for t in times:
            f = sample(keys, t, defaults)
            on, p, fl, a = tele_state(t, windup)
            f.update(TeleOn=on, TeleP=p, TeleFlash=fl, TeleA=a)
            frames.append(f)
        if v.get('follow'):
            for f in frames:
                f['LookX'] = f.get('X', 0) + v.get('follow_dx', 0)
                f['Span'] = v['span']
        ims = render_frames(creature, frames, f'/workspace/ek-emb17-work/tmp_{creature}_{vi}', v.get('W', W), v.get('H', H), v['angle'], v['span'], v['middle'], v['lookx'], tele, v.get('rise', 0.3))
        if v.get('H', H) != H or v.get('W', W) != W:
            ims = [fit(im, W, H) for im in ims]
        if crop:
            ims = [zoom_crop(im, crop) for im in ims]
        rows_imgs.append(ims)
    pad, top, lab_h, gap = 8, 64, 40, 6
    rows = len(times) // cols + (1 if len(times) % cols else 0)
    nrow_views = len(views)
    block_h = nrow_views * H + lab_h
    SW = pad + cols * (W + gap)
    SH = top + rows * (block_h + gap) + 8
    sheet = Image.new('RGB', (SW, SH), (236, 228, 214))
    d = ImageDraw.Draw(sheet)
    d.text((pad + 4, 8), title, font=ImageFont.truetype(FONT, 26), fill=(28, 24, 20))
    d.text((pad + 4, 38), subtitle, font=ImageFont.truetype(FONT2, 17), fill=(60, 52, 44))
    lf = ImageFont.truetype(FONT, 19)
    for i, t in enumerate(times):
        r, c = divmod(i, cols)
        x = pad + c * (W + gap)
        y = top + r * (block_h + gap)
        for vi in range(nrow_views):
            sheet.paste(rows_imgs[vi][i], (x, y + vi * H))
        lab = labels[i]
        d.text((x + 4, y + nrow_views * H + 8), lab, font=lf, fill=(28, 24, 20))
    sheet.save(out)
    return sheet.size

def zoom_crop(im, crop):
    W, H = im.size
    x0, y0, x1, y1 = crop
    c = im.crop((int(x0*W), int(y0*H), int(x1*W), int(y1*H)))
    return c.resize((W, H), Image.LANCZOS)

def fit(im, W, H):
    # centre the view's picture in a W x H cell, padding with the sky/ground edge colours
    o = Image.new('RGB', (W, H), im.getpixel((2, 2)))
    w, h = im.size
    if h < H:
        o.paste(im.crop((0, h-1, w, h)).resize((w, H-h)), (0, h))
    o.paste(im, (0, 0))
    return o
