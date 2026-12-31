# Портреты для карточек «крутки» (web/assets/pull): вырезка трёх персонажей из
# листа src/sheet-pull.webp и апскейл x4. Цвета и фон не трогаем — это
# полноцветные «фото» на карточках, как в приложении знакомств.
import os, sys
from PIL import Image
from esr import upscale

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, "..", "..", "web", "assets", "pull")

# Кадры (x0, y0, x1, y1) в координатах листа 1024×512: от верхней рамки до
# подписей внизу, без иконок и капель соседних персонажей по краям. Карточка
# кадрирует картинку сама (object-fit: cover).
CROPS = {
    "queen": (30, 26, 318, 470),      # вампирша на гробу
    "sorcerer": (374, 26, 640, 470), # чернокнижник с посохом
    "witch": (704, 26, 996, 466),    # ведьма-лоскутница на тыкве
}

os.makedirs(OUT, exist_ok=True)
sheet = Image.open(os.path.join(HERE, "src", "sheet-pull.webp")).convert("RGB")
for name, box in CROPS.items():
    up = upscale(sheet.crop(box))
    w = 720
    up = up.resize((w, round(up.height * w / up.width)), Image.LANCZOS)
    path = os.path.join(OUT, name + ".webp")
    up.save(path, "WEBP", quality=86, method=6)
    print(name, up.size, os.path.getsize(path) // 1024, "KB")
