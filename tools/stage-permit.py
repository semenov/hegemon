"""A task on the stand-in for Antigravity (tools/agy-mock.py, first in PATH as `agy`) that needs a step only the user can allow
(backend/permits.go). For a scratch server that's stopped: stage-permit.py <S> <projects dir>; it needs S/state/{chats,tasks}.
In the task's own time: the step is left to the user, the task reports, waits; after Allow it runs the step (built.txt in the
project) and is done. TaskScreen/testQuestion with LUNOKOD_CHAT=eeeeeeee-1111-4222-8333-444444444444, LUNOKOD_TAP=Разрешить."""
import json, os, subprocess, sys, time
S, P = sys.argv[1], os.path.join(sys.argv[2], "steno")
now = int(time.time() * 1000)
iso = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
os.makedirs(P)
open(P + "/build.sh", "w").write('echo "built for $2" > "%s/built.txt"\n' % S)
for c in (["init", "-q", "-b", "main"], ["add", "."], ["-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "First"]):
    subprocess.run(["git", "-C", P, *c], check=True)
n = S + "/turns"
words = "Задача: поставить пробное приложение Steno Lab на ваш iPhone и замерить на нём скорость распознавания. Для этого его надо собрать и подписать под ваш телефон. Без этого шага замеры останутся только с Мака."
steps = [{"cmd": f"echo x >> {n}; case $(wc -l < {n} | tr -d ' ') in 2) echo '{words}' | lunokod task blocked;; 4) echo 'Приложение собрано и стоит на телефоне.' | lunokod task done;; esac"},
         {"cmd": "cd . && sh build.sh -destination 'id=00000000-TEST' -derivedDataPath build -allowProvisioningUpdates build", "ask": 1}]
json.dump(dict(id="T-permit", key="hgm-pnnr6y", title="Пробное распознавание на iPhone", text="Попробовать распознавание прямо на iPhone. <<<" + json.dumps(steps, ensure_ascii=False) + ">>>",
               agreed="Да, поставить Steno Lab на iPhone и замерить", auto=True, created=now, project="steno", status="new", order=0, updated=now, model="ag:gemini-helium-medium"),
          open(S + "/state/tasks/hgm-pnnr6y.json", "w"), ensure_ascii=False)
json.dump(dict(meta=dict(id="eeeeeeee-1111-4222-8333-444444444444", project="steno", title="steno", created=iso, updated=iso, started=True, model="ag:gemini-helium-medium", engine="antigravity"),
               items=[dict(id="u1", kind="user", text="Привет", ts=iso, state="sent"), dict(id="x1", kind="text", text="Привет!", ts=iso, state="done"), dict(id="n1", kind="turn", ts=iso, duration_ms=2000)]),
          open(S + "/state/chats/eeeeeeee-1111-4222-8333-444444444444.json", "w"), ensure_ascii=False)
