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
