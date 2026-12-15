#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 707.

Cena: farol de porto à noite, feixe varrendo barcos-checagem.
Dados reais da demo (conferidos com `./bin/ara707 demo`):
score 97/100, title 56, description 139, links 4/2/1, alt 2/3,
sitemap 5 URLs. O GIF anima o feixe girando (12 quadros).
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
W, H = 820, 460


def fonte(tamanho, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    ]
    for nome in nomes:
        if os.path.exists(nome):
            return ImageFont.truetype(nome, tamanho)
    return ImageFont.load_default()


BARCOS = [
    (300, 318, "title 56", "#5fc98a"),
    (452, 352, "description 139", "#5fc98a"),
    (618, 316, "alt 2/3", "#ffd97a"),
    (372, 398, "links 4/2/1", "#5fc98a"),
    (566, 400, "sitemap 5 URLs", "#5fc98a"),
]


def cena(angulo_graus):
    img = Image.new("RGB", (W, H), "#0b1d33")
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(330):
        t = y / 330
        d.line([(0, y), (W, y)], fill=(int(6 + 12 * t), int(16 + 26 * t), int(31 + 44 * t)))
    for i in range(60):
        x = (i * 137) % W
        y = (i * 53) % 210
        d.ellipse([x, y, x + 2, y + 2], fill="#cfe3f2")
    d.ellipse([716, 30, 762, 76], fill="#f7ecc8")
    # feixe girando a partir da lâmpada (118, 104)
    lx, ly = 118, 104
    a = math.radians(angulo_graus)
    for meia, alfa in ((10, 105), (4, 150)):
        a1, a2 = a - math.radians(meia), a + math.radians(meia)
        d.polygon([(lx, ly), (lx + 760 * math.cos(a1), ly + 760 * math.sin(a1)),
                   (lx + 760 * math.cos(a2), ly + 760 * math.sin(a2))],
                  fill=(255, 217, 122, alfa))
    # mar
    d.rectangle([0, 330, W, H], fill="#123a5c")
    for i in range(14):
        x = 16 + i * 60
        y = 356 + (i % 3) * 30
        d.arc([x, y, x + 44, y + 16], 0, 180, fill="#7fb6d9", width=2)
    # farol
    d.polygon([(84, 96), (152, 96), (118, 64)], fill="#c8433c")
    d.rectangle([100, 96, 136, 122], fill="#2b2b2b")
    d.ellipse([106, 98, 130, 122], fill="#ffd97a")
    d.polygon([(98, 122), (138, 122), (148, 344), (88, 344)], fill="#f4ead8")
    d.polygon([(94, 196), (142, 196), (145, 240), (91, 240)], fill="#c8433c")
    d.polygon([(90, 292), (146, 292), (148, 344), (88, 344)], fill="#c8433c")
    d.ellipse([58, 336, 178, 366], fill="#22303d")
    d.text((118, 376), "97/100", font=fonte(30, True), fill="#ffd97a", anchor="ma")
    d.text((118, 412), "farol aceso", font=fonte(15), fill="#cfe3f2", anchor="ma")
    # título
    d.text((196, 34), "ARA 707 · SEO Técnico", font=fonte(30, True), fill="#f4ead8")
    d.text((198, 74), "o farol varre o porto: title, canonical, robots, sitemap",
           font=fonte(16), fill="#b9d2e6")
    # barcos-checagem
    for x, y, rotulo, cor in BARCOS:
        d.polygon([(x, y), (x + 16, y - 34), (x + 16, y)], fill="#f4ead8")
        d.polygon([(x - 34, y + 2), (x + 52, y + 2), (x + 38, y + 20), (x - 20, y + 20)], fill="#5a3d24")
        d.ellipse([x + 12, y - 42, x + 20, y - 34], fill=cor)
        d.text((x + 9, y + 24), rotulo, font=fonte(14, True), fill="#f4ead8", anchor="ma")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(4).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(-8 + i * 24 / 11) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
