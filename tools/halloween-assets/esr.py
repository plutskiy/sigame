# Апскейл x4 моделью Real-ESRGAN (anime) через ncnn на CPU, по тайлам.
import ncnn, numpy as np
from PIL import Image
import os
# Модели Real-ESRGAN (ncnn) — скачивает build.sh в models/ рядом со скриптом.
M = os.path.join(os.path.dirname(os.path.abspath(__file__)), "models", "")
_net = None
def net():
    global _net
    if _net is None:
        _net = ncnn.Net()
        _net.opt.use_vulkan_compute = False
        _net.opt.num_threads = 4
        _net.load_param(M + "realesrgan-x4plus-anime.param")
        _net.load_model(M + "realesrgan-x4plus-anime.bin")
    return _net
def _run(tile):
    a = np.ascontiguousarray(tile.astype(np.float32).transpose(2, 0, 1) / 255.0)
    ex = net().create_extractor()
    ex.input("data", ncnn.Mat(a))
    _, out = ex.extract("output")
    return np.clip(np.array(out).transpose(1, 2, 0) * 255.0, 0, 255)
def upscale(img, tile=160, pad=12):
    a = np.asarray(img.convert("RGB")).astype(np.float32)
    h, w, _ = a.shape
    out = np.zeros((h * 4, w * 4, 3), np.float32)
    for y in range(0, h, tile):
        for x in range(0, w, tile):
            y0, x0 = max(0, y - pad), max(0, x - pad)
            y1, x1 = min(h, y + tile + pad), min(w, x + tile + pad)
            r = _run(a[y0:y1, x0:x1])
            ty, tx = y - y0, x - x0
            th, tw = min(tile, h - y), min(tile, w - x)
            out[y*4:(y+th)*4, x*4:(x+tw)*4] = r[ty*4:(ty+th)*4, tx*4:(tx+tw)*4]
    return Image.fromarray(out.astype(np.uint8))
if __name__ == "__main__":
    import sys, time
    t = time.time(); im = Image.open(sys.argv[1]); up = upscale(im); up.save(sys.argv[2]); print(im.size, "->", up.size, f"{time.time()-t:.1f}s")
