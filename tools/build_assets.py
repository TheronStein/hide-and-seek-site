#!/usr/bin/env python3
# tools/build_assets.py
# System: hns-site
# Copies and converts the game's art, fonts and clips from the Godot repo (read-only) into static/.
"""Build the website's static assets from the Hide and Seek Godot project.

The Godot repo is only read. Everything is written under ``static/`` in this
repo, so a rebuild is reproducible and the generated files are committed.

Run from the repo root inside a shell that has Pillow, fontTools and brotli,
plus ``ffmpeg`` on PATH::

    nix shell --impure --expr 'with import <nixpkgs> {}; python3.withPackages
        (p: [p.pillow p.fonttools p.brotli])' -c python3 tools/build_assets.py [--skip-video]
"""

from __future__ import annotations

import argparse
import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

from fontTools import subset
from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
STATIC = ROOT / "static"
GAME = Path(os.environ.get("HNS_GAME", ROOT.parent / "hns"))
ART = GAME / "art"

# Cell order of assets/portraits/cast.png (scripts/art.gd MODELS, 8 columns of 256 px).
CAST_ORDER = [
    "crash", "blazer", "guardian", "illusionist", "rocketeer", "teleporter",
    "hunter", "scouter", "berserker", "terminator", "polymorphist", "tactician",
    "hunter_chain", "chicken", "pig", "lost_soul", "minotaur", "raven",
]
CAST_CELL = 256
CAST_COLUMNS = 8
CLASSES = CAST_ORDER[:12]
FORMS = ["chicken", "pig", "lost_soul", "minotaur"]

# assets/hud/faces.png: one 48 px row per class (Catalog.ids() order), poses neutral, left, right, hurt, attack.
FACE = 48
FACE_POSES = [0, 4]

# 1600x900 screenshots carry the Classic status bar from y≈750 down; crop above it.
HUD_TOP = 740

# Map id on the site -> screenshot in art/. Display names come from the Godot README.
MAP_SHOTS = {
    "cinderwick": "tarnhill", "ashford": "ashford", "ashworks": "skyway",
    "perihelion": "orbital", "fogbound": "baybridge", "midway": "midway",
    "sunspire": "sunspire", "crownfall": "kingsward", "terminal": "terminal",
    "campus": "university", "mansion": "blackthorn", "cay": "cay",
    "gilded-quay": "bellmarket", "ironpass": "ironpass", "redlight": "redlight",
    "hq": "hud-seeker", "parallax": "duality", "deathrow": "lantern-block",
}
# Extra views shown in a map's detail panel (all 1600x900).
EXTRA_SHOTS = [
    "sunspire-village", "sunspire-boat", "sunspire-queen", "sunspire-drain", "sunspire-falls",
    "university-roofs", "university-gallery", "university-garage", "university-stadium",
    "terminal-cafe", "terminal-cabin", "blackthorn-library", "star-maze",
    "redlight-rivals", "redlight-laundry", "redlight-office", "starloop", "starloop-bowl",
    "ashford-reserve",
]
# Feature pictures used whole (UI screens, HUD views), longest side 1280 and 720.
FEATURES = [
    "hud-hider", "hud-seeker", "workshop", "workshop-3d", "multiplayer", "smoke-screen",
    "swimming", "ashworks", "forms", "class-selection",
]

FONTS = {
    "russo-one": "RussoOne-Regular.ttf",
    "audiowide": "Audiowide-Regular.ttf",
    "black-ops-one": "BlackOpsOne-Regular.ttf",
    "barlow-condensed-bold": "BarlowCondensed-Bold.ttf",
}
# Basic Latin, Latin-1, dashes, quotes, bullet, ellipsis, arrows, multiplication sign.
UNICODES = "U+0020-007E,U+00A0-00FF,U+2013-2014,U+2018-201D,U+2022,U+2026,U+2190-2193,U+00D7"


def out(rel: str) -> Path:
    """Return a path under static/, creating its directory."""
    path = STATIC / rel
    path.parent.mkdir(parents=True, exist_ok=True)
    return path


def save_webp(img: Image.Image, rel: str, width: int | None = None, quality: int = 78) -> None:
    """Resize to ``width`` (keeping aspect) and save as WebP under static/."""
    if width and img.width > width:
        img = img.resize((width, round(img.height * width / img.width)), Image.LANCZOS)
    img.save(out(rel), "WEBP", quality=quality, method=4)


def screenshot(name: str, crop_hud: bool) -> Image.Image:
    img = Image.open(ART / f"{name}.webp").convert("RGB")
    if crop_hud and img.size == (1600, 900):
        img = img.crop((0, 0, 1600, HUD_TOP))
    return img


def build_key_art() -> None:
    title = Image.open(GAME / "assets/titlepic.png").convert("RGB")
    for width in (960, 1672):
        save_webp(title, f"img/key-art-{width}.webp", width, quality=80)
    # Open Graph card: 1200x630 cover crop, kept as JPEG for every unfurler.
    scale = 1200 / title.width
    card = title.resize((1200, round(title.height * scale)), Image.LANCZOS)
    top = (card.height - 630) // 2
    card.crop((0, top, 1200, top + 630)).save(out("img/og.jpg"), "JPEG", quality=84, optimize=True)


def build_wordmark() -> None:
    """Spell HIDE AND SEEK in the HUD's Kiln glyphs with the menu's ice tint (scripts/menu_art.gd)."""
    atlas = Image.open(GAME / "assets/hud/hns.png").convert("RGBA")
    regions = json.loads((GAME / "assets/hud/hns.json").read_text())
    glyphs, pen = [], 0
    for letter in "hide and seek":
        if letter == " ":
            pen += 6
            continue
        x, y, w, h = regions["hnsfont" + letter]
        glyphs.append((atlas.crop((x, y, x + w, y + h)), pen))
        pen += w + 1
    width, height = pen - 1, 12
    mask = Image.new("RGBA", (width, height))
    for glyph, at in glyphs:
        mask.alpha_composite(glyph, (at, 0))

    def lerp(a, b, t):
        return tuple(a[i] + (b[i] - a[i]) * t for i in range(3))

    def smooth(e0, e1, x):
        t = min(max((x - e0) / (e1 - e0), 0.0), 1.0)
        return t * t * (3 - 2 * t)

    hexc = lambda s: tuple(int(s[i:i + 2], 16) / 255 for i in (0, 2, 4))
    top, accent, deep = hexc("edffff"), hexc("61e6ff"), hexc("107196")
    # One extra row below for the bevel shadow the menu draws 4 px under the title.
    mark = Image.new("RGBA", (width + 1, height + 1))
    shadow = (8, 44, 65)
    src = mask.load()
    dst = mark.load()
    for y in range(height):
        for x in range(width):
            if src[x, y][3] > 25:
                dst[x + 1, y + 1] = (*shadow, 255)
    for y in range(height):
        y64 = (y + 0.5) * 64 / 12
        base = lerp(top, accent, smooth(0, 42, y64))
        base = lerp(base, deep, smooth(35, 60, y64))
        for x in range(width):
            r, _, _, a = src[x, y]
            if a > 25:
                k = 0.31 + 1.07 * r / 255
                dst[x, y] = tuple(min(255, round(c * k * 255)) for c in base) + (a,)
    mark.save(out("img/wordmark.png"), optimize=True)


def build_icons() -> None:
    shutil.copyfile(GAME / "icon.svg", out("img/icon.svg"))
    shutil.copyfile(GAME / "assets/chaoscore.svg", out("img/chaoscore.svg"))
    for size, name in ((32, "favicon-32.png"), (180, "apple-touch-icon.png")):
        subprocess.run(["magick", "-background", "none", str(GAME / "icon.svg"),
                        "-resize", f"{size}x{size}", "-depth", "8", str(out(f"img/{name}"))], check=True)


def build_cast() -> None:
    sheet = Image.open(GAME / "assets/portraits/cast.png").convert("RGBA")
    for name in CLASSES + FORMS:
        i = CAST_ORDER.index(name)
        x, y = (i % CAST_COLUMNS) * CAST_CELL, (i // CAST_COLUMNS) * CAST_CELL
        cell = sheet.crop((x, y, x + CAST_CELL, y + CAST_CELL))
        cell.save(out(f"img/cast/{name}.webp"), "WEBP", quality=86, method=4)
    faces = Image.open(GAME / "assets/hud/faces.png").convert("RGBA")
    strip = Image.new("RGBA", (FACE * len(FACE_POSES), FACE * len(CLASSES)))
    for row in range(len(CLASSES)):
        for col, pose in enumerate(FACE_POSES):
            face = faces.crop((pose * FACE, row * FACE, (pose + 1) * FACE, (row + 1) * FACE))
            strip.paste(face, (col * FACE, row * FACE))
    strip.save(out("img/faces.webp"), "WEBP", lossless=True, method=4)


def build_hud() -> None:
    atlas = Image.open(GAME / "assets/hud/hns.png").convert("RGBA")
    regions = json.loads((GAME / "assets/hud/hns.json").read_text())
    for key, name in (("hudradar", "radar"), ("hudvansh", "vanish"), ("hudafrit", "cinderwing"),
                      ("hudmin", "minotaur")):
        x, y, w, h = regions[key]
        atlas.crop((x, y, x + w, y + h)).save(out(f"img/hud/{name}.png"), optimize=True)


def build_maps() -> None:
    for site_id, shot in MAP_SHOTS.items():
        img = screenshot(shot, crop_hud=True)
        save_webp(img, f"img/maps/{site_id}-640.webp", 640, quality=74)
        save_webp(img, f"img/maps/{site_id}-1280.webp", 1280, quality=76)
    for shot in EXTRA_SHOTS:
        save_webp(screenshot(shot, crop_hud=True), f"img/maps/extra/{shot}.webp", 800, quality=74)


def build_features() -> None:
    for name in FEATURES:
        img = screenshot(name, crop_hud=False)
        save_webp(img, f"img/shots/{name}-1280.webp", 1280, quality=78)
        save_webp(img, f"img/shots/{name}-720.webp", 720, quality=76)


def build_fonts() -> None:
    for name, file in FONTS.items():
        options = subset.Options()
        options.flavor = "woff2"
        options.layout_features = ["kern", "liga"]
        font = subset.load_font(str(GAME / "assets/type" / file), options)
        sub = subset.Subsetter(options)
        sub.populate(unicodes=subset.parse_unicodes(UNICODES))
        sub.subset(font)
        subset.save_font(font, str(out(f"fonts/{name}.woff2")), options)
    # OFL-signs.txt carries the four shipped families in its first four sections.
    lines = (GAME / "assets/type/OFL-signs.txt").read_text().splitlines(keepends=True)
    end = next(i for i, line in enumerate(lines) if line.strip() == "Graduate-Regular.ttf")
    out("fonts/OFL.txt").write_text("".join(lines[:end]).rstrip() + "\n")


def ffmpeg(*args: str) -> None:
    subprocess.run(["ffmpeg", "-y", "-loglevel", "error", *args], check=True)


def build_video() -> None:
    clips = out("clips/x").parent
    # Trailer keeps its sound; it only loads when the visitor presses play.
    ffmpeg("-i", str(ART / "ashworks-preview.mp4"), "-vf", "scale=1280:-2", "-c:v", "libx264",
           "-preset", "slow", "-crf", "27", "-pix_fmt", "yuv420p", "-c:a", "aac", "-b:a", "96k",
           "-movflags", "+faststart", str(clips / "ashworks-preview.mp4"))
    ffmpeg("-ss", "3", "-i", str(ART / "ashworks-preview.mp4"), "-frames:v", "1", "-vf", "scale=1280:-2",
           "-q:v", "4", str(clips / "ashworks-preview.jpg"))
    # Short silent loops.
    for name in ("berserker-leap", "teleport-rifle"):
        ffmpeg("-i", str(ART / f"{name}.mp4"), "-an", "-vf", "scale=960:-2", "-c:v", "libx264",
               "-preset", "slow", "-crf", "26", "-pix_fmt", "yuv420p", "-movflags", "+faststart",
               str(clips / f"{name}.mp4"))
        ffmpeg("-i", str(ART / f"{name}.mp4"), "-frames:v", "1", "-vf", "scale=960:-2", "-q:v", "5",
               str(clips / f"{name}.jpg"))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--skip-video", action="store_true", help="leave static/clips/ as it is")
    args = parser.parse_args()
    if not GAME.is_dir():
        print(f"Godot project not found at {GAME} (set HNS_GAME)", file=sys.stderr)
        return 1
    build_key_art()
    build_wordmark()
    build_icons()
    build_cast()
    build_hud()
    build_maps()
    build_features()
    build_fonts()
    if not args.skip_video:
        build_video()
    return 0


if __name__ == "__main__":
    sys.exit(main())
