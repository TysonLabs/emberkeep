"""Emberkeep Epic #604 — loot inventory icon review sheet (64x64 icons shown at 3x)."""
import sys, os, shutil
sys.path.insert(0, '/workspace/ek-vfx-design/design/loot/src')
from PIL import Image, ImageDraw
import loot_icons as LI
from loot_ui_sheet import D, hx, S, GOLD, TEXT, DIM, FAINT, HAIR, HAIR_SOFT, RAISED, WELL, RAR, SLATE2

ROOT = '/workspace/ek-vfx-design'
ICON_DIR = ROOT + '/design/icons/loot'

def tile(d, base, x, y, size, icon, border=None):
    d.rr(x, y, size, size, 12, fill=WELL, outline=border or hx('#2E3340'), width=2 if border else 1)
    pad = size * 0.12
    ic = icon.resize((int((size - 2*pad) * S), int((size - 2*pad) * S)), Image.NEAREST)
    base.alpha_composite(ic, (int((x + pad) * S), int((y + pad) * S)))
    d.refresh()

def build():
    W, H = 2400, 1560
    base = Image.new('RGBA', (W*S, H*S), hx('#0B0C10'))
    d = D(base)
    d.title(56, 34, 'EMBERKEEP', 26, GOLD)
    d.title(250, 30, 'Loot Icon Pack', 38, TEXT)
    d.text(56, 84, 'Epic #604  ·  64×64 pixel-art inventory icons  ·  shown at 3× (nearest-neighbour)  ·  individual PNGs in design/icons/loot/', 17, 'Regular', DIM)
    d.rr(W - 56 - 250, 40, 250, 40, 10, fill=hx('#14161C', 230), outline=HAIR)
    d.text(W - 56 - 125, 60, 'Review draft · Dec 25, 2026', 15, 'Medium', GOLD, anchor='mm')

    tiers = LI.TIERS
    n = 6
    left = 56
    gap = 28
    tw = (W - 112 - gap * (n - 1)) / n
    tsize = 192

    def tier_header_row(y):
        for i, (k, label, zone) in enumerate(tiers):
            x = left + i * (tw + gap)
            d.text(x + tw/2, y, f'TIER {i+1}', 12, 'Bold', GOLD, anchor='ma')
            d.text(x + tw/2, y + 18, label, 19, 'SemiBold', TEXT, anchor='ma')
            d.text(x + tw/2, y + 44, zone, 14, 'Regular', FAINT, anchor='ma')

    # section A: accessories
    y = 130
    d.text(left, y, 'A', 18, 'Bold', GOLD)
    d.text(left + 24, y, 'ACCESSORIES · AMULETS & RINGS ACROSS THE 6 MATERIAL TIERS', 16, 'SemiBold', TEXT)
    tier_header_row(y + 36)
    for r, (prefix, fn, rowname) in enumerate([('amulet', LI.amulet, 'AMULET'), ('ring', LI.ring, 'RING')]):
        ry = y + 108 + r * (tsize + 70)
        for i, (k, label, zone) in enumerate(tiers):
            x = left + i * (tw + gap)
            icon = fn(k).im.resize((64, 64), Image.NEAREST)
            tile(d, base, x + (tw - tsize)/2, ry, tsize, icon)
            d.text(x + tw/2, ry + tsize + 10, f'{label} {rowname.title()}', 16, 'SemiBold', TEXT, anchor='ma')
            d.text(x + tw/2, ry + tsize + 32, f'{prefix}_{k}_64.png', 12, 'Regular', FAINT, anchor='ma')

    # section B + C
    y2 = y + 108 + 2 * (tsize + 70) + 16
    d.line([(left, y2 - 14), (W - left, y2 - 14)], hx('#232734'), 1)
    d.text(left, y2, 'B', 18, 'Bold', GOLD)
    d.text(left + 24, y2, '6-ZONE CRAFTING MATERIALS', 16, 'SemiBold', TEXT)
    msize = 168
    for i, (k, fn_, label, zone) in enumerate(LI.MATS):
        x = left + i * (tw + gap)
        icon = Image.open(os.path.join(ICON_DIR, k + '_64.png')).convert('RGBA')
        ry = y2 + 40
        tile(d, base, x + (tw - msize)/2, ry, msize, icon)
        d.text(x + tw/2, ry + msize + 10, label, 16, 'SemiBold', TEXT, anchor='ma')
        d.text(x + tw/2, ry + msize + 32, zone, 13, 'Regular', FAINT, anchor='ma')
        d.text(x + tw/2, ry + msize + 50, f'{k}_64.png', 12, 'Regular', FAINT, anchor='ma')

    # section C utility
    y3 = y2 + 40 + msize + 76 + 16
    d.line([(left, y3 - 14), (W - left, y3 - 14)], hx('#232734'), 1)
    d.text(left, y3, 'C', 18, 'Bold', GOLD)
    d.text(left + 24, y3, 'UTILITY · SALVAGE, ARMOR STAND DISPLAY & RARITY BADGES', 16, 'SemiBold', TEXT)
    items = [('utility_salvage_hammer', 'Salvage Hammer', 'Turns extra gear into materials', None),
             ('utility_armor_stand', 'Armor Stand Display', 'Shows gear at the Home Keep', None)]
    for k, nm, col in LI.RARITY:
        items.append((f'rarity_badge_{k}', f'{nm} Badge', {'common': 'White #E6EAF2', 'uncommon': 'Emerald #3CD070', 'rare': 'Sky Blue #4BA3FF', 'epic': 'Royal Purple #A56BFF', 'legendary': 'Hearth-Gold #F5C451'}[k], hx(col)))
    m = len(items)
    uw = (W - 112 - gap * (m - 1)) / m
    usize = 150
    for i, (k, nm, sub, border) in enumerate(items):
        x = left + i * (uw + gap)
        icon = Image.open(os.path.join(ICON_DIR, k + '_64.png')).convert('RGBA')
        ry = y3 + 40
        tile(d, base, x + (uw - usize)/2, ry, usize, icon, border)
        d.text(x + uw/2, ry + usize + 10, nm, 16, 'SemiBold', border or TEXT, anchor='ma')
        d.text(x + uw/2, ry + usize + 32, sub, 13, 'Regular', DIM, anchor='ma')
        # native size preview
        nx = x + uw/2 - 32
        ny = ry + usize + 56
        d.rr(nx - 6, ny - 6, 76, 76, 8, fill=SLATE2, outline=hx('#2E3340'))
        base.alpha_composite(icon, (int(nx*S), int(ny*S))); d.refresh()
        d.text(x + uw/2, ny + 76, 'native 64×64', 12, 'Regular', FAINT, anchor='ma')

    fy = H - 40
    d.text(left, fy, 'Badge shapes double the colour cue: Common circle · Uncommon shield · Rare diamond · Epic hexagon · Legendary star. Orange #FF8A24 and red #FF5A1F stay reserved for danger.', 15, 'Regular', DIM)
    out = base.resize((W, H), Image.LANCZOS).convert('RGB')
    out.save(ROOT + '/tmp_renders/loot_icons_sheet.png', optimize=True)
    print('saved', out.size, 'bottom of content', ny + 90)

if __name__ == '__main__':
    build()
