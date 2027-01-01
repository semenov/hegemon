#!/usr/bin/env python3
"""Fourth round for the Lunokod icon: signs of two to four plain shapes. python3 make.py [small] -> NN-name.svg (1024, full square) and sheet.png;
"small" gives only the small sizes, small.png in $LUNOKOD_TMP. In the sheet 60 points are as large as on an iPhone when the sheet fills its width."""
import math, os, subprocess, glob, sys, tempfile
HERE = os.path.dirname(os.path.abspath(__file__))
n = [0]
def uid(): n[0] += 1; return f"i{n[0]}"
def grad(a, b, x1=0, y1=0, x2=0, y2=1024):
    i = uid(); return f'<linearGradient id="{i}" gradientUnits="userSpaceOnUse" x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}"><stop stop-color="{a}"/><stop offset="1" stop-color="{b}"/></linearGradient>', f"url(#{i})"
def c(x, y, r, f): return f'<circle cx="{x}" cy="{y}" r="{r}" fill="{f}"/>'
def p(d, f): return f'<path d="{d}" fill="{f}"/>'
def cut(shape, *holes):
    """the shape without the circles (x, y, r)"""
    i = uid(); return f'<mask id="{i}" maskUnits="userSpaceOnUse" x="0" y="0" width="1024" height="1024"><rect width="1024" height="1024" fill="#fff"/>{"".join(c(*h, "#000") for h in holes)}</mask><g mask="url(#{i})">{shape}</g>'
def arc(x, y, r, a0, a1, w, f):
    q = lambda a: f"{x+r*math.cos(math.radians(a)):.1f} {y+r*math.sin(math.radians(a)):.1f}"
    return f'<path d="M{q(a0)}A{r} {r} 0 {1 if a1-a0 > 180 else 0} 1 {q(a1)}" fill="none" stroke="{f}" stroke-width="{w}" stroke-linecap="round"/>'
def group(t, s): return f'<g transform="{t}">{s}</g>'
INDIGO, GRAPH, MINT, CREAM, CORAL, BLUE = ("#3B2E8F", "#1E1850"), ("#2A2A33", "#15151A"), ("#74F9DB", "#36CFAE"), ("#FBF6EA", "#EADFC8"), ("#FF8A66", "#F0503F"), ("#4C7DFF", "#2447DB")
W, M, K = "#FFF6E0", "#5CF2CF", "#15131C"

def serp():
    s = cut(c(512, 420, 292, W), (606, 322, 236)) + c(346, 794, 106, M) + c(678, 794, 106, M)
    return INDIGO, group("translate(512 512) scale(.84) translate(-512 -526)", s)
def core(): return CORAL, cut(c(484, 540, 306, W), (590, 434, 236)) + c(590, 434, 158, W)
def slope():
    d, f = grad("#FFFFFF", "#B9B2F5", 380, 230, 640, 660)
    return ("#8E7BFF", "#5B45E0"), d + p("M0 1024V884L1024 512V1024Z", "#1E1850") + c(486, 456, 238, f)
def roll():
    r, q = 222, 34
    return GRAPH, c(636, 512, r, W) + cut(c(496, 512, r, M), (636, 512, r+q)) + cut(c(376, 512, r, "#9D8CFF"), (496, 512, r+q))
def bar():
    s = cut(c(512, 430, 270, K), (604, 338, 212)) + f'<rect x="212" y="736" width="600" height="104" rx="52" fill="#F0503F"/>'
    return CREAM, group("rotate(-16 512 512) translate(0 14)", s)
def half():
    return INDIGO, p("M492 200A312 312 0 0 0 492 824Z", W) + p("M532 200A312 312 0 0 1 532 824V724A212 212 0 0 0 532 300Z", M) + p("M532 412A100 100 0 0 1 532 612Z", M)

def track():
    d, f = grad(M, "#1C8F7B", 640, 380, 60, 960)
    b = "".join(f'<path d="M640 {384+k}L-200 {1224+k}" stroke="{f}" stroke-width="118" fill="none"/>' for k in (-118, 118))
    return GRAPH, d + cut(b, (654, 370, 260)) + c(654, 370, 222, W)
def limb():
    d, f = grad("#FFF9EA", "#C9BCF4", 380, 440, 820, 1060)
    return INDIGO, d + c(300, 1010, 590, f) + c(300+738*math.cos(math.radians(-58)), 1010+738*math.sin(math.radians(-58)), 136, M)

D = [("serp", "Серп на колёсах", serp), ("core", "Серп и шар", core), ("slope", "Шар на склоне", slope), ("roll", "Качение", roll), ("bar", "Серп и черта", bar), ("half", "Пополам", half),
     ("track", "Колея", track), ("limb", "По дуге", limb)]
def svg(bg, inner, size=1024):
    d, f = grad(*bg); return f'<svg xmlns="http://www.w3.org/2000/svg" width="{size}" height="{size}" viewBox="0 0 1024 1024">{d}<rect width="1024" height="1024" fill="{f}"/>{inner}</svg>'
def squircle():
    q = []
    for i in range(360):
        a, b = math.cos(math.radians(i)), math.sin(math.radians(i))
        q.append(f"{50+50*math.copysign(abs(a)**.4,a):.2f}% {50+50*math.copysign(abs(b)**.4,b):.2f}%")
    return "polygon(" + ",".join(q) + ")"
def app(d, size): return f'<span class="app" style="width:{size}px;height:{size}px">{svg(*d[2](), size)}</span>'
CSS = f'*{{box-sizing:border-box;margin:0}}body{{background:#161618;color:#fff;font:26px "Exo 2",-apple-system,sans-serif}}.app{{display:inline-block;clip-path:{squircle()}}}svg{{display:block}}'
def shoot(html, out, w, h, k=1):
    f = tempfile.mkdtemp(dir=os.environ.get("LUNOKOD_TMP")) + "/s.html"; open(f, "w").write(f'<meta charset="utf-8"><style>{CSS}</style>{html}')
    shell = sorted(glob.glob(os.path.expanduser("~/Library/Caches/ms-playwright/chromium_headless_shell-*/*/*headless*shell")))[-1]
    subprocess.run([shell, "--no-sandbox", "--hide-scrollbars", f"--force-device-scale-factor={k}", f"--screenshot={out}", f"--window-size={w},{h}", "file://" + f], check=True, stderr=subprocess.DEVNULL)

# made-up neighbours for the home screen
def near():
    w = "#FFFFFF"; L = lambda d, s, t: f'<path d="{d}" fill="none" stroke="{s}" stroke-width="{t}" stroke-linecap="round" stroke-linejoin="round"/>'
    R = lambda x, y, a, b, r, f: f'<rect x="{x}" y="{y}" width="{a}" height="{b}" rx="{r}" fill="{f}"/>'
    return [("", "", lambda: (("#5AB8FF", "#1E7BEF"), R(212, 312, 600, 400, 60, w) + L("M240 350L512 560L784 350", "#1E7BEF", 44))),
            ("", "", lambda: (("#FFFFFF", "#F2F2F4"), R(0, 0, 1024, 270, 0, "#F2453D") + f'<text x="512" y="790" font-size="520" font-family="-apple-system" text-anchor="middle" fill="#222">31</text>')),
            ("", "", lambda: (("#2B2B2E", "#101012"), c(512, 512, 360, w) + L("M512 512V290M512 512L660 600", "#111", 40))),
            ("", "", lambda: (("#FFE27A", "#FFC93B"), "".join(R(220, y, a, 60, 30, "#7A5B00") for y, a in ((310, 584), (482, 584), (654, 360))))),
            ("", "", lambda: (("#6FE07C", "#2DB84B"), L("M512 800C360 620 300 540 300 430A212 212 0 0 1 724 430C724 540 664 620 512 800Z", w, 70) + c(512, 430, 74, w)))]

def sheet():
    cards = "".join(f'<div class="card"><h2><b>{i+1}</b>{d[1]}</h2><div class="r">{app(d, 340)}<div class="s"><div>{app(d, 208)}</div><div>{app(d, 100)}</div></div></div></div>' for i, d in enumerate(D))
    N = near(); m = [(d, str(i+1)) for i, d in enumerate(D)]; row = []; step = math.ceil(len(m)/len(N))
    for k, x in enumerate(N): row += m[k*step:(k+1)*step] + [(x, "")]
    home = "".join(f'<div>{app(d, 208)}<i>{t or "&nbsp;"}</i></div>' for d, t in row)
    rows, hr = math.ceil(len(D)/2), math.ceil(len(row)/5)
    css = f'''<style>body{{width:1360px;padding:28px}}.g{{display:grid;grid-template-columns:1fr 1fr;gap:20px}}.card{{background:#212125;border-radius:34px;padding:18px 34px 30px;height:460px}}
h2{{font-size:32px;font-weight:600;height:68px;white-space:nowrap}}h2 b{{color:#5CF2CF;margin-right:16px;font-size:44px}}.r{{display:flex;justify-content:space-between}}.s{{width:208px;display:flex;flex-direction:column;justify-content:space-between}}.s div{{line-height:0}}
.home{{margin-top:20px;border-radius:34px;padding:36px 44px 18px;display:grid;grid-template-columns:repeat(5,208px);justify-content:space-between;row-gap:16px;height:{hr*266+38}px}}i{{display:block;font-style:normal;font-size:28px;text-align:center;margin-top:4px;height:38px}}
.dark{{background:linear-gradient(135deg,#0d1424,#2a1f45 60%,#0e0e14)}}.light{{background:linear-gradient(135deg,#dfe9f5,#f6e9e4 60%,#e6e2f3);color:#333}}</style>'''
    shoot(f'{css}<div class="g">{cards}</div><div class="home light">{home}</div><div class="home dark">{home}</div>', HERE + "/sheet.png", 1360, rows*480 - 20 + 2*(hr*266+58) + 56)

if __name__ == "__main__":
    if sys.argv[1:] == ["small"]:
        shoot("".join(f'<div style="padding:7px 8px;display:flex;gap:10px;background:{b}">{"".join(app(d, s) for d in D)}</div>' for b in ("#161618", "#e8e8ee") for s in (60, 40, 29)), os.environ["LUNOKOD_TMP"] + "/small.png", 790, 350, 2)
    else:
        for f in glob.glob(glob.escape(HERE) + "/*.svg"): os.remove(f)
        for i, d in enumerate(D): open(f"{HERE}/{i+1:02}-{d[0]}.svg", "w").write(svg(*d[2]()))
        sheet()
