#!/bin/bash
# Frames of a video side by side, to look at: sheet.sh <video> <out.png> <second> [second ...]
set -e; v=$1 o=$2; shift 2; t=$(mktemp -d); i=0; in=()
for s in "$@"; do ffmpeg -v error -y -ss "$s" -i "$v" -frames:v 1 -vf "scale=-2:900" "$t/$i.png"; in+=(-i "$t/$i.png"); i=$((i+1)); done
if [ $i = 1 ]; then cp "$t/0.png" "$o"; else ffmpeg -v error -y "${in[@]}" -filter_complex "hstack=inputs=$i" "$o"; fi; rm -r "$t"
