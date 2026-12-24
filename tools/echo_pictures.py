#!/usr/bin/env python3
"""Cuts the pictures of the Echoes' wheel (#486) from the storyboards: one
panel for each Echo, named by its id in data/echoes/echoes.json.

    python3 tools/echo_pictures.py

It needs Pillow, with WebP. It writes cmd/emberkeep/art/echoes/*.jpg; the
same boards give the same pictures. A new board: change PANELS.
"""
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
BOARDS = ROOT / "docs" / "storyboards" / "art"
OUT = ROOT / "cmd" / "emberkeep" / "art" / "echoes"

SIZE = (300, 180)  # of a picture
# The middle and the width of what is kept, in the board's pixels: close
# round the keeper, whose shape must be read on a small tile.
PANELS = {
    "echoes-1": {
        "sprout_hop": (730, 692, 420), "puppy_pounce": (1655, 700, 440),
        "mud_pie": (730, 1140, 440), "ptoo": (1660, 1130, 440),
        "roly_poly": (735, 1585, 400), "grow_up": (1660, 1578, 440),
    },
    "echoes-2": {
        "watering_time": (735, 330, 440), "petal_twirl": (1655, 340, 440),
        "granny_hug": (728, 778, 440), "grumpy_stomp": (1655, 775, 440),
    },
}


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    for board, panels in PANELS.items():
        with Image.open(BOARDS / f"{board}.webp") as f:
            picture = f.convert("RGB")
        for name, (x, y, wide) in panels.items():
            tall = wide * SIZE[1] / SIZE[0]
            box = (round(x - wide / 2), round(y - tall / 2), round(x + wide / 2), round(y + tall / 2))
            picture.crop(box).resize(SIZE, Image.LANCZOS).save(OUT / f"{name}.jpg", quality=84, optimize=True)


if __name__ == "__main__":
    main()
