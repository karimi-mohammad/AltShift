"""Generate the AltShift icon set (10 designs) as PNG (512) + ICO (multi-size) + preview sheet.

Run from the project root:
    python icons/generate_icons.py
"""
import math
import os
import sys

from PIL import Image, ImageDraw, ImageFilter, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
W = 512

SEGOE_B = "C:/Windows/Fonts/segoeuib.ttf"
SEGOE = "C:/Windows/Fonts/segoeui.ttf"
VAZIR_B = "C:/Windows/Fonts/Vazir-Bold.ttf"
BAHN = "C:/Windows/Fonts/bahnschrift.ttf"
CONSOLA = "C:/Windows/Fonts/consolab.ttf"

_font_cache = {}


def font(path, size):
    key = (path, size)
    if key not in _font_cache:
        _font_cache[key] = ImageFont.truetype(path, int(size))
    return _font_cache[key]


# ---------------------------------------------------------------- helpers

def hexc(h, a=255):
    h = h.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), a)


def lerp(a, b, t):
    return a + (b - a) * t


def gradient(size, c1, c2, angle_deg=135.0):
    """Linear gradient RGBA image. angle 0 = left->right, 90 = top->bottom."""
    n = size
    g = Image.new("RGBA", (n, n))
    px = g.load()
    ang = math.radians(angle_deg)
    dx, dy = math.cos(ang), math.sin(ang)
    # projection range across the square
    lo = min(0 * dx + 0 * dy, 0 * dx + n * dy, n * dx + 0 * dy, n * dx + n * dy)
    hi = max(0 * dx + 0 * dy, 0 * dx + n * dy, n * dx + 0 * dy, n * dx + n * dy)
    c1 = hexc(c1)
    c2 = hexc(c2)
    for y in range(n):
        for x in range(n):
            t = ((x * dx + y * dy) - lo) / (hi - lo)
            t = 0.0 if t < 0 else 1.0 if t > 1 else t
            px[x, y] = (int(lerp(c1[0], c2[0], t)), int(lerp(c1[1], c2[1], t)),
                        int(lerp(c1[2], c2[2], t)), 255)
    return g


def mask_round_rect(size, box, radius):
    m = Image.new("L", (size, size), 0)
    d = ImageDraw.Draw(m)
    d.rounded_rectangle(box, radius=radius, fill=255)
    return m


def mask_circle(size, cx, cy, r):
    m = Image.new("L", (size, size), 0)
    ImageDraw.Draw(m).ellipse((cx - r, cy - r, cx + r, cy + r), fill=255)
    return m


def layer_fill(mask, paint):
    """Fill a mask with either an RGBA colour tuple or an RGBA image."""
    if isinstance(paint, Image.Image):
        out = paint.copy()
        out.putalpha(mask)
        return out
    out = Image.new("RGBA", mask.size, paint)
    out.putalpha(Image.composite(Image.new("L", mask.size, 255), Image.new("L", mask.size, 0), mask))
    return out


def comp(dst, src):
    return Image.alpha_composite(dst, src)


def soft_shadow(mask, blur=18, opacity=90, offset=(0, 8), color=(0, 0, 0)):
    sh = Image.new("RGBA", mask.size, (0, 0, 0, 0))
    a = mask.filter(ImageFilter.GaussianBlur(blur))
    a = a.point(lambda v: int(v * opacity / 255.0))
    sh.paste(Image.new("RGBA", mask.size, color + (255,)), (offset[0], offset[1]), a)
    return sh


def scaled(layer, factor, center=None):
    """Return layer scaled by factor around its centre, same canvas size."""
    cx, cy = center or (W / 2, W / 2)
    nw, nh = int(W * factor), int(W * factor)
    small = layer.resize((nw, nh), Image.LANCZOS)
    out = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    out.alpha_composite(small, (int(cx - nw / 2), int(cy - nh / 2)))
    return out


def glyph_mask(path, ch, size, cx, cy):
    """Mask with a single glyph centred at (cx, cy) with cap-height ~ size."""
    m = Image.new("L", (W, W), 0)
    d = ImageDraw.Draw(m)
    f = font(path, size)
    d.text((cx, cy), ch, font=f, fill=255, anchor="mm")
    return m


def text_mask(txt, path, size, cx, cy, tracking=0):
    m = Image.new("L", (W, W), 0)
    d = ImageDraw.Draw(m)
    f = font(path, size)
    if tracking == 0:
        d.text((cx, cy), txt, font=f, fill=255, anchor="mm")
        return m
    # manual tracking: measure each char
    widths = [d.textlength(ch, font=f) for ch in txt]
    total = sum(widths) + tracking * (len(txt) - 1)
    x = cx - total / 2
    for ch, w in zip(txt, widths):
        d.text((x + w / 2, cy), ch, font=f, fill=255, anchor="mm")
        x += w + tracking
    return m


def place_glyph_mask(path, ch, size, cx, cy):
    """Single-glyph mask whose INK bounding box is centred exactly on (cx, cy)."""
    m0 = glyph_mask(path, ch, size, W / 2, W / 2)
    bb = m0.getbbox()
    dx = int(round(cx - (bb[0] + bb[2]) / 2.0))
    dy = int(round(cy - (bb[1] + bb[3]) / 2.0))
    out = Image.new("L", (W, W), 0)
    out.paste(m0, (dx, dy))
    return out


def arc_arrow(d, c, r, width, start_deg, end_deg, head_len, head_half, fill):
    """Arc stroked with its centreline on radius r around c, sweeping clockwise
    (PIL angle convention: 0 = 3 o'clock, increasing clockwise on screen) from
    start_deg to end_deg, and ending in a triangular head aimed along the tangent."""
    box = (c[0] - r - width / 2.0, c[1] - r - width / 2.0,
           c[0] + r + width / 2.0, c[1] + r + width / 2.0)
    d.arc(box, start=start_deg, end=end_deg, fill=fill, width=int(round(width)))
    a = math.radians(end_deg)
    px, py = c[0] + r * math.cos(a), c[1] + r * math.sin(a)
    tx, ty = -math.sin(a), math.cos(a)      # direction of travel (clockwise on screen)
    rx, ry = math.cos(a), math.sin(a)       # outward radial
    tip = (px + tx * head_len, py + ty * head_len)
    b1 = (px + rx * head_half, py + ry * head_half)
    b2 = (px - rx * head_half, py - ry * head_half)
    d.polygon([tip, b1, b2], fill=fill)


def straight_arrow(d, tail, tip, shaft_w, head_len, head_half, fill):
    """Straight arrow from tail to tip; head base is perpendicular to the shaft."""
    dx, dy = tip[0] - tail[0], tip[1] - tail[1]
    L = math.hypot(dx, dy)
    ux, uy = dx / L, dy / L
    nx, ny = -uy, ux
    bx, by = tip[0] - ux * head_len, tip[1] - uy * head_len
    d.line([tail, (bx + ux * 2, by + uy * 2)], fill=fill, width=int(round(shaft_w)))
    r = shaft_w / 2.0
    d.ellipse((tail[0] - r, tail[1] - r, tail[0] + r, tail[1] + r), fill=fill)
    d.polygon([tip, (bx + nx * head_half, by + ny * head_half),
               (bx - nx * head_half, by - ny * head_half)], fill=fill)


def rotate(layer, deg):
    return layer.rotate(deg, resample=Image.BICUBIC, center=(W / 2, W / 2))


def icon_canvas():
    return Image.new("RGBA", (W, W), (0, 0, 0, 0))


def bg_squircle(c1, c2, pad=8, radius=112, angle=135.0):
    mask = mask_round_rect(W, (pad, pad, W - pad, W - pad), radius)
    return layer_fill(mask, gradient(W, c1, c2, angle)), mask


def bg_circle(c1, c2, pad=8, angle=135.0):
    r = (W - 2 * pad) / 2
    mask = mask_circle(W, W / 2, W / 2, r)
    return layer_fill(mask, gradient(W, c1, c2, angle)), mask


def finish(base, glyph_parts):
    """Compose base with glyph layers, each already RGBA; returns final image."""
    out = base.copy()
    for g in glyph_parts:
        out = comp(out, g)
    return out


# ---------------------------------------------------------------- designs
# Each returns a 512 RGBA image.


def _sheen(mask, alpha=26):
    """Glossy top sheen clipped to the tile mask."""
    sheen = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    ImageDraw.Draw(sheen).ellipse((-80, -330, W + 80, 250), fill=(255, 255, 255, alpha))
    sheen.putalpha(Image.composite(sheen.getchannel("A"), Image.new("L", (W, W), 0), mask))
    return sheen


def icon_01_swap(pal=None):
    """Two curved arrows chasing each other (no letters); colour palette from PALS["01"]."""
    pal = pal or PALS["01"][0][2]
    img, mask = bg_squircle(pal["bg"][0], pal["bg"][1], angle=pal.get("bg_angle", 140))
    if pal.get("sheen", 26):
        img = comp(img, _sheen(mask, pal.get("sheen", 26)))
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    ink = hexc(pal["ink"])
    # both arcs sweep clockwise; each head is built on the arc tangent at its end angle
    arc_arrow(d, (256, 256), 130, 34, 200, 335, 78, 56, ink)   # over the top, head down the right side
    arc_arrow(d, (256, 256), 130, 34, 20, 155, 78, 56, ink)    # under the bottom, head up the left side
    img = comp(img, g)
    return img


def icon_01b_swap_straight(pal=None):
    """Straight horizontal exchange arrows; colour palette from PALS["01b"]."""
    pal = pal or PALS["01b"][0][2]
    img, mask = bg_squircle(pal["bg"][0], pal["bg"][1], angle=pal.get("bg_angle", 140))
    if pal.get("sheen", 26):
        img = comp(img, _sheen(mask, pal.get("sheen", 26)))
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    ink = hexc(pal["ink"])
    straight_arrow(d, (134, 206), (392, 206), 34, 92, 62, ink)   # top: left -> right
    straight_arrow(d, (378, 306), (120, 306), 34, 92, 62, ink)   # bottom: right -> left
    img = comp(img, g)
    return img


def icon_02_keycap():
    """Keycap with an exchange glyph."""
    # background: deep navy rounded square
    bgmask = mask_round_rect(W, (8, 8, W - 8, W - 8), 112)
    img = layer_fill(bgmask, gradient(W, "#141B33", "#2B3A66", 160))
    rim = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    ImageDraw.Draw(rim).rounded_rectangle((8, 8, W - 8, W - 8), radius=112, outline=(255, 255, 255, 60), width=4)
    img = comp(img, rim)

    # keycap top (raised): outer bevel + inner top
    key_shadow = mask_round_rect(W, (104, 112, 408, 380), 54)
    img = comp(img, soft_shadow(key_shadow, blur=16, opacity=140, offset=(0, 12)))
    base_m = mask_round_rect(W, (104, 100, 408, 368), 54)
    img = comp(img, layer_fill(base_m, gradient(W, "#7C5CFF", "#E055A8", 140)))
    top_m = mask_round_rect(W, (112, 96, 400, 344), 48)
    img = comp(img, layer_fill(top_m, gradient(W, "#A78BFA", "#F472B6", 140)))
    # highlight line on top edge
    hl = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    ImageDraw.Draw(hl).rounded_rectangle((112, 96, 400, 344), radius=48, outline=(255, 255, 255, 110), width=5)
    img = comp(img, hl)

    # glyph: two opposing chevrons on the keycap
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    white = (255, 255, 255, 255)
    cy = 216
    w = 26
    # upper: right-pointing
    d.line([(176, 176), (236, 176)], fill=white, width=w)
    d.polygon([(300, 176), (252, 148), (252, 204)], fill=white)
    d.line([(236, 176), (262, 176)], fill=white, width=w)
    # lower: left-pointing
    d.line([(336, 256), (276, 256)], fill=white, width=w)
    d.polygon([(212, 256), (260, 228), (260, 284)], fill=white)
    d.line([(276, 256), (250, 256)], fill=white, width=w)
    img = comp(img, g)
    return img


def _blue_tile(c1="#0EA5E9", c2="#2563EB", glow=(125, 211, 252, 60), glow_at=(20, 10, 300, 300)):
    img, _ = bg_squircle(c1, c2, angle=150)
    if glow:
        # soft radial glow top-left
        gl = Image.new("RGBA", (W, W), (0, 0, 0, 0))
        ImageDraw.Draw(gl).ellipse(glow_at, fill=glow)
        gl = gl.filter(ImageFilter.GaussianBlur(60))
        m = mask_round_rect(W, (8, 8, W - 8, W - 8), 112)
        gl.putalpha(Image.composite(gl.getchannel("A"), Image.new("L", (W, W), 0), m))
        img = comp(img, gl)
    return img


def _glyph_pair(ink=(255, 255, 255, 255)):
    """"A" (left) and U+0622 (right) in `ink`, placed by ink box so the margins are symmetric.
    Measured ink boxes: A -> x 80..226, y 173..344;  U+0622 -> x 338..432, y 139..344."""
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    am = place_glyph_mask(BAHN, "A", 240, 153, 258)
    pm = place_glyph_mask(VAZIR_B, "آ", 250, 385, 241)
    fill = Image.new("RGBA", (W, W), hexc(ink) if isinstance(ink, str) else tuple(ink))
    g.paste(fill, (0, 0), am)
    g.paste(fill, (0, 0), pm)
    return g


def icon_03_glyphs(pal=None):
    """Big "A" and U+0622 with a circular swap badge centred in the gap between them."""
    pal = pal or PALS["03"][0][2]
    img = _blue_tile(pal["bg"][0], pal["bg"][1], pal.get("glow", (125, 211, 252, 60)))
    g = _glyph_pair(pal.get("glyph", (255, 255, 255, 255)))
    # badge centred in the gap: left edge of the U+0622 body is x=371, right edge of A at
    # that height is x=193 -> midpoint 282; radius 58 leaves ~31 px of air on each side
    c = (282, 252)
    disc_m = mask_circle(W, c[0], c[1], 58)
    g.paste(Image.new("RGBA", (W, W), hexc(pal.get("badge", "#0F172A"), pal.get("badge_a", 225))), (0, 0), disc_m)
    d = ImageDraw.Draw(g)
    ink = hexc(pal["ink"])
    arc_arrow(d, c, 29, 10, 205, 335, 22, 16, ink)   # upper arc, head down the right side
    arc_arrow(d, c, 29, 10, 25, 155, 22, 16, ink)    # lower arc, head up the left side
    img = comp(img, g)
    return img


def icon_03b_glyphs_pill(pal=None):
    """"A" and U+0622 with straight exchange arrows in a dark vertical pill between them."""
    pal = pal or PALS["03b"][0][2]
    img = _blue_tile(pal["bg"][0], pal["bg"][1], pal.get("glow", (125, 211, 252, 60)))
    g = _glyph_pair(pal.get("glyph", (255, 255, 255, 255)))
    c = (282, 252)
    pill_m = mask_round_rect(W, (c[0] - 42, c[1] - 90, c[0] + 42, c[1] + 90), 42)
    g.paste(Image.new("RGBA", (W, W), hexc(pal.get("badge", "#0F172A"), pal.get("badge_a", 225))), (0, 0), pill_m)
    d = ImageDraw.Draw(g)
    ac = hexc(pal["ink"])
    straight_arrow(d, (c[0] - 20, c[1] - 34), (c[0] + 28, c[1] - 34), 11, 22, 19, ac)   # top: -> (towards U+0622)
    straight_arrow(d, (c[0] + 20, c[1] + 34), (c[0] - 28, c[1] + 34), 11, 22, 19, ac)   # bottom: <- (towards A)
    img = comp(img, g)
    return img


def icon_04_lightning():
    """Bolt inside a ring (quick toggle)."""
    img, _ = bg_squircle("#111827", "#1F2937", angle=160)
    # glowing ring
    ring = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    dr = ImageDraw.Draw(ring)
    dr.ellipse((84, 84, 428, 428), outline=(245, 158, 11, 255), width=22)
    glowring = ring.filter(ImageFilter.GaussianBlur(14))
    img = comp(img, glowring)
    img = comp(img, ring)
    # bolt
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    pts = [(282, 128), (196, 270), (256, 270), (228, 384), (318, 238), (258, 238)]
    d.polygon(pts, fill=(255, 255, 255, 255))
    img = comp(img, g)
    return img


def icon_05_globe():
    """Globe with meridian lines (language/world)."""
    img, _ = bg_squircle("#0F766E", "#14B8A6", angle=140)
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    white = (255, 255, 255, 255)
    cx, cy, r = 256, 256, 150
    d.ellipse((cx - r, cy - r, cx + r, cy + r), outline=white, width=20)
    # vertical meridians (ellipses)
    for rx in (60, 110):
        d.ellipse((cx - rx, cy - r, cx + rx, cy + r), outline=white, width=18)
    # horizontal parallels
    d.line([(cx - r, cy), (cx + r, cy)], fill=white, width=18)
    d.arc((cx - r, cy - 110, cx + r, cy + 110), start=0, end=180, fill=white, width=16)
    d.arc((cx - r, cy - 110, cx + r, cy + 110), start=180, end=360, fill=white, width=16)
    # clip glyphs to circle? lines extend slightly; keep inside circle mask
    clip = Image.new("L", (W, W), 0)
    ImageDraw.Draw(clip).ellipse((cx - r + 10, cy - r + 10, cx + r - 10, cy + r - 10), fill=255)
    ga = g.getchannel("A")
    ga = Image.composite(ga, Image.new("L", (W, W), 0), clip)
    g.putalpha(ga)
    img = comp(img, g)
    return img


def icon_06_terminal():
    """Terminal prompt `>_` with a blinking-style cursor."""
    img, _ = bg_squircle("#0B1020", "#1E293B", angle=170)
    # window top bar dots
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    for i, col in enumerate([(248, 113, 113), (250, 204, 21), (74, 222, 128)]):
        d.ellipse((92 + i * 44, 96, 124 + i * 44, 128), fill=col + (255,))
    # divider
    d.line([(72, 156), (440, 156)], fill=(255, 255, 255, 40), width=4)
    # prompt
    white = (226, 232, 240, 255)
    d.line([(118, 232), (196, 286), (118, 340)], fill=(34, 211, 238, 255), width=30, joint="curve")
    # cursor block
    d.rounded_rectangle((250, 314, 380, 356), radius=10, fill=white)
    img = comp(img, g)
    return img


def icon_07_shield_key():
    """Shield + keyhole-ish dot (hotkey protection)."""
    img, _ = bg_squircle("#1E1B4B", "#3730A3", angle=150)
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    white = (255, 255, 255, 255)
    # shield
    pts = [(256, 92), (392, 140), (392, 264), (356, 338), (256, 410), (156, 338), (120, 264), (120, 140)]
    d.polygon(pts, outline=white, fill=None)
    # outline via thick lines
    d.line(pts + [pts[0]], fill=white, width=24, joint="curve")
    # inner: key glyph? put a "K" for key/hotkey
    km = glyph_mask(SEGOE_B, "K", 150, 256, 250)
    g.paste(Image.new("RGBA", (W, W), white), (0, 0), km)
    img = comp(img, g)
    return img


def icon_08_typing():
    """Keyboard rows with a highlighted key."""
    img, _ = bg_squircle("#7C2D12", "#EA580C", angle=140)
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    white = (255, 255, 255, 255)
    # rounded keys in 3 rows
    key_w, key_h, gap = 58, 58, 14
    rows = [4, 4, 3]
    y0 = 150
    for r, n in enumerate(rows):
        total = n * key_w + (n - 1) * gap
        x0 = (W - total) / 2
        for i in range(n):
            x = x0 + i * (key_w + gap)
            y = y0 + r * (key_h + gap)
            fill = (255, 255, 255, 255)
            if r == 1 and i == 1:
                # accent key: convert mark
                d.rounded_rectangle((x, y, x + key_w, y + key_h), radius=14, fill=(254, 240, 138, 255))
                continue
            d.rounded_rectangle((x, y, x + key_w, y + key_h), radius=14, fill=fill)
    # the accent key draws a mini swap arrow in dark
    ax = (W - (4 * key_w + 3 * gap)) / 2 + 1 * (key_w + gap)
    ay = y0 + 1 * (key_h + gap)
    cx, cy = ax + key_w / 2, ay + key_h / 2
    dark = (124, 45, 18, 255)
    d.line([(cx - 16, cy - 8), (cx + 16, cy - 8)], fill=dark, width=7)
    d.polygon([(cx + 20, cy - 8), (cx + 8, cy - 16), (cx + 8, cy)], fill=dark)
    d.line([(cx + 16, cy + 8), (cx - 16, cy + 8)], fill=dark, width=7)
    d.polygon([(cx - 20, cy + 8), (cx - 8, cy), (cx - 8, cy + 16)], fill=dark)
    # space bar
    bar_y = y0 + 3 * key_h + 2 * gap + 10
    d.rounded_rectangle((150, bar_y, W - 150, bar_y + 46), radius=14, fill=(255, 255, 255, 235))
    img = comp(img, g)
    return img


def icon_09_gradient_ring_a():
    """Minimal gradient disc with a single crisp «آ»."""
    img, _ = bg_circle("#FF6A3D", "#FF2D87", angle=150)
    # inner glass ring
    ring = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    ImageDraw.Draw(ring).ellipse((56, 56, 456, 456), outline=(255, 255, 255, 70), width=10)
    img = comp(img, ring)
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    pm = glyph_mask(VAZIR_B, "\u0622", 300, 256, 252)
    g.paste(Image.new("RGBA", (W, W), (255, 255, 255, 255)), (0, 0), pm)
    img = comp(img, g)
    return img


def icon_10_sliders():
    """Two toggle sliders (one on, one off) — direction switch metaphor."""
    img, _ = bg_squircle("#0F172A", "#334155", angle=160)
    g = Image.new("RGBA", (W, W), (0, 0, 0, 0))
    d = ImageDraw.Draw(g)
    # slider 1: track with knob right (on) - teal
    d.rounded_rectangle((104, 150, 408, 226), radius=38, fill=(45, 212, 191, 255))
    d.ellipse((300, 138, 412, 250), fill=(255, 255, 255, 255))
    # slider 2: track with knob left (off) - slate
    d.rounded_rectangle((104, 300, 408, 376), radius=38, fill=(148, 163, 184, 255))
    d.ellipse((92, 288, 204, 400), fill=(255, 255, 255, 255))
    # tiny arrow between
    d.line([(238, 268), (274, 268)], fill=(255, 255, 255, 130), width=10)
    img = comp(img, g)
    return img


# ---------------------------------------------------------------- colourways
# Each entry: (suffix, label, palette). Suffix "" is the original colourway.
PALS = {
    "01": [
        ("", "indigo",         {"bg": ("#5B5BF6", "#9B3FE8"), "ink": "#FFFFFF"}),
        ("-sunset", "sunset",  {"bg": ("#F97316", "#DB2777"), "ink": "#FFFFFF"}),
        ("-emerald", "emerald", {"bg": ("#10B981", "#0F766E"), "ink": "#FFFFFF"}),
        ("-midnight", "midnight", {"bg": ("#0F172A", "#334155"), "ink": "#38BDF8"}),
        ("-gold", "gold",      {"bg": ("#F59E0B", "#B45309"), "ink": "#FFFFFF", "sheen": 34}),
        ("-ocean", "ocean",    {"bg": ("#0EA5E9", "#2563EB"), "ink": "#FFFFFF"}),
    ],
    "01b": [
        ("", "indigo",         {"bg": ("#5B5BF6", "#9B3FE8"), "ink": "#FFFFFF"}),
        ("-sunset", "sunset",  {"bg": ("#F97316", "#DB2777"), "ink": "#FFFFFF"}),
        ("-emerald", "emerald", {"bg": ("#10B981", "#0F766E"), "ink": "#FFFFFF"}),
        ("-midnight", "midnight", {"bg": ("#0F172A", "#334155"), "ink": "#38BDF8"}),
        ("-gold", "gold",      {"bg": ("#F59E0B", "#B45309"), "ink": "#FFFFFF", "sheen": 34}),
        ("-ocean", "ocean",    {"bg": ("#0EA5E9", "#2563EB"), "ink": "#FFFFFF"}),
    ],
    "03": [
        ("", "blue",           {"bg": ("#0EA5E9", "#2563EB"), "ink": "#FFFFFF", "badge": "#0F172A"}),
        ("-violet", "violet",  {"bg": ("#7C3AED", "#4F46E5"), "ink": "#FFFFFF", "badge": "#1E1B4B", "glow": (196, 181, 253, 70)}),
        ("-rose", "rose",      {"bg": ("#F43F5E", "#BE123C"), "ink": "#FFFFFF", "badge": "#3B0764", "glow": (253, 164, 175, 70)}),
        ("-emerald", "emerald", {"bg": ("#10B981", "#047857"), "ink": "#FFFFFF", "badge": "#052E2B", "glow": (110, 231, 183, 70)}),
        ("-dark", "dark",      {"bg": ("#111827", "#1F2937"), "ink": "#F8FAFC", "badge": "#F59E0B", "badge_a": 255, "glow": (56, 189, 248, 45)}),
        ("-amber", "amber",    {"bg": ("#F59E0B", "#EA580C"), "ink": "#FFFFFF", "badge": "#1C1917", "glow": (254, 240, 138, 80)}),
    ],
    "03b": [
        ("", "blue",           {"bg": ("#38BDF8", "#4F46E5"), "ink": "#FBBF24", "badge": "#0F172A"}),
        ("-violet", "violet",  {"bg": ("#A78BFA", "#6D28D9"), "ink": "#FDE047", "badge": "#1E1B4B", "glow": (221, 214, 254, 70)}),
        ("-rose", "rose",      {"bg": ("#FB7185", "#9F1239"), "ink": "#FFFFFF", "badge": "#3B0764", "glow": (254, 205, 211, 70)}),
        ("-emerald", "emerald", {"bg": ("#34D399", "#065F46"), "ink": "#FDE047", "badge": "#052E2B", "glow": (167, 243, 208, 70)}),
        ("-dark", "dark",      {"bg": ("#1E293B", "#0F172A"), "ink": "#38BDF8", "badge": "#334155", "glow": (56, 189, 248, 50)}),
        ("-amber", "amber",    {"bg": ("#FBBF24", "#C2410C"), "ink": "#FFFFFF", "badge": "#1C1917", "glow": (254, 240, 138, 80)}),
    ],
}

# colourway families: (family key, icon function, grid columns)
FAMILY_BASE = {"01": "01-swap-arrows", "01b": "01b-swap-straight",
               "03": "03-bilingual-glyphs", "03b": "03b-bilingual-pill"}

FAMILIES = [
    ("01", icon_01_swap),
    ("01b", icon_01b_swap_straight),
    ("03", icon_03_glyphs),
    ("03b", icon_03b_glyphs_pill),
]


def _family(fn, pal):
    return lambda: fn(pal)


DESIGNS = [
    ("01-swap-arrows", icon_01_swap),
    ("01b-swap-straight", icon_01b_swap_straight),
    ("02-keycap", icon_02_keycap),
    ("03-bilingual-glyphs", icon_03_glyphs),
    ("03b-bilingual-pill", icon_03b_glyphs_pill),
    ("04-lightning-ring", icon_04_lightning),
    ("05-globe", icon_05_globe),
    ("06-terminal", icon_06_terminal),
    ("07-shield-key", icon_07_shield_key),
    ("08-typing-keys", icon_08_typing),
    ("09-persian-disc", icon_09_gradient_ring_a),
    ("10-sliders", icon_10_sliders),
]


def save_ico(img, path, sizes=(16, 24, 32, 48, 64, 128, 256)):
    img.save(path, format="ICO", sizes=[(s, s) for s in sizes])


def main():
    png_dir = os.path.join(HERE, "png")
    ico_dir = os.path.join(HERE, "ico")
    os.makedirs(png_dir, exist_ok=True)
    os.makedirs(ico_dir, exist_ok=True)

    only = sys.argv[1:] if len(sys.argv) > 1 else None
    results = []

    # colourway families for the four picks (files: <base><suffix>.png/.ico)
    fam_results = {}
    for key, fn in FAMILIES:
        base = FAMILY_BASE[key]
        cells = []
        for suffix, label, pal in PALS[key]:
            name = base + suffix
            if only and name not in only:
                continue
            img = fn(pal).convert("RGBA")
            img.save(os.path.join(png_dir, name + ".png"), "PNG")
            save_ico(img, os.path.join(ico_dir, name + ".ico"))
            cells.append((base + suffix + "  (" + label + ")", img))
            print("done", name)
        fam_results[key] = cells

    if only:
        return

    # colourway comparison sheets (one per family), plus one overview with all four families
    for key, cells in fam_results.items():
        write_sheet(cells, os.path.join(HERE, "colors-" + key + ".png"), 3)
    board = []
    for key, _ in FAMILIES:
        board.extend(fam_results[key])
    write_sheet(board, os.path.join(HERE, "preview-styles.png"), 6)

    # main preview: default colourway of every design (families already generated above)
    for name, fn in DESIGNS:
        img = fn().convert("RGBA")
        results.append((name, img))
    write_sheet(results, os.path.join(HERE, "preview.png"), 4)


def write_sheet(results, path, cols):
    cell = 256
    pad = 28
    rows = (len(results) + cols - 1) // cols
    sheet_w = pad + cols * (cell + pad)
    sheet_h = pad + rows * (cell + pad + 46) + pad
    sheet = Image.new("RGB", (sheet_w, sheet_h), (24, 26, 36))
    d = ImageDraw.Draw(sheet)
    f = font(SEGOE_B, 22)
    for i, (name, img) in enumerate(results):
        r, c = divmod(i, cols)
        x = pad + c * (cell + pad)
        y = pad + r * (cell + pad + 46)
        # checker-ish tile background alternating light/dark for context
        tile = Image.new("RGB", (cell, cell), (244, 245, 249) if i % 2 == 0 else (18, 20, 30))
        sheet.paste(tile, (x, y))
        thumb = img.resize((cell - 24, cell - 24), Image.LANCZOS)
        sheet.paste(thumb, (x + 12, y + 12), thumb)
        label = name.replace("-", " ")
        d.text((x + cell / 2, y + cell + 22), label, font=f, fill=(235, 237, 245), anchor="mm")
        # show small sizes row
        sx = x + 8
        for s in (16, 24, 32, 48):
            sm = img.resize((s, s), Image.LANCZOS)
            sheet.paste(sm, (sx, y + cell - s - 4), sm)
            sx += s + 8
    sheet.save(path, "PNG")
    print("sheet written", os.path.basename(path), sheet.size)


if __name__ == "__main__":
    main()
