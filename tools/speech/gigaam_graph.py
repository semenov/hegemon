#!/usr/bin/env python3
"""The encoder of GigaAM v4 as the apps for Android and Linux load it: only its graph, 1.4 MB, whose weights lie in the model's file they have downloaded (docs/android-dictation.md, On the phone itself).
  uv venv -p 3.13 <venv> && uv pip install -p <venv>/bin/python onnxruntime==1.23.2 onnx && <venv>/bin/python tools/speech/gigaam_graph.py [folder of the model]
A step always has 16 frames. With that said, the library works out beforehand the thousands of little nodes that only count sizes, and loading takes a seventh of the time. The places of the weights in the file are
written into the graph, so another file of the model (OwnSpeech.VERSION) needs it made anew. Written to android/shared/resources/speech/."""
import os, sys, tempfile
import onnx, onnxruntime as ort
folder = sys.argv[1] if len(sys.argv) > 1 else os.path.expanduser('~/.lunokod/speech-model/gigaam-v4-rnnt-640-int8')
name = 'v4_rnnt_640ms_stream_step.int8.onnx'; source = f'{folder}/{name}'
to = os.path.dirname(os.path.realpath(__file__)) + '/../../android/shared/resources/speech/gigaam-v4-rnnt-640-int8.step.onnx'
with tempfile.TemporaryDirectory() as t:
    o = ort.SessionOptions(); o.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_EXTENDED # the one above is for the processor it runs on
    o.add_free_dimension_override_by_name('frames', 16); o.optimized_model_filepath = t + '/whole.onnx'
    # That one rounds otherwise, and every third recording came out a little different; without it the answers are the same to the bit
    ort.InferenceSession(source, o, providers=['CPUExecutionProvider'], disabled_optimizers=['MatMulScaleFusion']); m = onnx.load(t + '/whole.onnx')
with open(source, 'rb') as f: whole = f.read()
outside = 0
for w in m.graph.initializer:
    raw = w.raw_data
    if len(raw) < 4096: continue
    at = whole.find(raw)
    if at < 0: sys.exit(f'{w.name}, {len(raw)} bytes, is not in the file as it is')
    w.ClearField('raw_data'); w.data_location = onnx.TensorProto.EXTERNAL; outside += len(raw)
    for k, v in (('location', name), ('offset', at), ('length', len(raw))): e = w.external_data.add(); e.key = k; e.value = str(v)
onnx.save(m, to); print(f'{len(m.graph.node)} nodes, {os.path.getsize(to)} bytes, {outside} more in {name}')
