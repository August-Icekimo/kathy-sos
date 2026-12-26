#!/bin/sh
set -eu
mkdir -p "$1"
for mode in binaural monaural; do
  left='0.06*sin(2*PI*197*t)'
  right='0.06*sin(2*PI*203*t)'
  pair="$left|$right"
  if [ "$mode" = monaural ]; then
    mix="($left+$right)/2"
    pair="$mix|$mix"
  fi
  ffmpeg -nostdin -loglevel error -y -f lavfi -i "aevalsrc=$pair:s=48000:d=6" \
    -af "afade=t=in:d=0.1,afade=t=out:st=5.9:d=0.1" -c:a pcm_s16le "$1/$mode.wav"
done
