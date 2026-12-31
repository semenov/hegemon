"""GigaAM Multilingual v2 (ai-sage/GigaAM-Multilingual-v2, MIT) as ONNX for recognizing while one speaks: 640 ms steps, the encoder's
matrices in INT8, for our program `hear` (voice/; docs/dictation.md, Models to choose from). The ready ONNX files others give out are for
whole recordings only, so this exports the authors' own streaming graph with the authors' own code (their export_onnx), and makes INT8
the way github.com/ai-babai/gigaam-onnx does (dynamic: a scale for each column of a weight, the input's measured as it goes).

  uv venv -p 3.12 env && uv pip install -p env/bin/python torch==2.10.0 torchaudio==2.10.0 onnx==1.19.1 onnxruntime==1.23.2 soundfile==0.14.0 \
    safetensors==0.8.0 numpy sentencepiece==0.2.2 hydra-core==1.3.7 omegaconf==2.3.1 tqdm \
    'gigaam @ git+https://github.com/salute-developers/GigaAM.git@e9bbf2e773eedd217c6f0d3b89b9728c41332b7d'
  env/bin/python tools/speech/gigaam_multi.py <folder with the model's files> <out> [<16 kHz mono wavs to compare the two on>]

The model's files: config.json model.safetensors e2e_tokenizer.model raw_tokenizer.model LICENSE, revision c21483b5e185ff32f6fb2e2c801f92f4e7fbfee8.
"""
import hashlib, json, shutil, sys, tempfile
from pathlib import Path

import numpy as np
import onnx
import torch
from omegaconf import OmegaConf
from onnx import TensorProto, helper, numpy_helper
from safetensors.torch import load_file

import gigaam
from gigaam.model import GigaAMDualASR

WEIGHTS = "1ea6b24faa308791b02e6916450a63b2a2ff401a7d890e08deaf34fc2acfe869"
MS = 640


def load(src):
    got = hashlib.file_digest(open(src / "model.safetensors", "rb"), "sha256").hexdigest()
    assert got == WEIGHTS, got
    cfg = json.loads((src / "config.json").read_text())["cfg"]
    cfg["model_name"] = "m"
    for d in cfg["decodings"].values():
        d["model_path"] = str((src / d["model_path"]).resolve())
    m = GigaAMDualASR(OmegaConf.create(cfg))
    m.load_state_dict({k.removeprefix("model."): v for k, v in load_file(src / "model.safetensors").items()}, strict=True)
    return m.eval()


def export(m, to):
    """Their exporter also writes the graph for whole recordings, twice the size and not needed here."""
    mods = [x for x in sys.modules.values() if getattr(x, "__name__", "").startswith("gigaam") and hasattr(x, "onnx_converter")]
    for mod in mods:
        real = mod.onnx_converter
        mod.onnx_converter = lambda name, *a, _r=real, **k: None if "_encoder" in name or "_advance" in name or "_raw_" in name else _r(name, *a, **k)
    return m.to_onnx(str(to), streaming=True, future_context_ms=MS, dynamic_context=False)


def int8(src, dst):
    g = onnx.load(src)
    graph, weights = g.graph, {t.name: t for t in g.graph.initializer}
    nodes, extra, done, acts = [], [], {}, {}
    for i, n in enumerate(graph.node):
        w = weights.get(n.input[1]) if n.op_type == "MatMul" else None
        if w is None or w.data_type != TensorProto.FLOAT or len(w.dims) != 2:
            nodes.append(n)
            continue
        t = f"/int8/{i}"
        if w.name not in done:
            a = numpy_helper.to_array(w)
            peak = np.abs(a).max(axis=0)
            scale = np.where(peak == 0, 1, peak / 127).astype(np.float32)
            extra += [numpy_helper.from_array(np.clip(np.rint(a / scale), -127, 127).astype(np.int8), t + "/w"),
                      numpy_helper.from_array(scale, t + "/s"), numpy_helper.from_array(np.zeros(scale.shape, np.int8), t + "/z")]
            done[w.name] = (t + "/w", t + "/s", t + "/z")
        if n.input[0] not in acts:
            acts[n.input[0]] = (t + "/a", t + "/as", t + "/az")
            nodes.append(helper.make_node("DynamicQuantizeLinear", [n.input[0]], acts[n.input[0]], name=t + "/q"))
        (qw, sw, zw), (qa, sa, za) = done[w.name], acts[n.input[0]]
        nodes += [helper.make_node("Mul", [sa, sw], [t + "/ps"], name=t + "/ps"),
                  helper.make_node("MatMulInteger", [qa, qw, za, zw], [t + "/i"], name=t + "/i"),
                  helper.make_node("Cast", [t + "/i"], [t + "/f"], name=t + "/f", to=TensorProto.FLOAT),
                  helper.make_node("Mul", [t + "/f", t + "/ps"], n.output, name=n.name)]
    used = {x for n in nodes for x in n.input}
    keep = [t for t in graph.initializer if t.name in used]
    del graph.node[:], graph.initializer[:]
    graph.node.extend(nodes)
    graph.initializer.extend(keep + extra)
    onnx.save_model(g, str(dst))
    print(f"{len(done)} weights in INT8, {dst.stat().st_size / 1e6:.0f} MB", flush=True)


def main():
    src, out = Path(sys.argv[1]), Path(sys.argv[2])
    out.mkdir(parents=True, exist_ok=True)
    torch.set_num_threads(4)
    m = load(src)
    print("exporting", flush=True)
    with tempfile.TemporaryDirectory(dir=out.parent) as tmp:
        tmp = Path(tmp)
        pre = export(m, tmp)
        print(sorted((p.name, p.stat().st_size) for p in tmp.iterdir())[:12], flush=True)
        about = json.loads((tmp / "streaming.json").read_text())
        int8(tmp / f"{pre}_stream_step.onnx", out / "step.int8.onnx")
        for a, b in [("stream_frontend", "frontend"), ("e2e_decoder", "decoder"), ("e2e_joint", "joint")]:
            onnx.save_model(onnx.load(tmp / f"{pre}_{a}.onnx"), str(out / f"{b}.onnx"))
        tok = m.decodings["e2e"].tokenizer
        words = [tok.model.id_to_piece(i) for i in range(len(tok))]
        blank = m.heads["e2e"].decoder.blank_id
        json.dump({"kind": "giga", "fronts": [s["shape"] for s in about["frontend"]["states"]], "caches": [s["shape"] for s in about["states"]],
                   "encoded": about["encoder_dim"], "blank": blank,
                   "most": m.decodings["e2e"].max_symbols, "languages": ["auto", *m.language_embedding.languages], "slots": m.language_embedding.weight.shape[0],
                   "words": words}, open(out / "model.json", "w"), ensure_ascii=False)
        print("vocabulary", len(words), "blank", blank, "caches", len(about["states"]), flush=True)
    shutil.copy(src / "LICENSE", out / "LICENSE")
    import soundfile
    for f in sys.argv[3:]:
        wav, rate = soundfile.read(f, dtype="float32")
        assert rate == 16000, f
        s = m.create_stream(future_context_ms=MS)
        text = "".join(s.transcribe_partial(p)["e2e"].text for p in torch.from_numpy(wav).split(32000)) + s.flush()["e2e"].text
        print(f"{Path(f).name}\t{text}", flush=True)


main()
