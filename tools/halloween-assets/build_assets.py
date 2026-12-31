# Собирает ассеты темы: апскейл x4 (Real-ESRGAN), вырезка фона, перекраска
# градиентной картой в палитру сцены / цвета игрока, сохранение в WebP.
import sys, os, numpy as np
from PIL import Image
from scipy import ndimage
sys.path.insert(0, os.path.dirname(__file__))
from esr import upscale

HERE = os.path.dirname(os.path.abspath(__file__))
IMG = os.path.join(HERE, "src", "")
OUT = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, "..", "..", "web", "assets", "halloween")
# a — лист с красно-чёрными монстрами, b — лист с зелёно-фиолетовыми героями и иконками
SHEETS = {"a": "sheet-red.webp", "b": "sheet-green.webp"}
CROPS = {
  "zombie":       ("b", 449, 160, 178, 356),
  "vampire":      ("b", 5, 140, 208, 376),
  "host":         ("b", 624, 124, 172, 386),
  "ghost-red":    ("a", 1329, 29, 134, 158),
  "ghost-cream":  ("a", 1474, 28, 128, 160),
  "bats":         ("b", 140, 565, 158, 92),
  "m-bat":        ("b", 830, 150, 108, 96),
  "m-vampire":    ("b", 941, 143, 92, 104),
  "m-reaper":     ("b", 1037, 143, 86, 103),
  "m-ghoul":      ("b", 1129, 142, 88, 104),
  "m-zombie":     ("b", 846, 252, 83, 97),
  "m-pumpkin":    ("b", 942, 251, 89, 95),
  "m-raven":      ("b", 1037, 256, 96, 91),
  "m-witch":      ("b", 1125, 251, 99, 95),
}
H = lambda h: np.array([int(h[i:i+2], 16) for i in (1, 3, 5)], float)
NIGHT, NAVY, RED, CREAM, PUMPKIN = "#06080c", "#1f3550", "#c8302a", "#f3e6cf", "#ff7518"
ACC = [  # акцент, подложка, нижняя грань — как .acc-N в halloween.css
  ("#c8302a", "#1f3550", "#7e1a16"), ("#f0a032", "#2a1d0e", "#a8650f"), ("#e4572e", "#160f0d", "#9a3216"),
  ("#cf55c3", "#3a2470", "#8a2b80"), ("#2fbf9f", "#0f2f30", "#1b7a66"), ("#7f72f2", "#1c1a48", "#4b40b8")]
SCENE = [(0, NIGHT), (.35, NAVY), (.68, RED), (1, CREAM)]
HOST = [(0, NIGHT), (.3, "#16263b"), (.55, RED), (.82, PUMPKIN), (1, "#fff1d6")]

def cut(name):
    sh, x, y, w, h = CROPS[name]
    p = 6
    src = Image.open(IMG + SHEETS[sh]).convert("RGB").crop((x - p, y - p, x + w + p, y + h + p))
    up = upscale(src)
    a = np.asarray(up).astype(int)
    border = np.concatenate([a[0], a[-1], a[:, 0], a[:, -1]])
    bg = np.median(border, axis=0)
    d = np.abs(a - bg).sum(2)
    near = d < 20
    lab, _ = ndimage.label(near)
    bl = set(np.unique(np.concatenate([lab[0], lab[-1], lab[:, 0], lab[:, -1]]))) - {0}
    bgmask = np.isin(lab, list(bl))
    alpha = np.where(bgmask, 0.0, 1.0)
    edge = ndimage.binary_dilation(bgmask, iterations=4) & ~bgmask
    soft = np.clip((d - 8) / 34.0, 0, 1)
    alpha[edge] = np.minimum(alpha[edge], soft[edge])
    solid = alpha > .5
    lab2, n2 = ndimage.label(solid)
    if n2 > 1:
        sizes = ndimage.sum(solid, lab2, range(1, n2 + 1)); big = sizes.max()
        el = set(np.unique(np.concatenate([lab2[0], lab2[-1], lab2[:, 0], lab2[:, -1]]))) - {0}
        for i, s in enumerate(sizes, start=1):
            if (i in el and s < .15 * big) or s < .002 * big:
                alpha[ndimage.binary_dilation(lab2 == i, iterations=6)] = 0
    alpha = ndimage.gaussian_filter(alpha, 0.7)
    img = Image.fromarray(np.dstack([a, alpha * 255]).astype(np.uint8), "RGBA")
    return img.crop(img.getbbox())

def gradmap(img, stops):
    a = np.asarray(img).astype(float)
    rgb, al = a[..., :3], a[..., 3]
    L = (rgb @ np.array([.299, .587, .114])) / 255
    m = al > 128
    lo, hi = np.percentile(L[m], 1.5), np.percentile(L[m], 99.5)
    t = np.clip((L - lo) / max(hi - lo, 1e-3), 0, 1)
    pos = np.array([s[0] for s in stops]); cols = np.array([H(s[1]) for s in stops])
    out = np.stack([np.interp(t, pos, cols[:, c]) for c in range(3)], -1)
    return Image.fromarray(np.dstack([out, al]).astype(np.uint8), "RGBA")

def save(img, name, max_side):
    s = max_side / max(img.size)
    if s < 1: img = img.resize((round(img.width * s), round(img.height * s)), Image.LANCZOS)
    path = os.path.join(OUT, name + ".webp")
    img.save(path, "WEBP", quality=88, method=6)
    return os.path.getsize(path)

total = 0
cache = {n: cut(n) for n in CROPS}
for n, size in [("zombie", 700), ("vampire", 760), ("ghost-red", 300), ("bats", 420)]:
    total += save(gradmap(cache[n], SCENE), n, size)
# кремовый призрак остаётся кремовым: тени в тёмно-красный
total += save(gradmap(cache["ghost-cream"], [(0, NIGHT), (.3, "#7e1a16"), (.62, CREAM), (1, "#fffaf0")]), "ghost-cream", 300)
total += save(gradmap(cache["host"], HOST), "host", 1500)
MONSTERS = ["m-vampire", "m-pumpkin", "m-reaper", "m-witch", "m-zombie", "m-raven"]
for i, (acc, ground, deep) in enumerate(ACC):
    # аватар без фото: тёмный портрет с кремовыми бликами на диске цвета игрока
    total += save(gradmap(cache[MONSTERS[i]], [(0, NIGHT), (.5, ground), (.8, deep), (1, CREAM)]), f"avatar-{i}", 320)
    # эмблемы: светлые портреты в цвете ободка на тёмном круге
    for icon in ["pumpkin", "bat", "reaper", "witch"]:
        total += save(gradmap(cache["m-" + icon], [(0, ground), (.42, deep), (.75, acc), (1, "#fff6e4")]), f"e-{icon}-{i}", 128)
print("files:", len(os.listdir(OUT)), "bytes:", total)
