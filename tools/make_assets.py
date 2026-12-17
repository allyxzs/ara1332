#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: ink-blue background, library index cards (cream
fichas with ruled lines, hole and stamp), genre tabs, EN/PT/ES pills.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT, ACCENT2, GOLD = "#2563eb", "#93c5fd", "#fbbf24"
CREAM, INK = (247, 240, 218), (29, 53, 87)


def font(size, bold=False, serif=False):
    names = []
    if serif:
        names = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if bold
                 else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"]
    names += ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
              else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for p in names:
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


CARDS = [
    ("ESS FELD 1987", "Marginalia", "Jonas Feld · 1987 · 100%", "COMPLETE", (29, 111, 66)),
    ("NOV VALE 1998", "The Ink Blue Library", "Marina Vale · 1998 · 100%", "COMPLETE", (29, 111, 66)),
    ("LET RIBE 1974", "Cartas do Farol", "Tomás Ribeiro · 1974 · 100%", "COMPLETE", (29, 111, 66)),
]


def ficha(d, x, y, w, card, lift=0):
    call, title, meta, stamp, scol = card
    y -= lift
    d.rounded_rectangle([x, y, x + w, y + 118], 14, fill=CREAM)
    d.rounded_rectangle([x, y, x + 14, y + 118], 6, fill=hx(ACCENT))
    for i in range(1, 4):
        yy = y + i * 30
        d.line([(x + 14, yy), (x + w - 8, yy)], fill=(216, 200, 160), width=2)
    d.ellipse([x + 26, y + 52, x + 40, y + 66], fill=(7, 20, 38))
    d.text((x + 52, y + 12), call, font=font(16, True), fill=(138, 109, 31))
    d.text((x + 52, y + 36), title, font=font(27, True, serif=True), fill=INK)
    d.text((x + 52, y + 78), meta, font=font(19), fill=(60, 88, 127))
    sw = 128
    d.rounded_rectangle([x + w - sw - 18, y + 70, x + w - 18, y + 102], 6, outline=scol, width=3)
    d.text((x + w - sw - 2, y + 76), stamp, font=font(17, True), fill=scol)


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 20, 38))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(7 + 8 * y / H), int(20 + 16 * y / H), int(38 + 30 * y / H)))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT) + (60,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT2) + (42,))
    # top bar pills
    d.rounded_rectangle([48, 36, 560, 92], 28, fill=(255, 255, 255, 18), outline=(147, 197, 253, 70))
    d.text((72, 50), "ARA 1332 · Literature Archive", font=font(25, True), fill=(234, 242, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(255, 255, 255) if i == 0 else (199, 220, 247))
    d.text((52, 118), "Catalog drawer · index cards", font=font(32, True, serif=True), fill=(240, 247, 255))
    # drawer panel with genre tabs
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255, 255, 255, 14), outline=(147, 197, 253, 60), width=2)
    for i, (lab, hot) in enumerate([("ESSAY · 2", True), ("NOVEL · 2", False), ("POETRY · 1", False)]):
        x = 76 + i * 168
        d.rounded_rectangle([x, 206, x + 152, 250], 10, fill=hx(GOLD) if hot else CREAM)
        d.text((x + 16, 216), lab, font=font(18, True), fill=INK)
    # stacked fichas; middle one lifts over the animation
    ficha(d, 76, 560, 596, CARDS[2])
    ficha(d, 76, 420, 596, CARDS[1], lift=int(26 * t))
    ficha(d, 76, 280, 596, CARDS[0])
    # side KPI cards
    cards = [("UNIQUE WORKS", "7"), ("DUPLICATES", "1"), ("AVG. COMPLETENESS", "91.3%")]
    for i, (lab, val) in enumerate(cards):
        y = 180 + i * 132
        d.rounded_rectangle([732, y, 1152, y + 112], 28, fill=(255, 255, 255, 16), outline=(147, 197, 253, 60))
        d.text((762, y + 18), lab, font=font(19, True), fill=hx(ACCENT2))
        d.text((762, y + 48), val, font=font(40, True), fill=(255, 255, 255))
    d.rounded_rectangle([732, 576, 1152, 690], 28, fill=(255, 255, 255, 16), outline=(147, 197, 253, 60))
    d.text((762, 594), "SUBJECT INDEX", font=font(19, True), fill=hx(ACCENT2))
    d.text((762, 630), "libraries · memory · sea", font=font(23, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"),
                   save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
