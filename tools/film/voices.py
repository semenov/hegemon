"""The voices of the film (docs/film.md): each is a function that speaks a list of (text to say, wav file) with the [voice] of film.toml.
Another voice, ElevenLabs say, is one more function here and its name in film.toml. The models lie in ~/.hegemon/film/voices, not in git."""
import json, os, subprocess, sys, tempfile

V = os.path.expanduser('~/.hegemon/film/voices')


def giga(lines, v):
    """GigaEdge TTS by Sber through audio.cpp, on this computer; + before a vowel sets the stress."""
    d = V + '/giga'
    for text, wav in lines:
        r = subprocess.run([d + '/bin/audiocpp_cli', '--task', 'tts', '--family', 'gigaedge_tts', '--model', d + '/gigaedge-tts-f32.gguf', '--backend', 'cpu', '--threads', '4', '--text', text,
                            '--request-option', 'voice_id=' + v['speaker'], '--session-option', f'gigaedge_tts.text_data_path={d}/text', '--log', '--out', wav], capture_output=True, text=True)
        if r.returncode or not os.path.exists(wav): raise SystemExit('the voice failed: ' + (r.stderr + r.stdout)[-800:])
        read = [l.split('gigaedge_tts.stressed', 1)[1].strip(' =:') for l in (r.stdout + r.stderr).splitlines() if 'gigaedge_tts.stressed' in l]
        with open(wav[:-4] + '.read', 'w') as f: f.write('\n'.join(read)) # how it was read, stresses and all


def silero(lines, v):
    """Silero v5 on this computer; + before a vowel too. Torch comes by uv, into its cache."""
    speak = """import json, sys, wave, torch
torch.set_num_threads(4)
m = torch.package.PackageImporter(sys.argv[1]).load_pickle('tts_models', 'model')
for text, wav in json.load(open(sys.argv[2])):
    a = (m.apply_tts(text=text, speaker=sys.argv[3], sample_rate=48000).clamp(-1, 1) * 32767).short().numpy()
    w = wave.open(wav, 'wb'); w.setnchannels(1); w.setsampwidth(2); w.setframerate(48000); w.writeframes(a.tobytes()); w.close()
"""
    with tempfile.TemporaryDirectory() as t:
        json.dump(lines, open(t + '/lines.json', 'w'), ensure_ascii=False); open(t + '/speak.py', 'w').write(speak)
        subprocess.run(['uv', 'run', '--no-project', '--python', '3.12', '--with', 'torch', '--with', 'numpy', 'python', t + '/speak.py', V + '/silero/v5_6_ru.pt', t + '/lines.json', v['speaker']], check=True)


ENGINES = dict(giga=giga, silero=silero)
