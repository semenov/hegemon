#!/bin/sh
# Lays out what a computer downloads to recognize speech (backend/hearing_files.go, docs/dictation.md, On the computer): our program `hear`
# (voice/) for each system beside ONNX Runtime's library, and the models. As it lies on the relay, <data>/models/<folder>/:
#   tools/hear.sh ~/.lunokod/speech-model [<folder with onnxruntime-*-1.23.2.tgz>]
# prints the Go lines with sizes and sums. What isn't there is downloaded; GigaAM Multilingual is made beforehand, tools/speech/gigaam_multi.py
# with <to>/gigaam-multilingual-v2-640-int8 as its <out>. What's under a name on the relay never changes: a folder that's there is left alone,
# a changed `hear` gets a new number here and in hearing_files.go. The builds are the same byte for byte with the same Go.
set -eu
to=$1; from=${2:-}; root=$(cd "$(dirname "$0")/.." && pwd)
prog=hear-2; v4=gigaam-v4-rnnt-640-int8; multi=gigaam-multilingual-v2-640-int8; nemo=nemotron-3.5-560-int8; ort=1.23.2
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
if [ ! -d "$to/$v4" ]; then
  mkdir "$tmp/v4"; hf=https://huggingface.co/ai-babai/gigaam-v4-onnx/resolve/b383b237364db47ff2e0682cde51be5396c97b7b
  for f in stream_step.int8.onnx stream_frontend.onnx e2e_decoder.onnx e2e_joint.onnx; do curl -fL -o "$tmp/v4/v4_rnnt_640ms_$f" "$hf/rnnt-streaming-640ms/v4_rnnt_640ms_$f"; done
  curl -fL -o "$tmp/v4/tokens.e2e.txt" "$hf/rnnt-streaming-640ms/tokens.e2e.txt"
  curl -fL -o "$tmp/v4/LICENSE" "$hf/LICENSE"
  mkdir -p "$to" && mv "$tmp/v4" "$to/$v4"
fi
if [ ! -d "$to/$nemo" ]; then # the same files as in k2-fsa's own release of sherpa-onnx's models
  mkdir "$tmp/nemo"; hf=https://huggingface.co/csukuangfj2/sherpa-onnx-nemotron-3.5-asr-streaming-0.6b-560ms-int8-2026-06-11/resolve/ab43d895f5985b1bbab8b6eac8607fcdc05343f3
  for f in encoder decoder joiner; do curl -fL -o "$tmp/nemo/$f.int8.onnx" "$hf/$f.int8.onnx"; done
  curl -fL -o "$tmp/tokens.txt" "$hf/tokens.txt"
  python3 "$root/tools/speech/nemotron.py" "$tmp/tokens.txt" "$tmp/nemo/model.json"
  curl -fL -o "$tmp/nemo/LICENSE" https://raw.githubusercontent.com/OpenMDW/OpenMDW/main/1.1/LICENSE.OpenMDW-1.1
  mv "$tmp/nemo" "$to/$nemo"
fi
[ -d "$to/$multi" ] || { echo "no $to/$multi: tools/speech/gigaam_multi.py makes it" >&2; exit 1; }
if [ ! -d "$to/$prog" ]; then
  for p in darwin-arm64:osx-arm64:dylib darwin-amd64:osx-x86_64:dylib linux-amd64:linux-x64:so linux-arm64:linux-aarch64:so; do
    IFS=: read -r sys their ext <<EOF
$p
EOF
    d=$tmp/prog/$sys; mkdir -p "$d"; tgz=$from/onnxruntime-$their-$ort.tgz; un=$tmp/onnxruntime-$their-$ort
    [ -n "$from" ] || { tgz=$tmp/$their.tgz; curl -fL -o "$tgz" "https://github.com/microsoft/onnxruntime/releases/download/v$ort/onnxruntime-$their-$ort.tgz"; }
    tar xzf "$tgz" -C "$tmp"
    case $ext in dylib) cp "$un/lib/libonnxruntime.$ort.dylib" "$d/libonnxruntime.dylib" ;; so) cp "$un/lib/libonnxruntime.so.$ort" "$d/libonnxruntime.so" ;; esac
    cp "$un/LICENSE" "$d/LICENSE.onnxruntime"; cp "$un/ThirdPartyNotices.txt" "$d/NOTICES.onnxruntime"
    (cd "$root/voice" && GOOS=${sys%-*} GOARCH=${sys#*-} CGO_ENABLED=0 "$root/tools/go.sh" build -trimpath -buildvcs=false -ldflags "-s -w -buildid=" -o "$d/hear" .)
  done
  mv "$tmp/prog" "$to/$prog"
fi
cd "$to" && for f in $(find $v4 $multi $nemo $prog -type f | sort); do
  size=$(wc -c <"$f" | tr -d ' '); sum=$(shasum -a 256 "$f" | cut -d' ' -f1)
  printf '\t{"%s", %s, "%s"},\n' "$f" "$size" "$sum"
done
