"""EMB-16 in-game mockup: telegraphs projected onto the ground of the real training-grounds capture
(main 28b74cb, -screenshot -grounds -third -fight). Camera from code: FOV 70 vertical, boom 8,
boomLift 1.2, eye 2.69; on arrival the camera looks at a point 8 ahead and 2 down (pitch -14.04 deg)."""
import math, os
import numpy as np
from PIL import Image, ImageDraw, ImageFont
import telegraph as T

HERE = os.path.dirname(os.path.abspath(__file__))
FONT = '/workspace/ek-ab/cmd/internal/ui/fonts/'
def font(sz, bold=True):
    return ImageFont.truetype(FONT + ('BarlowSemiCondensed-SemiBold.ttf' if bold else 'BarlowSemiCondensed-Regular.ttf'), sz)

W, H = 1280, 720
F = (H / 2) / math.tan(math.radians(35))
PITCH = math.atan2(-2, 8)
PLAYER = (96.5, 8.0, 88.5)   # feet, facing +z

def camera():
    cp, sp = math.cos(PITCH), math.sin(PITCH)
    fwd = np.array([0, sp, cp])
    piv = np.array([PLAYER[0], PLAYER[1] + 2.69 + 1.2, PLAYER[2]])
    return piv - fwd * 8, fwd

def ground_grid(ss=2, floor=8.0):
    cam, fwd = camera()
    cp, sp = math.cos(PITCH), math.sin(PITCH)
    right = np.array([-1.0, 0, 0])
    up = np.cross(right, fwd)  # check orientation below
    if up[1] < 0: up = -up
    xs = (np.arange(W * ss) + 0.5) / ss
    ys = (np.arange(H * ss) + 0.5) / ss
    SX, SY = np.meshgrid(xs, ys)
    dx = (SX - W / 2) / F; dy = (H / 2 - SY) / F
    D = fwd[None, None, :] + dx[..., None] * right + dy[..., None] * up
    t = (floor - cam[1]) / np.minimum(D[..., 1], -1e-6)
    P = cam[None, None, :] + t[..., None] * D
    X, Z = P[..., 0], P[..., 2]
    # blocks per supersampled pixel: finite differences
    px = np.hypot(np.gradient(X, axis=1), np.gradient(Z, axis=1))
    py = np.hypot(np.gradient(X, axis=0), np.gradient(Z, axis=0))
    return (X, Z), np.maximum(px, py), t > 0

def project(p, floor=8.0):
    cam, fwd = camera()
    right = np.array([-1.0, 0, 0]); up = np.cross(right, fwd)
    if up[1] < 0: up = -up
    d = np.array([p[0], floor, p[1]]) - cam
    z = d @ fwd
    return W / 2 + F * (d @ right) / z, H / 2 - F * (d @ up) / z

if __name__ == '__main__':
    import sys
    cap = Image.open(os.path.join(HERE, 'capture_grounds_main_28b74cb.png')).convert('RGBA')
    g, pb, ok = ground_grid()
    print('feet', project((PLAYER[0], PLAYER[2])), 'dummy', project((96.5, 96.5)))
    # world: x grows to screen left (right vector is -x). Use world x,z directly.
    px_, pz = PLAYER[0], PLAYER[2]
    # Cinderhound: ahead-left of the player, lunging toward where the player stood -> line from hound to player
    hx, hz = px_ + 6.4, pz + 5.6
    ang = math.radians(186)  # toward the player's side, passing just ahead of the player  # toward the player, slightly past
    hound = T.Shape('rect', ox=hx, oy=hz, ang=ang, length=6.0, width=1.5)
    # Sproutling circle: under a spot ahead-right of the player
    sprout = T.Shape('circle', ox=px_ - 3.4, oy=pz + 3.8, r=1.5)
    lay = T.render(g, pb, (W, H), [hound, sprout], [0.6, 0.9], flash=[False, True])
    out = cap.copy(); out.alpha_composite(lay)
    d = ImageDraw.Draw(out, 'RGBA')
    # markers for the creatures (no creature models in the game yet): small labelled dots at the origins
    for (x, z, lab, dx, dy) in [(hx, hz, 'Cinderhound (marker)', -14, -8), (px_ - 3.4, pz + 6.0, 'Sproutling (marker)', 14, -8)]:
        sx, sy = project((x, z))
        d.ellipse([sx - 9, sy - 9, sx + 9, sy + 9], fill=(40, 34, 30, 230), outline=(255, 138, 36, 255), width=3)
        tw = d.textlength(lab, font=font(17))
        tx = sx + dx if dx > 0 else sx + dx - tw
        d.text((tx, sy + dy), lab, font=font(17), fill=(255, 244, 220, 255), stroke_width=3, stroke_fill=(20, 17, 15, 255))
    # caption band
    d.rectangle([0, 62, 760, 150], fill=(20, 17, 15, 200))
    d.text((14, 66), 'EMB-16 mockup: ember telegraphs over the real training grounds (main 28b74cb)', font=font(21), fill=(255, 244, 220, 255))
    d.text((14, 94), 'Cinderhound Ember Lunge at 60% (6 x 1.5 blocks). Sproutling Seedling Hop at 90%, flash (r 1.5).', font=font(18, False), fill=(236, 228, 214, 255))
    d.text((14, 118), 'Shapes placed ahead of the player: the feet project to (640, 577), behind the action bar.', font=font(18, False), fill=(255, 210, 122, 255))
    out.convert('RGB').save(sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, '..', 'review', 'telegraphs_ingame_1280x720.png'))
