#!/usr/bin/env bash
# Пересобирает web/assets/halloween из листов в src/: апскейл x4 (Real-ESRGAN),
# вырезка фона, перекраска в палитру темы. Нужны python3 и интернет при первом запуске.
set -euo pipefail
cd "$(dirname "$0")"
# Homebrew's python@3.14 pyexpat is linked against a libexpat symbol newer
# than this macOS's system libexpat provides, breaking plistlib/ensurepip
# until Homebrew's expat is put on the loader path (brew install expat).
export DYLD_LIBRARY_PATH="/opt/homebrew/opt/expat/lib${DYLD_LIBRARY_PATH:+:$DYLD_LIBRARY_PATH}"
if [ ! -d .venv ]; then
  python3 -m venv .venv
fi
.venv/bin/python -m ensurepip --upgrade
.venv/bin/python -m pip install -q ncnn numpy scipy pillow
if [ ! -f models/realesrgan-x4plus-anime.bin ]; then
  mkdir -p models
  curl -sSL -o /tmp/realesrgan.zip https://github.com/xinntao/Real-ESRGAN/releases/download/v0.2.5.0/realesrgan-ncnn-vulkan-20220424-ubuntu.zip
  unzip -o -q -j /tmp/realesrgan.zip 'models/realesrgan-x4plus-anime.*' -d models
fi
.venv/bin/python build_assets.py "${1:-../../web/assets/halloween}"
.venv/bin/python build_pull.py "${2:-../../web/assets/pull}"
