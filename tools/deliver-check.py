#!/usr/bin/env python3
"""Checks tools/deliver.py on a made-up project, with stand-ins for Xcode, the phone, make and /Applications: seconds, nothing real is
touched. Needs the `lunokod` command, for the line. Run it after changing deliver.py."""
import os, shutil, signal, subprocess, tempfile, time
from pathlib import Path

HERE = Path(__file__).resolve().parent
top = Path(tempfile.mkdtemp(prefix="deliver-", dir=os.environ.get("LUNOKOD_TMP")))
project, copy, bins, log, apps = top / "p", top / "copy", top / "bin", top / "log", top / "apps"
for d in (project / "ios", project / "backend", project / "docs", bins, apps):
    d.mkdir(parents=True)
env = {k: v for k, v in os.environ.items() if not k.startswith(("LUNOKOD", "HEGEMON", "TOWER"))} | {
    "PATH": f"{bins}:{os.environ['PATH']}", "LUNOKOD_LOCKS": str(top / "locks"), "LUNOKOD_DELIVER": str(top / "deliver"), "LUNOKOD_APPS": str(apps), "LUNOKOD_MAC_EVERY": "0", "LUNOKOD_SERVER_EVERY": "0",
    "LUNOKOD_MACHINE": str(top / "machine.json")}  # an idle computer, whatever this one is doing
(top / "machine.json").write_text('{"Memory": 34359738368, "Free": 30000000000, "Disk": 900000000000, "DiskFree": 800000000000, "Cores": 10}')


def stub(name, body):
    (bins / name).write_text(f"#!/bin/sh\necho \"{name} $*\" >> {log}\n{body}\n")
    (bins / name).chmod(0o755)


BUILD = """[ -f %s/slow ] && sleep 3
[ -f %s/broken ] && { echo "x.swift:1: error: broken"; exit 65; }
for k in device/Build/Products/Debug-iphoneos mac/Build/Products/Debug-maccatalyst; do mkdir -p build/$k/Lunokod.app; cp app.txt build/$k/Lunokod.app/; done""" % (top, top)
stub("xcodebuild", BUILD)
stub("xcodegen", "")
stub("make", "cat backend/s.txt >> " + str(log))
stub("open", "")
stub("pkill", "")
stub("xcrun", f"[ -f {top}/off ] && case \"$*\" in *install*) echo 'ERROR: not connected'; exit 1;; esac; exit 0")


def git(*a, at=project):
    return subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", "-C", str(at), *a], check=True, capture_output=True, text=True).stdout.strip()


def commit(file, text, at=project):
    (at / file).write_text(text)
    git("add", "-A", at=at)
    git("commit", "-qm", text, at=at)


def start(at, *a):
    (at / "tools").mkdir(exist_ok=True)
    return subprocess.Popen([str(at / "tools/deliver.py"), *a], env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, start_new_session=True)


def go(at=project, *a, code=0):
    p = start(at, *a)
    out = p.communicate(timeout=60)[0]
    assert p.returncode == code, out
    return out


def count(what):
    return log.read_text().count(what) if log.exists() else 0


def ok(what, yes, more=""):
    assert yes, f"{what}\n{more}"
    print("ok:", what)


try:
    subprocess.run(["git", "init", "-q", "--bare", str(top / "origin")], check=True)
    git("init", "-qb", "main")
    git("remote", "add", "origin", str(top / "origin"))
    (project / ".gitignore").write_text("ios/build/\ndocs/mine.md\n")
    (project / "docs/mine.md").write_text("- The user's iPhone: `00008140-001100220033001C`\n")
    (project / "tools").mkdir()
    shutil.copy(HERE / "deliver.py", project / "tools/deliver.py")
    (project / "ios/app.txt").write_text("one")
    commit("backend/s.txt", "one\n")
    (project / "ios/app.txt").write_text("the user's own, not committed")

    out = go()
    ok("all is put in place the first time", count("xcodebuild") == 2 and count("make install") == 1 and "installed and launched" in out, out)
    ok("nothing uncommitted gets in", (apps / "Lunokod.app/app.txt").read_text() == "one")
    ok("main is pushed", git("rev-parse", "origin/main") == git("rev-parse", "main"))
    ok("the same again does nothing", "nothing of it has changed" in go() and count("xcodebuild") == 2)

    git("checkout", "-q", "ios/app.txt")
    commit("backend/s.txt", "two\n")
    go()
    ok("a change of the server builds no app", count("xcodebuild") == 2 and count("make install") == 2)

    (project / "ios/LunokodUITests").mkdir()
    commit("ios/LunokodUITests/x.swift", "a test")
    go()
    ok("a change of the app's tests builds no app", count("xcodebuild") == 2)

    git("worktree", "add", "-q", "-b", "task", str(copy))
    commit("ios/app.txt", "task", at=copy)
    ok("nothing goes from a branch", "isn't in main" in go(copy, code=2))
    git("merge", "-q", "--ff-only", "task")

    # Five at once, landed one after another while the first builds: one run after it takes them all.
    (top / "slow").touch()
    runs = [start(project)]
    time.sleep(1.5)
    commit("ios/app.txt", "later")
    runs += [start(project) for _ in range(3)] + [start(copy)]
    outs = [p.communicate(timeout=90)[0] for p in runs]
    (top / "slow").unlink()
    # Two for the iPhone, and one for the Mac: its turn comes after that, when all have landed.
    ok("two runs for five", all(p.returncode == 0 for p in runs) and count("xcodebuild") == 5, f"{count('xcodebuild')}\n" + "\n".join(outs))
    ok("those who waited are told so", sum("together with others' work" in o for o in outs) >= 3, "\n".join(outs))
    ok("the last is in place", (apps / "Lunokod.app/app.txt").read_text() == "later")

    (top / "off").touch()
    commit("ios/app.txt", "phone off")
    out = go(code=1)
    ok("a phone that's off is said, the rest goes on", "iPhone: NOT in place" in out and "Mac app: installed" in out, out)
    (top / "off").unlink()
    n = count("install app")
    ok("it's made up for the next time", "iPhone: installed" in go() and count("install app") == n + 1)

    (top / "broken").touch()
    commit("ios/app.txt", "broken")
    commit("backend/s.txt", "three\n")
    out = go(code=1)
    ok("a broken build puts nothing in place, the server goes", "error: broken" in out and "server: in place" in out and (apps / "Lunokod.app/app.txt").read_text() == "phone off", out)
    (top / "broken").unlink()

    go()  # the Mac app has its hour from here
    env["LUNOKOD_MAC_EVERY"] = "12"
    n = count("variant=Mac Catalyst")
    commit("ios/app.txt", "soon")
    out = go()
    commit("ios/app.txt", "sooner")
    out += go()
    ok("the Mac app isn't built with each landing, the iPhone's is", count("variant=Mac Catalyst") == n and out.count("Mac app: not yet") == 2 and out.count("iPhone: installed") == 2, out)
    for _ in range(60):
        if (apps / "Lunokod.app/app.txt").exists() and (apps / "Lunokod.app/app.txt").read_text() == "sooner":
            break
        time.sleep(0.5)
    ok("the last one goes there by itself, once", (apps / "Lunokod.app/app.txt").read_text() == "sooner" and count("variant=Mac Catalyst") == n + 1, (top / "deliver/later.log").read_text())
    commit("ios/app.txt", "by name")
    ok("asked for by name it goes at once", "Mac app: installed" in go(project, "mac") and (apps / "Lunokod.app/app.txt").read_text() == "by name")

    # The server: once in a while, the last one by itself, by name at once.
    commit("backend/s.txt", "now\n")
    go()  # its time counts from here
    env["LUNOKOD_SERVER_EVERY"] = "6"
    n = count("make install")
    for text in ("soon\n", "sooner\n"):
        commit("backend/s.txt", text)
        out = go()
        ok("the server isn't installed with each landing, and it's said", "server: not yet" in out and count("make install") == n, out)
    for _ in range(40):
        if count("make install") > n:
            break
        time.sleep(0.5)
    time.sleep(1)
    ok("the last one goes there by itself, once", count("make install") == n + 1 and log.read_text().rstrip().endswith("sooner"), (top / "deliver/later.log").read_text())
    commit("backend/s.txt", "urgent\n")
    ok("asked for by name it goes at once", "server: in place" in go(project, "server") and log.read_text().rstrip().endswith("urgent"))
    env["LUNOKOD_SERVER_EVERY"] = env["LUNOKOD_MAC_EVERY"] = "0"

    # A build for the iPhone goes on for long: the server doesn't stand behind it, nor does one with nothing of its own for the iPhone.
    go()
    (top / "slow").touch()
    n = count("make install")
    commit("ios/app.txt", "long\n\nTask: hgm-a")
    first = start(project, "phone")
    time.sleep(1.5)
    commit("backend/s.txt", "beside\n\nTask: hgm-b")
    out = go(project, "server")
    ok("the server doesn't wait for a build", count("make install") == n + 1 and first.poll() is None, out)
    env["LUNOKOD_MAC_EVERY"] = "3600"
    out = go()
    ok("nor does who has nothing for the iPhone", "iPhone: not waited for: what's new for it is of hgm-a" in out and first.poll() is None, out)
    env["LUNOKOD_MAC_EVERY"] = "0"

    # The session is cut off, by a restart of the server say: the build goes on, and who asks again hears of it.
    n = count("xcodebuild")
    os.killpg(first.pid, signal.SIGKILL)
    first.communicate()
    out = go(project, "phone")
    ok("a run that was cut off goes on by itself", "nothing of it has changed" in out or "together with others' work" in out, out)
    ok("and isn't built twice", count("xcodebuild") == n and count("launch") > 0, out)
    (top / "slow").unlink()
    print("all ok")
finally:
    subprocess.run(["git", "-C", str(project), "worktree", "prune"], capture_output=True)
    shutil.rmtree(top, ignore_errors=True)
