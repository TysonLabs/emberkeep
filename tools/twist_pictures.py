#!/usr/bin/env python3
"""Cuts the pictures of the Twists' choice screen (#477) from the combat
storyboards: one panel for each Twist and mastery, named by its id in
data/weapons/*.json.

    python3 tools/twist_pictures.py              every picture
    python3 tools/twist_pictures.py great-axe    those of one weapon

It needs Pillow, with WebP. It writes cmd/emberkeep/art/twists/*.jpg; the
same boards give the same pictures. A later weapon's panels are in a file of
its own, tools/twists/<weapon>.json, with what the four lists below have for
the first four (docs/weapons.md):

    {"rows": [184, 592, 1000, 1409],
     "panels": [["fork", 1, "slosh", 3], …],
     "mastery": ["the_biggest_spoon", 494]}

A mastery whose panel does not start at 1053 has its top as a third value.
"""
import json
import sys
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
BOARDS = ROOT / "docs" / "storyboards" / "art"
OUT = ROOT / "cmd" / "emberkeep" / "art" / "twists"

SIZE = (440, 290)  # what is kept of a panel, in pixels
COLUMNS = (38, 503, 968, 1433)  # the left of each of a board's four panels
WIDE, TALL = 448, 295
# The top of a board's rows, one for each of the levels 3, 5, 7 and 9.
ROWS = {
    "sword-shield": (184, 619, 1052, 1486),
    "bow": (184, 619, 1052, 1486),
    "fire-staff": (184, 592, 1000, 1409),
    "ember-censer": (184, 592, 1026, 1460),
}
# The panel (from 0) that shows each choice best.
PANELS = {
    "sword-shield": (("aftershock", 1, "low_wall", 2), ("umbrella", 1, "boing", 3), ("come_here", 0, "hurrah", 3), ("spinning_top", 1, "giant_swing", 3)),
    "bow": (("following_cloud", 1, "downpour", 3), ("parting_gift", 1, "eagle_hop", 2), ("boomerangs", 0, "fan_of_five", 3), ("ricochet", 1, "light_path", 3)),
    "fire-staff": (("creeping_fire", 1, "popcorn", 3), ("hoop", 1, "rocket", 2), ("fire_curtain", 1, "fuse", 3), ("three_little_fires", 0, "snowball_effect", 3)),
    "ember-censer": (("walking_ring", 1, "late_bloom", 3), ("pass_it_on", 0, "pocket_ember", 3), ("pop", 1, "keep_warm", 3), ("giggle_smoke", 1, "pea_soup", 2)),
}
# The masteries: the right one of the two big panels at the foot of the
# weapon's second board, and how tall it is there.
MASTERIES = {
    "sword-shield": ("the_whole_keep", 600),
    "bow": ("encore", 600),
    "fire-staff": ("star_family", 494),
    "ember-censer": ("good_morning", 494),
}


def later():
    """Adds the later weapons' own files to the lists."""
    for path in sorted((ROOT / "tools" / "twists").glob("*.json")):
        w = json.loads(path.read_text())
        ROWS[path.stem], PANELS[path.stem], MASTERIES[path.stem] = w["rows"], w["panels"], w["mastery"]


def keep(board, box, name):
    """Writes the middle of a box of a board, in SIZE's shape."""
    x, y, w, h = box
    cut = min(w, h * SIZE[0] / SIZE[1])
    x += (w - cut) / 2
    tall = cut * SIZE[1] / SIZE[0]
    y += (h - tall) / 2
    piece = board.crop((round(x), round(y), round(x + cut), round(y + tall)))
    piece.resize(SIZE, Image.LANCZOS).save(OUT / f"{name}.jpg", quality=84, optimize=True)


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    later()
    only = sys.argv[1:]
    for weapon, rows in PANELS.items():
        if only and weapon not in only:
            continue
        with Image.open(BOARDS / f"{weapon}-twists.webp") as f:
            board = f.convert("RGB")
        for top, (a, ap, b, bp) in zip(ROWS[weapon], rows):
            keep(board, (COLUMNS[ap], top, WIDE, TALL), a)
            keep(board, (COLUMNS[bp], top, WIDE, TALL), b)
        name, tall, *top = MASTERIES[weapon]  # its top, when it is not 1053: a board with one row more
        with Image.open(BOARDS / f"{weapon}-skills-2.webp") as f:
            keep(f.convert("RGB"), (968, top[0] if top else 1053, 914, tall), name)


if __name__ == "__main__":
    main()
