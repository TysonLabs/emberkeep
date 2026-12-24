#!/usr/bin/env python3
"""Cuts the pictures of the Codex's found mixes and Echoes (#483) from the
combat storyboards: one panel for each, named by the entry's id in
data/codex/mixes/*.json and echoes.json.

    python3 tools/codex_pictures.py

It needs Pillow, with WebP. It writes cmd/emberkeep/art/codex/*.jpg; the
same boards give the same pictures. Mixes 15 to 20 have no panel yet: their
page shows the two skills instead. A new board: add its panels to PANELS.
"""
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
BOARDS = ROOT / "docs" / "storyboards" / "art"
OUT = ROOT / "cmd" / "emberkeep" / "art" / "codex"

SIZE = (576, 380)
BIG = (606, 399)  # a panel of a row of three
SMALL = (451, 297)  # a panel of a row of four
# Each board's panels: the entry, the panel's left and top, and its size.
PANELS = {
    "mixes-1": [("golden_arrow", 1277, 183, BIG), ("smoke_ring", 1277, 720, BIG), ("fire_whirl", 1277, 1256, BIG)],
    "mixes-2": [("rolling_fire", 1277, 183, BIG), ("pop_goes_the_cloud", 1277, 694, BIG), ("special_delivery", 1277, 1230, BIG)],
    "mixes-3": [
        ("the_long_slide", 37, 199, SMALL), ("bowling", 502, 199, SMALL), ("the_giant_snowball", 967, 199, SMALL), ("the_ghost_parade", 1432, 199, SMALL),
        ("ding_a_zap", 37, 665, SMALL), ("the_garden_fence", 502, 665, SMALL), ("room_service", 967, 665, SMALL), ("rocket_boot", 1432, 665, SMALL),
    ],
    "echoes-1": [
        ("sprout_hop", 502, 561, SMALL), ("puppy_pounce", 1432, 561, SMALL), ("mud_pie", 502, 996, SMALL), ("ptoo", 1432, 996, SMALL),
        ("roly_poly", 502, 1431, SMALL), ("grow_up", 1432, 1431, SMALL),
    ],
    "echoes-2": [("watering_time", 502, 187, SMALL), ("petal_twirl", 1432, 187, SMALL), ("granny_hug", 502, 622, SMALL), ("grumpy_stomp", 1432, 622, SMALL)],
}


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    for board, panels in PANELS.items():
        with Image.open(BOARDS / f"{board}.webp") as f:
            whole = f.convert("RGB")
        for name, x, y, (w, h) in panels:
            piece = whole.crop((x, y, x + w, y + h)).resize(SIZE, Image.LANCZOS)
            piece.save(OUT / f"{name}.jpg", quality=84, optimize=True)


if __name__ == "__main__":
    main()
