#!/bin/zsh
# Compiles and renders the 16-second 60fps HD anime promo MP4 (with synchronized BGM + SFX)
# and generates a palette-optimized README hero docs/demo.gif.
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p build/promo docs

echo "==> 1/4 Synthesizing synchronized stereo anime soundtrack..."
python3 promo/make_bgm.py build/promo/soundtrack.wav Sounds

echo "==> 2/4 Compiling native Swift storyboard director..."
swiftc -O -wmo \
  Sources/Style.swift \
  Sources/Pose.swift \
  Sources/SpriteAtlas.swift \
  Sources/Follower.swift \
  Sources/CatView.swift \
  Sources/Effects.swift \
  Sources/Still.swift \
  promo/render_promo.swift \
  -o build/promo/render_promo

echo "==> 3/4 Rendering 960 HD frames (1280x720 @ 60fps) -> build/Moe-AI-Cursor-Promo.mp4..."
./build/promo/render_promo | ffmpeg -y -loglevel error \
  -f rawvideo -pix_fmt rgba -s 1280x720 -r 60 -i - \
  -i build/promo/soundtrack.wav \
  -c:v libx264 -preset slow -crf 18 -pix_fmt yuv420p \
  -c:a aac -b:a 192k -movflags +faststart -shortest \
  build/Moe-AI-Cursor-Promo.mp4

echo "==> 4/4 Generating palette-optimized animated GIF -> docs/demo.gif..."
ffmpeg -y -loglevel error -i build/Moe-AI-Cursor-Promo.mp4 \
  -vf "fps=20,scale=800:-1:flags=lanczos,split[s0][s1];[s0]palettegen=max_colors=256:stats_mode=diff[p];[s1][p]paletteuse=dither=bayer:bayer_scale=3:diff_mode=rectangle" \
  -loop 0 docs/demo.gif

ls -lh build/Moe-AI-Cursor-Promo.mp4 docs/demo.gif
