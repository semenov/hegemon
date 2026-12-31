"""The voices of the film (docs/film.md): each is a function that speaks a list of (text to say, wav file) with the [voice] of film.toml.
Another voice, ElevenLabs say, is one more function here and its name in film.toml. The models lie in ~/.hegemon/film/voices, not in git."""
import json, os, re, subprocess, sys, tempfile, urllib.error, urllib.request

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


def eleven(lines, v):
    """ElevenLabs, over the network, for the credits of the user's plan: only with their yes. Refuses if the plan hasn't enough left. The key: ~/.elevenlabs."""
    key = re.search(r'sk_\w+', open(os.path.expanduser('~/.elevenlabs')).read())[0]
    def call(path, body=None):
        r = urllib.request.Request('https://api.elevenlabs.io/v1/' + path, data=body and json.dumps(body).encode(), headers={'xi-api-key': key, 'Content-Type': 'application/json'})
        try:
            with urllib.request.urlopen(r, timeout=180) as a: return a.read()
        except urllib.error.HTTPError as e: raise SystemExit(f'ElevenLabs: {e.code} {e.read()[:300].decode()}')
    def left(): s = json.loads(call('user/subscription')); return s['character_limit'] - s['character_count']
    need = sum(len(t) for t, _ in lines); has = left()
    if need > has: raise SystemExit(f'ElevenLabs: {need} credits needed, {has} left')
    for text, wav in lines:
        text = re.sub(r'\+(\w)', '\\1\u0301', text) # the stress: a sign over the vowel, not + before it
        a = call(f"text-to-speech/{v['speaker']}?output_format=mp3_44100_128", dict(text=text, model_id=v['model'], language_code=v['language'], seed=v.get('seed', 7), voice_settings=dict(stability=v['stability'], similarity_boost=0.8)))
        subprocess.run(['ffmpeg', '-y', '-v', 'error', '-i', '-', wav], input=a, check=True)
    print(f'ElevenLabs: about {need} credits, {left()} were left right after', flush=True) # it counts some seconds late


ENGINES = dict(giga=giga, silero=silero, eleven=eleven)
