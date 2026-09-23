#!/usr/bin/env bash
set -euo pipefail

# render.sh 位于 docs/assets/marketing/video/hyagent-promo-video-v1/，向上五级才是仓库根目录。
ROOT="$(cd "$(dirname "$0")/../../../../.." && pwd)"
VIDEO_DIR="$ROOT/docs/assets/marketing/video/hyagent-promo-video-v1"
ASSET_DIR="$ROOT/docs/assets/marketing"
WORK="$VIDEO_DIR/.build"
OUT="$VIDEO_DIR/HyAgent-product-promo-v1.mp4"
FONT="/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc"

mkdir -p "$WORK"
rm -f "$WORK"/*.png "$WORK"/*.mp4 "$WORK"/*.mp3 "$OUT"

# 这些画面全部来自已经落库的 HyAgent 产品设计事实，不在视频中虚构未设计能力。
SVG_SCENES=(
  "$ASSET_DIR/hyagent-agent-difference-v1.svg"
  "$ASSET_DIR/hyagent-user-operating-environment-v1.svg"
  "$ASSET_DIR/hyagent-user-journey-v1.svg"
  "$ASSET_DIR/hyagent-demand-to-delivery-v1.svg"
  "$ASSET_DIR/hyagent-decision-center-v1.svg"
  "$ASSET_DIR/hyagent-product-overview-v1.svg"
)
DURATIONS=(20 20 20 20 20 40)

for i in "${!SVG_SCENES[@]}"; do
  n=$((i+1))
  rsvg-convert -w 1600 "${SVG_SCENES[$i]}" > "$WORK/scene${n}.png"
done

# 中文旁白。旁白正文由项目设计维护，不写死在工具 Prompt 中。
edge-tts \
  --voice zh-CN-YunxiNeural \
  --rate=-6% \
  --file "$VIDEO_DIR/narration.zh-CN.txt" \
  --write-media "$WORK/narration.mp3"

render_scene() {
  local img="$1" dur="$2" out="$3"
  ffmpeg -hide_banner -loglevel error -y -loop 1 -i "$img" -t "$dur" \
    -vf "scale=1280:720:force_original_aspect_ratio=decrease,pad=1280:720:(ow-iw)/2:(oh-ih)/2:color=0xf4f7fb,zoompan=z='min(zoom+0.00006,1.010)':x='iw/2-(iw/zoom/2)':y='ih/2-(ih/zoom/2)':d=1:s=1280x720:fps=25,drawtext=fontfile='$FONT':text='产品设计概念演示 · 目标产品形态':fontcolor=white@0.92:fontsize=18:box=1:boxcolor=0x0b1f3a@0.72:boxborderw=8:x=28:y=24,drawtext=fontfile='$FONT':text='HyAgent':fontcolor=white@0.92:fontsize=18:box=1:boxcolor=0x0b1f3a@0.72:boxborderw=8:x=w-tw-28:y=24" \
    -an -c:v libx264 -preset veryfast -crf 21 -pix_fmt yuv420p "$out"
}

for i in "${!DURATIONS[@]}"; do
  n=$((i+1))
  render_scene "$WORK/scene${n}.png" "${DURATIONS[$i]}" "$WORK/scene${n}.mp4"
done

# 六段画面，每段之间 1 秒柔和过渡。最终长度足够覆盖旁白，输出按旁白实际时长截断。
ffmpeg -hide_banner -loglevel error -y \
  -i "$WORK/scene1.mp4" -i "$WORK/scene2.mp4" -i "$WORK/scene3.mp4" \
  -i "$WORK/scene4.mp4" -i "$WORK/scene5.mp4" -i "$WORK/scene6.mp4" \
  -filter_complex "[0:v][1:v]xfade=transition=fade:duration=1:offset=19[v01];[v01][2:v]xfade=transition=fade:duration=1:offset=38[v02];[v02][3:v]xfade=transition=fade:duration=1:offset=57[v03];[v03][4:v]xfade=transition=fade:duration=1:offset=76[v04];[v04][5:v]xfade=transition=fade:duration=1:offset=95[vout]" \
  -map "[vout]" -c:v libx264 -preset medium -crf 20 -pix_fmt yuv420p "$WORK/video-no-audio.mp4"

ffmpeg -hide_banner -loglevel error -y \
  -i "$WORK/video-no-audio.mp4" -i "$WORK/narration.mp3" \
  -vf "subtitles='$VIDEO_DIR/subtitles.srt':force_style='FontName=Noto Sans CJK SC,FontSize=18,PrimaryColour=&H00FFFFFF,OutlineColour=&HAA000000,BorderStyle=1,Outline=2,Shadow=0,MarginV=24,Alignment=2'" \
  -map 0:v -map 1:a -c:v libx264 -preset medium -crf 21 -c:a aac -b:a 160k \
  -shortest -movflags +faststart "$OUT"

ffprobe -v error -show_entries format=duration,size -of default=nw=1 "$OUT"
echo "VIDEO=$OUT"
