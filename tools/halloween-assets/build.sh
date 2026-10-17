#!/usr/bin/env bash
# Пересобирает web/assets/halloween из листов в src/: апскейл x4 (Real-ESRGAN),
# вырезка фона, перекраска в палитру темы. Нужны python3 и интернет при первом запуске.
set -euo pipefail
cd "$(dirname "$0")"
python3 -m pip install -q ncnn numpy scipy pillow
if [ ! -f models/realesrgan-x4plus-anime.bin ]; then
  mkdir -p models
  curl -sSL -o /tmp/realesrgan.zip https://github.com/xinntao/Real-ESRGAN/releases/download/v0.2.5.0/realesrgan-ncnn-vulkan-20220424-ubuntu.zip
  unzip -o -q -j /tmp/realesrgan.zip 'models/realesrgan-x4plus-anime.*' -d models
fi
python3 build_assets.py "${1:-../../web/assets/halloween}"
