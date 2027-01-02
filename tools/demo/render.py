#!/usr/bin/env python3
"""Render an asciicast v2 file into PNG frames plus an ffmpeg concat list.

render.py <in.cast> <outdir>

Pauses are capped at MAXGAP so that the GIF does not sit still, except where
record.py says that there is something to read. What the agent takes longer than
WORK seconds to do goes faster. The screen is inside a window with relevio's
colors and its logo, drawn from the same file as everywhere else, and at twice the
size, so that the video is sharp. Used by make-gif.sh.
"""
import json, math, os, re, sys
import pyte
from PIL import Image, ImageDraw, ImageFont
from fontTools.ttLib import TTFont

src, outdir = sys.argv[1], sys.argv[2]
WORK = 9.0      # seconds for each time the agent works
HOLD = {"read": 4.5, "look": 2.2}  # seconds to read an answer, and to see what a key did
FPS_MIN_STEP = 1 / 12
MAXGAP = 0.9
HOLD_END = 5.0
SIZE = 30
PAD = 36      # inside the window
MARGIN = 40   # around it
BAR = 92      # the top of the window, with the logo

with open(src) as f:
    lines = f.read().splitlines()
head = json.loads(lines[0])
events = [json.loads(l) for l in lines[1:]]
# How fast each event goes: 1, or more inside a long wait.
speed, began = [1.0] * len(events), None
for i, (t, kind, name) in enumerate(events):
    if kind == "m" and name == "work":
        began = i
    elif kind == "m" and began is not None:
        fast = max(1.0, (t - events[began][0]) / WORK)
        speed[began:i] = [fast] * (i - began)
        began = None
W, H = head["width"], head["height"]
if any("\ufffd" in e[2] for e in events):
    sys.exit("render.py: the recording has broken letters, and what follows them is out of place. Record again.")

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
def emoji_img(ch):
    if ch not in _emoji_cache:
        im = Image.new("RGBA", (136, 128), (0, 0, 0, 0))
        ImageDraw.Draw(im).text((0, 0), ch, font=emoji_font, embedded_color=True)
        im = im.crop(im.getbbox())
        r = SIZE / im.height
        _emoji_cache[ch] = im.resize((max(1, round(im.width * r)), SIZE), Image.LANCZOS)
    return _emoji_cache[ch]
def pick(ch, isbold):
    o = ord(ch)
    if o in MONO_CMAP:
        return bold if isbold else font
    for cm, f in FB:
        if o in cm:
            return f
    return None
lh = SIZE * 4 // 3
# relevio's dark theme: internal/handoff/panel.go has the colors.
GROUND, LINE, INK, ACCENT = (21, 19, 15), (59, 53, 39), (243, 237, 226), (245, 158, 11)
BG = (28, 26, 20)
FG = (225, 218, 205)
NAMED = {
    "black": (74, 68, 54), "red": (242, 128, 108), "green": (148, 190, 120),
    "brown": (252, 217, 138), "yellow": (252, 217, 138), "blue": (240, 180, 90),
    "magenta": (214, 168, 190), "cyan": (176, 200, 180), "white": (217, 210, 197),
    "brightblack": (163, 156, 140), "brightred": (250, 160, 140),
    "brightgreen": (172, 212, 142), "brightyellow": (255, 228, 160),
    "brightblue": (255, 200, 120), "brightmagenta": (230, 190, 208),
    "brightcyan": (200, 222, 204), "brightwhite": (243, 237, 226),
}
LOGO = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "internal", "handoff", "text", "logo.svg")


def points(d):
    """The lines of an SVG path, for the few commands that the logo has."""
    lines, at = [], (0, 0)
    for cmd, args in re.findall(r"([MHVLCA])([^MHVLCA]*)", d):
        n = [float(x) for x in re.findall(r"-?[0-9.]+", args)]
        if cmd == "M":
            lines.append([(n[0], n[1])])
        elif cmd in "HVL":
            lines[-1].append((n[0], at[1]) if cmd == "H" else (at[0], n[0]) if cmd == "V" else (n[0], n[1]))
            lines[-1] += [(n[k], n[k + 1]) for k in range(2, len(n), 2)]
        elif cmd == "C":
            p = [at] + [(n[k], n[k + 1]) for k in (0, 2, 4)]
            for t in (k / 20 for k in range(1, 21)):
                w = ((1 - t) ** 3, 3 * t * (1 - t) ** 2, 3 * t * t * (1 - t), t ** 3)
                lines[-1].append(tuple(sum(a * q[c] for a, q in zip(w, p)) for c in (0, 1)))
        else:  # the long way round a circle, as in the letter e
            radius, end = n[0], (n[5], n[6])
            mid, half = ((at[0] + end[0]) / 2, (at[1] + end[1]) / 2), math.dist(at, end) / 2
            off = math.sqrt(radius ** 2 - half ** 2) / (2 * half)
            center = (mid[0] + (at[1] - end[1]) * off, mid[1] + (end[0] - at[0]) * off)
            a, b = (math.atan2(p[1] - center[1], p[0] - center[0]) for p in (at, end))
            turn = (a - b) % (2 * math.pi)
            lines[-1] += [(center[0] + radius * math.cos(a - turn * k / 60), center[1] + radius * math.sin(a - turn * k / 60)) for k in range(1, 61)]
        at = lines[-1][-1]
    return lines


def logo(height):
    with open(LOGO, encoding="utf-8") as f:
        svg = f.read()
    k = height * 4 / 68  # drawn large and made small: PIL's lines have no soft edges
    im = Image.new("RGB", (round(282 * k), round(68 * k)), BG)
    pen = ImageDraw.Draw(im)
    place = lambda p: ((p[0] - 4) * k, (p[1] - 6) * k)

    def dot(p, radius, fill):
        x, y = place(p)
        pen.ellipse([x - radius * k, y - radius * k, x + radius * k, y + radius * k], fill=fill)
    for tag in re.findall(r"<(?:path|circle)[^>]*>", svg):
        ink = ACCENT if "{accent}" in tag else INK
        if tag.startswith("<path"):
            for line in points(re.search(r' d="([^"]+)"', tag).group(1)):
                pen.line([place(p) for p in line], fill=ink, width=round(8 * k), joint="curve")
                for p in (line[0], line[-1]):
                    dot(p, 4, ink)
        else:
            cx, cy, radius = (float(re.search(r' %s="([0-9.]+)"' % a, tag).group(1)) for a in ("cx", "cy", "r"))
            if 'fill="none"' in tag:
                dot((cx, cy), radius + 4, ink)
                dot((cx, cy), radius - 4, BG)
            else:
                dot((cx, cy), radius, ink)
    return im.resize((round(im.width / 4), round(im.height / 4)), Image.LANCZOS)


def frame():
    """What is around the screen, the same in every picture."""
    w, h = W * cw + 2 * (PAD + MARGIN), H * lh + 2 * (PAD + MARGIN) + BAR
    img = Image.new("RGB", (w, h), GROUND)
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([MARGIN, MARGIN, w - MARGIN, h - MARGIN], radius=28, fill=BG, outline=LINE, width=3)
    d.line([MARGIN, MARGIN + BAR, w - MARGIN, MARGIN + BAR], fill=LINE, width=3)
    mark = logo(44)
    img.paste(mark, (MARGIN + PAD, MARGIN + (BAR - mark.height) // 2))
    return img


# Drawn and not written: a font leaves a gap between two lines, and a box is then broken.
SIDES = {"│": "ud", "─": "lr", "╭": "dr", "╮": "dl", "╰": "ur", "╯": "ul", "├": "udr", "└": "ur", "┌": "dr", "┐": "dl", "┘": "ul", "┤": "udl"}
BLOCKS = {"█": (0, 0, 1, 1), "▀": (0, 0, 1, .5), "▄": (0, .5, 1, 1), "▌": (0, 0, .5, 1), "▐": (.5, 0, 1, 1)}


def color(c, default):
    if c == "default":
        return default
    if c in NAMED:
        return NAMED[c]
    if len(c) == 6:
        return tuple(int(c[i:i + 2], 16) for i in (0, 2, 4))
    return default


# What is of the person who records, and not of the demo: where the clone is, and the lines about their account.
PLACE = re.compile(r"(?:~|/)\S*/tools/demo/(?=shop-api)")
HOME = os.path.expanduser("~")
PLAN = re.compile(r" · Claude (?:Pro|Max|Ultra|Team|Enterprise).*")
OWN = re.compile(r"weekly limit|usage limit|You've got mail|of your .*limit")


def tidy(screen):
    """The rows as they are shown. The screen itself stays whole: what comes next is written over it."""
    rows = []
    for y in range(H):
        row = [screen.buffer[y][x] for x in range(W)]
        text = "".join(c.data[:1] or " " for c in row)
        if OWN.search(text):
            row = [c._replace(data=" ") for c in row]
        m = PLACE.search(text)
        if m:
            row = row[:m.start()] + [row[m.start()]._replace(data=c) for c in "~/"] + row[m.end():]
            row += [row[-1]._replace(data=" ")] * (W - len(row))
        plan = PLAN.search(text)
        if plan:
            row[plan.start():plan.end()] = [c._replace(data=" ") for c in row[plan.start():plan.end()]]
        rows.append(row)
    # A path can go on in the next row.
    whole = "".join("".join(c.data[:1] or " " for c in row).strip() for row in rows)
    if any(own in whole for own in (HOME, HOME.replace("/", "-") + "-")):
        sys.exit("render.py: a folder of this computer would be in the video. Hide it in tidy(), or record again.")
    return rows


def draw(screen):
    rows = tidy(screen)
    img = FRAME.copy()
    d = ImageDraw.Draw(img)
    for y in range(H):
        for x in range(W):
            ch = rows[y][x]
            fg, bg = color(ch.fg, FG), color(ch.bg, BG)
            if ch.reverse:
                fg, bg = bg, fg
            px, py = MARGIN + PAD + x * cw, MARGIN + BAR + PAD + y * lh
            if bg != BG:
                d.rectangle([px, py, px + cw - 1, py + lh - 1], fill=bg)
            data = ch.data.replace("\ufe0f", "")
            if not data.strip():
                continue
            if ch.italics:  # SGR 2 (faint), see DimScreen
                fg = tuple((a + b) // 2 for a, b in zip(fg, BG))
            if data in BLOCKS:
                a, b, c, e = BLOCKS[data]
                d.rectangle([px + a * cw, py + b * lh, px + c * cw - 1, py + e * lh - 1], fill=fg)
                continue
            if data in SIDES:
                mx, my = px + cw // 2, py + lh // 2
                for side in SIDES[data]:
                    box = {"u": (mx, py, mx + 1, my + 1), "d": (mx, my, mx + 1, py + lh - 1),
                           "l": (px, my, mx + 1, my + 1), "r": (mx, my, px + cw - 1, my + 1)}[side]
                    d.rectangle(box, fill=fg)
                continue
            f = pick(data[0], ch.bold)
            if f is not None:
                d.text((px, py + 3), data, font=f, fill=fg)
            elif ord(data[0]) in EMOJI_CMAP:
                e = emoji_img(data[0])
                img.paste(e, (px, py + 3), e)
    return img


os.makedirs(outdir, exist_ok=True)
FRAME = frame()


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
pending = 0.0  # of the events that no picture was made for
for i, (t, kind, data) in enumerate(events):
    if kind == "o":
        stream.feed(data)
    nxt = events[i + 1][0] if i + 1 < len(events) else None
    if kind == "m":
        gap = HOLD.get(data, 0.0)
    else:
        gap = 0.0 if nxt is None else min((nxt - t) / speed[i], MAXGAP)
    pending += HOLD_END if nxt is None else gap
    if nxt is not None and pending < FPS_MIN_STEP:
        continue  # batch output that arrives together
    f = os.path.join(outdir, "f%05d.png" % len(frames))
    draw(screen).save(f)
    frames.append((f, max(pending, FPS_MIN_STEP)))
    pending = 0.0

with open(os.path.join(outdir, "list.txt"), "w") as fl:
    for f, dur in frames:
        fl.write("file '%s'\nduration %.3f\n" % (os.path.basename(f), dur))
    fl.write("file '%s'\n" % os.path.basename(frames[-1][0]))  # concat needs the last frame twice
print("frames", len(frames), "seconds", round(sum(d for _, d in frames), 1))
