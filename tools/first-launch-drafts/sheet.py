"""Puts the drafts' pictures (-firstLaunchDraft <folder>) into one: python3 sheet.py <folder> <out.png>"""
import sys
from PIL import Image, ImageDraw, ImageFont
d, out = sys.argv[1:]
import glob
font = [f for f in glob.glob(__file__.rsplit('/', 3)[0] + '/ios/Hegemon/Fonts/*') if 'Exo2-SemiBold' in f][0]
big, small = ImageFont.truetype(font, 52), ImageFont.truetype(font, 34)
H, G = 900, 44
names = ["Две карточки, потом шаги", "Всё в одном окне: выбор слева, действия справа", "Разговор, как в чатах"]
def shot(n, r):
    i = Image.open(f"{d}/{n}.png").convert("RGB"); i = i.resize((round(i.width * H / i.height), H), Image.LANCZOS)
    m = Image.new("L", i.size, 0); ImageDraw.Draw(m).rounded_rectangle((0, 0, i.width - 1, H - 1), r, fill=255); return i, m
rows = [[shot(f"{v}-mac", 22), shot(f"{v}-other", 22), shot(f"{v}-phone", 52)] for v in (1, 2, 3)]
W = sum(i.width for i, _ in rows[0]) + G * 4
R = H + 190
s = Image.new("RGB", (W, R * 3 + 20), (5, 5, 7)); p = ImageDraw.Draw(s)
for k, row in enumerate(rows):
    y = k * R + 34
    p.text((G, y), f"{k + 1}  {names[k]}", font=big, fill=(92, 242, 207))
    x = G
    for (i, m), t in zip(row, ["Мак: первый запуск" if k < 2 else "Мак: выбрали «На этом Маке»", "Мак: выбрали «На другом компьютере»", "Айфон"]):
        p.text((x, y + 70), t, font=small, fill=(150, 150, 160)); s.paste(i, (x, y + 125), m)
        p.rounded_rectangle((x, y + 125, x + i.width, y + 125 + H), 22 if i.width > H else 52, outline=(70, 70, 78), width=2)
        x += i.width + G
s.save(out)
