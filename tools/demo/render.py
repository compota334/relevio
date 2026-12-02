#!/usr/bin/env python3
"""Render an asciicast v2 file into PNG frames plus an ffmpeg concat list.

render.py <in.cast> <outdir>

The recording is cut at the first pause of IDLE_CUT seconds (the end of the
agent's answer, before record.py types /exit). Shorter pauses are capped at
MAXGAP so the GIF does not sit still. Used by make-gif.sh.
"""
import json, os, sys
import pyte
from PIL import Image, ImageDraw, ImageFont
from fontTools.ttLib import TTFont

src, outdir = sys.argv[1], sys.argv[2]
IDLE_CUT = 8
FPS_MIN_STEP = 1 / 12
MAXGAP = 0.9
HOLD_END = 5.0
SIZE = 15
PAD = 18

lines = open(src).read().splitlines()
head = json.loads(lines[0])
events = [json.loads(l) for l in lines[1:]]
for i in range(len(events) - 1):
    if events[i + 1][0] - events[i][0] >= IDLE_CUT:
        events = events[:i + 1]
        break
else:
    sys.exit("render.py: no %d-second pause marks the end of the answer" % IDLE_CUT)
W, H = head["width"], head["height"]

font = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf", SIZE)
bold = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf", SIZE)
cw = round(font.getlength("M"))
FALLBACK = ["/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
            "/usr/share/fonts/truetype/noto/NotoSansSymbols2-Regular.ttf",
            "/usr/share/fonts/truetype/noto/NotoSansSymbols-Regular.ttf",
            "/usr/share/fonts/truetype/noto/NotoSansMath-Regular.ttf"]
EMOJI = "/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf"
def cmap(p):
    return set(TTFont(p, fontNumber=0).getBestCmap())
MONO_CMAP = cmap("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf")
FB = [(cmap(p), ImageFont.truetype(p, SIZE)) for p in FALLBACK]
EMOJI_CMAP = cmap(EMOJI)
emoji_font = ImageFont.truetype(EMOJI, 109)
_emoji_cache = {}
def emoji_img(ch, h):
    if ch not in _emoji_cache:
        im = Image.new("RGBA", (136, 128), (0, 0, 0, 0))
        ImageDraw.Draw(im).text((0, 0), ch, font=emoji_font, embedded_color=True)
        im = im.crop(im.getbbox())
        r = h / im.height
        _emoji_cache[ch] = im.resize((max(1, round(im.width * r)), h), Image.LANCZOS)
    return _emoji_cache[ch]
def pick(ch, isbold):
    o = ord(ch)
    if o in MONO_CMAP:
        return bold if isbold else font
    for cm, f in FB:
        if o in cm:
            return f
    return None
lh = SIZE + 5
BG = (13, 17, 23)
FG = (201, 209, 217)
NAMED = {
    "black": (72, 79, 88), "red": (255, 123, 114), "green": (63, 185, 80),
    "brown": (210, 153, 34), "yellow": (210, 153, 34), "blue": (88, 166, 255),
    "magenta": (188, 140, 255), "cyan": (57, 197, 207), "white": (177, 186, 196),
    "brightblack": (110, 118, 129), "brightred": (255, 161, 152),
    "brightgreen": (86, 211, 100), "brightyellow": (227, 179, 65),
    "brightblue": (121, 192, 255), "brightmagenta": (210, 168, 255),
    "brightcyan": (86, 212, 221), "brightwhite": (240, 246, 252),
}


def color(c, default):
    if c == "default":
        return default
    if c in NAMED:
        return NAMED[c]
    if len(c) == 6:
        try:
            return tuple(int(c[i:i + 2], 16) for i in (0, 2, 4))
        except ValueError:
            pass
    return default


def draw(screen):
    img = Image.new("RGB", (W * cw + 2 * PAD, H * lh + 2 * PAD), BG)
    d = ImageDraw.Draw(img)
    for y in range(H):
        row = screen.buffer[y]
        for x in range(W):
            ch = row[x]
            fg, bg = color(ch.fg, FG), color(ch.bg, BG)
            if ch.reverse:
                fg, bg = bg, fg
            px, py = PAD + x * cw, PAD + y * lh
            if bg != BG:
                d.rectangle([px, py, px + cw - 1, py + lh - 1], fill=bg)
            data = ch.data.replace("\ufe0f", "")
            if not data.strip():
                continue
            if ch.italics:  # SGR 2 (faint), see DimScreen
                fg = tuple((a + b) // 2 for a, b in zip(fg, BG))
            f = pick(data[0], ch.bold)
            if f is not None:
                d.text((px, py + 2), data, font=f, fill=fg)
            elif ord(data[0]) in EMOJI_CMAP:
                e = emoji_img(data[0], SIZE)
                img.paste(e, (px, py + 3), e)
    return img


os.makedirs(outdir, exist_ok=True)


class DimScreen(pyte.Screen):
    """pyte drops SGR 2 (faint); keep it in the unused italics flag."""
    def select_graphic_rendition(self, *attrs, **kw):
        out, faint, i = [], None, 0
        if not attrs:
            faint = False
        while i < len(attrs):
            a = attrs[i]
            if a in (38, 48) and i + 1 < len(attrs):
                step = {5: 3, 2: 5}.get(attrs[i + 1], 2)
                out.extend(attrs[i:i + step])
                i += step
                continue
            if a == 2:
                faint = True
            else:
                if a in (0, 22):
                    faint = False
                out.append(a)
            i += 1
        if out or not attrs:
            super().select_graphic_rendition(*out, **kw)
        if faint is not None:
            self.cursor.attrs = self.cursor.attrs._replace(italics=faint)


screen = DimScreen(W, H)
stream = pyte.Stream(screen)
frames = []  # (file, duration)
n = 0
for i, (t, _, data) in enumerate(events):
    stream.feed(data)
    nxt = events[i + 1][0] if i + 1 < len(events) else None
    if nxt is not None and nxt - t < FPS_MIN_STEP:
        continue  # batch output that arrives together
    gap = HOLD_END if nxt is None else min(nxt - t, MAXGAP)
    f = os.path.join(outdir, "f%05d.png" % n)
    draw(screen).save(f)
    frames.append((f, max(gap, FPS_MIN_STEP)))
    n += 1

with open(os.path.join(outdir, "list.txt"), "w") as fl:
    for f, dur in frames:
        fl.write("file '%s'\nduration %.3f\n" % (os.path.basename(f), dur))
    fl.write("file '%s'\n" % os.path.basename(frames[-1][0]))  # concat needs the last frame twice
print("frames", n, "seconds", round(sum(d for _, d in frames), 1))
