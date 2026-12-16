"""Gera logo.svg, print.png e demo.gif (PIL): escaninhos de correio."""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
SLOTS = [("instalar-deps", "miss"), ("compilar", "miss"), ("testes", "miss"),
         ("instalar-deps", "hit"), ("compilar", "hit"), ("testes", "hit"),
         ("instalar-deps", "miss"), ("compilar", "hit"), ("imagem-docker", "miss"),
         ("testes", "miss"), ("instalar-deps", "miss"), ("", "")]


def fonte(tam):
    for caminho in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
                    "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tam)
    return ImageFont.load_default()


def cena(revelados=11):
    img = Image.new("RGB", (1200, 750), (61, 44, 30))
    d = ImageDraw.Draw(img)
    d.text((48, 34), "ARA 748 · Cache de CI", font=fonte(40), fill=(243, 231, 207))
    d.text((48, 88), "escaninhos de correio: hit é carta achada, miss é carta a guardar",
           font=fonte(22), fill=(203, 182, 143))
    d.rectangle([48, 140, 1152, 700], fill=(84, 61, 38), outline=(44, 31, 19), width=10)
    for i, (nome, resultado) in enumerate(SLOTS):
        x = 76 + (i % 4) * 272
        y = 168 + (i // 4) * 176
        d.rectangle([x, y, x + 244, y + 148], fill=(58, 42, 25), outline=(36, 24, 9), width=4)
        if not nome:
            continue
        d.rectangle([x + 22, y + 16, x + 222, y + 52], fill=(239, 227, 194))
        d.text((x + 122, y + 24), nome, font=fonte(17), fill=(51, 48, 42), anchor="ma")
        if i < revelados:
            cor = {"hit": (120, 220, 150), "miss": (217, 196, 154),
                   "expirado": (240, 160, 142)}[resultado]
            d.rounded_rectangle([x + 62, y + 76, x + 182, y + 116], radius=5, outline=cor, width=4)
            d.text((x + 122, y + 84), resultado.upper(), font=fonte(20), fill=cor, anchor="ma")
            # envelope no escaninho
            d.rectangle([x + 82, y + 122, x + 162, y + 142], fill=(245, 238, 218))
            d.line([x + 82, y + 122, x + 122, y + 136, x + 162, y + 122], fill=(160, 140, 100), width=2)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena().save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(revelados=i) for i in (0, 3, 6, 8, 10, 11)] + [cena()] * 2
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=650, loop=0)
    celulas = ""
    for i in range(6):
        x, y = 26 + (i % 3) * 46, 16 + (i // 3) * 34
        celulas += (f'<rect x="{x}" y="{y}" width="38" height="27" fill="#3a2a19" '
                    f'stroke="#241809" stroke-width="3"/>'
                    f'<rect x="{x + 5}" y="{y + 4}" width="28" height="8" fill="#efe3c2"/>')
    logo = ('<svg xmlns="http://www.w3.org/2000/svg" width="180" height="90" '
            'viewBox="0 0 180 90"><rect width="180" height="90" rx="14" fill="#543d26"/>'
            f'{celulas}'
            '<text x="90" y="84" font-family="monospace" font-size="13" fill="#f3e7cf" '
            'text-anchor="middle">ARA 748</text></svg>\n')
    with open(os.path.join(RAIZ, "assets", "logo.svg"), "w", encoding="utf-8") as f:
        f.write(logo)
    print("assets gerados: logo.svg print.png demo.gif")


if __name__ == "__main__":
    main()
