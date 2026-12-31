"""What `hear` (voice/) has to know of Nemotron 3.5 ASR Streaming (nvidia/nemotron-3.5-asr-streaming-0.6b, OpenMDW 1.1): model.json beside the
ONNX files of k2-fsa's sherpa-onnx, 560 ms steps in INT8, which are taken as they are (docs/dictation.md, Models to choose from).

  python3 tools/speech/nemotron.py <the build's tokens.txt> <out>/model.json
"""
import json, sys

# The place of each language in the model's prompt, of its card's table. Only those the card calls ready to use: the eight it wants trained
# further are left out. nb is Norwegian.
PLACES = dict(auto=101, ar=7, bg=30, cs=22, da=25, de=9, en=0, es=3, et=60, fi=26, fr=8, hi=6, hr=29, hu=23, it=15, ja=10, ko=14, nb=103, nl=16,
              pl=17, pt=13, ro=20, ru=11, sk=28, sv=24, tr=18, uk=19, vi=33, zh=4)

words = [line.rsplit(" ", 1)[0] for line in open(sys.argv[1], encoding="utf-8").read().splitlines()]
assert words.pop() == "<blk>" and len(words) == 13087
json.dump({"kind": "nemo", "blank": len(words), "most": 10, "languages": list(PLACES), "places": list(PLACES.values()), "words": words},
          open(sys.argv[2], "w"), ensure_ascii=False)
