#!/bin/sh
# Lays out what a computer downloads to recognize speech (backend/hearing_files.go, docs/dictation.md, On the computer): our program `hear`
# (voice/) for each system beside ONNX Runtime's library, and the model. As it lies on the relay, <data>/models/<folder>/:
#   tools/hear.sh ~/.hegemon/speech-model [<folder with onnxruntime-*-1.23.2.tgz and the model's files>]
# prints the Go lines with sizes and sums. Without the second one it downloads them. What's under a name on the relay never changes: a changed
# `hear` gets a new number here and in hearing_files.go. The builds are the same byte for byte with the same Go.
set -eu
to=$1; from=${2:-}; root=$(cd "$(dirname "$0")/.." && pwd)
prog=hear-1; model=gigaam-v4-rnnt-640-int8; ort=1.23.2
if [ -z "$from" ]; then
  from=$(mktemp -d); trap 'rm -rf "$from"' EXIT
  hf=https://huggingface.co/ai-babai/gigaam-v4-onnx/resolve/b383b237364db47ff2e0682cde51be5396c97b7b
  for f in stream_step.int8.onnx stream_frontend.onnx e2e_decoder.onnx e2e_joint.onnx; do curl -fL -o "$from/v4_rnnt_640ms_$f" "$hf/rnnt-streaming-640ms/v4_rnnt_640ms_$f"; done
  curl -fL -o "$from/tokens.e2e.txt" "$hf/rnnt-streaming-640ms/tokens.e2e.txt"
  curl -fL -o "$from/LICENSE" "$hf/LICENSE"
  for p in osx-arm64 osx-x86_64 linux-x64 linux-aarch64; do curl -fL -o "$from/onnxruntime-$p-$ort.tgz" "https://github.com/microsoft/onnxruntime/releases/download/v$ort/onnxruntime-$p-$ort.tgz"; done
fi
rm -rf "$to/$prog"; mkdir -p "$to/$model" "$to/$prog"
for f in stream_step.int8.onnx stream_frontend.onnx e2e_decoder.onnx e2e_joint.onnx; do cp "$from/v4_rnnt_640ms_$f" "$to/$model/"; done
cp "$from/tokens.e2e.txt" "$from/LICENSE" "$to/$model/"
for p in darwin-arm64:osx-arm64:dylib darwin-amd64:osx-x86_64:dylib linux-amd64:linux-x64:so linux-arm64:linux-aarch64:so; do
  IFS=: read -r sys their ext <<EOF
$p
EOF
  d=$to/$prog/$sys; mkdir -p "$d"
  un=$(mktemp -d); tar xzf "$from/onnxruntime-$their-$ort.tgz" -C "$un"
  case $ext in dylib) cp "$un/onnxruntime-$their-$ort/lib/libonnxruntime.$ort.dylib" "$d/libonnxruntime.dylib" ;; so) cp "$un/onnxruntime-$their-$ort/lib/libonnxruntime.so.$ort" "$d/libonnxruntime.so" ;; esac
  cp "$un/onnxruntime-$their-$ort/LICENSE" "$d/LICENSE.onnxruntime"; cp "$un/onnxruntime-$their-$ort/ThirdPartyNotices.txt" "$d/NOTICES.onnxruntime"
  rm -rf "$un"
  (cd "$root/voice" && GOOS=${sys%-*} GOARCH=${sys#*-} CGO_ENABLED=0 "$root/tools/go.sh" build -trimpath -buildvcs=false -ldflags "-s -w -buildid=" -o "$d/hear" .)
done
cd "$to" && for f in $(find $model $prog -type f | sort); do
  size=$(wc -c <"$f" | tr -d ' '); sum=$(shasum -a 256 "$f" | cut -d' ' -f1)
  printf '\t{"%s", %s, "%s"},\n' "$f" "$size" "$sum"
done
