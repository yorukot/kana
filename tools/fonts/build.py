"""Builds the embedded web fonts from the original TTFs (Google Fonts, SIL OFL 1.1).

    pip install fonttools==4.* brotli
    python tools/fonts/build.py <folder with the TTFs>

Each font is cut down to the characters Kana shows. The kana fonts also get
vertical metrics that put the middle of the glyphs in the middle of the line,
because the originals sit 6-10% low, which is plain to see inside a square.
"""
import sys
from pathlib import Path

from fontTools import subset
from fontTools.pens.boundsPen import BoundsPen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

SOURCE = Path(sys.argv[1])
OUTPUT = Path(__file__).parents[2] / "web/src/fonts"
KANA = [*range(0x3041, 0x3097), *range(0x30A1, 0x30FD)]
LATIN = [*range(0x20, 0x7F), 0x2018, 0x2019]

FONTS = {
    "klee-one-kana": ("KleeOne-SemiBold.ttf", KANA + LATIN + [0x3001, 0x3002, 0x300C, 0x300D]),
    "zen-kaku-gothic-kana": ("ZenKakuGothicNew-Medium.ttf", KANA),
    "shippori-mincho-kana": ("ShipporiMincho-SemiBold.ttf", KANA),
    "instrument-sans": (
        "InstrumentSans[wdth,wght].ttf",
        LATIN + [0xA0, 0xB7, 0xD7, 0x2013, 0x2014, 0x201C, 0x201D, 0x2026, 0x2190, 0x2191, 0x2192, 0x2193, 0x2212],
    ),
}


def center(font: TTFont) -> None:
    glyphs, cmap = font.getGlyphSet(), font.getBestCmap()
    middles = []
    for code in [*range(0x3042, 0x3094), *range(0x30A2, 0x30F4)]:
        pen = BoundsPen(glyphs)
        glyphs[cmap[code]].draw(pen)
        middles.append((pen.bounds[1] + pen.bounds[3]) / 2)
    middle = round(sum(middles) / len(middles))
    half = font["head"].unitsPerEm * 11 // 20
    hhea, os2 = font["hhea"], font["OS/2"]
    hhea.ascent = os2.sTypoAscender = os2.usWinAscent = middle + half
    hhea.descent = os2.sTypoDescender = middle - half
    os2.usWinDescent = half - middle
    hhea.lineGap = os2.sTypoLineGap = 0


for name, (file, codes) in FONTS.items():
    font = TTFont(next(p for p in SOURCE.iterdir() if p.name.endswith(file)))
    if "fvar" in font:
        font = instantiateVariableFont(font, {"wdth": 100, "wght": (400, 700)})
    options = subset.Options(layout_features=["kern", "liga", "tnum", "lnum", "mark", "mkmk"], notdef_outline=True)
    cutter = subset.Subsetter(options)
    cutter.populate(unicodes=codes)
    cutter.subset(font)
    if name.endswith("kana"):
        center(font)
    font.flavor = "woff2"
    font.save(OUTPUT / f"{name}.woff2")
    print(name, (OUTPUT / f"{name}.woff2").stat().st_size)
