#!/bin/bash
set -euo pipefail
mkdir -p "$1"
for mode in binaural monaural; do
  for plan in steady sweep; do
    name=$mode
    if [ "$plan" = sweep ]; then name="$mode-sweep"; fi
    bin/render -mode "$mode" < "examples/$plan.json" |
      ffmpeg -nostdin -loglevel error -y -f s16le -ar 48000 -ac 2 -i pipe:0 -c:a pcm_s16le "$1/$name.wav"
  done
done

# Encode once across transitions. 282 AAC frames at 48 kHz per full segment.
for mode in binaural monaural; do
  out="$1/hls/$mode"
  mkdir -p "$out"
  bin/render -mode "$mode" < examples/lock-test.json |
    ffmpeg -nostdin -loglevel error -y -f s16le -ar 48000 -ac 2 -i pipe:0 \
      -c:a aac -profile:a aac_low -b:a 128k -f hls -hls_playlist_type vod \
      -hls_segment_type fmp4 -hls_time 6.016 "$out/index.m3u8"
done
