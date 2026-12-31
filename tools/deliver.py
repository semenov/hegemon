#!/usr/bin/env python3
"""Puts what's in main where the user has it: GitHub, the iPhone, the Mac app, the real server. For a task after `hegemon task land`
(CLAUDE.md, In a copy of the project), and for the chat in the project's folder:

    tools/deliver.py              all of it, as far as it has changed since the last time
    tools/deliver.py ipad         the iPad only, when the matter is about it; also: push, phone, mac, server

The Mac app, unless it's asked for by name, is built once an hour at most: what lands sooner goes there with the next, which comes by
itself at the end of the hour (a process of its own waits for that; if it fails, the project's chat is told).

One runs at a time (hegemon use hegemon-deliver). It takes main as it is when its turn comes, so what else has landed meanwhile goes
along, and those who waited see that theirs is in place and build nothing. Nobody waits for tasks that aren't finished.
It builds in a folder of its own, a clean worktree of main: nothing uncommitted gets in, neither the user's nor a task's.
At the end a line for each says what came of it, and only that may go into a report; the exit code is 1 if anything isn't in place.
"""
import fcntl, json, os, re, shutil, subprocess, sys, time
from pathlib import Path

HERE = Path(__file__).resolve().parent.parent
HOME = Path(os.environ.get("HEGEMON_DELIVER", Path.home() / ".hegemon/deliver"))
TREE, STATE = HOME / "hegemon", HOME / "hegemon.json"
APPS = Path(os.environ.get("HEGEMON_APPS", "/Applications"))
SERVER = ["backend", "Makefile", "tools/sign.sh", "tools/go.sh"]
# What the app is made of: not its tests, but the server's texts, which it has too (project.yml).
APP = ["ios", "backend/russian.json", ":!ios/HegemonTests", ":!ios/HegemonUITests"]
PATHS = {"push": None, "phone": APP, "ipad": APP, "mac": APP, "server": SERVER}
NAMES = {"push": "GitHub", "phone": "iPhone", "ipad": "iPad", "mac": "Mac app", "server": "server"}
USUAL = ["push", "phone", "mac", "server"]  # the server last: going over to it may cut off what still builds

MAC_EVERY = float(os.environ.get("HEGEMON_MAC_EVERY", 3600))  # with many tasks at once each landing built it, minutes of all the cores


class Failed(Exception):
    pass


def git(*args, at=HERE):
    r = subprocess.run(["git", "-C", str(at), *args], capture_output=True, text=True)
    if r.returncode:
        raise Failed(f"git {args[0]}: {r.stderr.strip()[-400:]}")
    return r.stdout.strip()


def within(old, new):
    return subprocess.run(["git", "-C", str(HERE), "merge-base", "--is-ancestor", old, new], capture_output=True).returncode == 0


MAIN = Path(git("rev-parse", "--path-format=absolute", "--git-common-dir")).parent


def run(what, *cmd, at=TREE, limit=1800):
    print(f"  {what}: {' '.join(map(str, cmd))[:160]}", flush=True)
    log = HOME / f"{re.sub('[^a-z]+', '-', what.lower())}.log"
    with open(log, "w") as f:
        try:
            code = subprocess.run([str(c) for c in cmd], cwd=at, stdin=subprocess.DEVNULL, stdout=f, stderr=subprocess.STDOUT, timeout=limit).returncode
        except subprocess.TimeoutExpired:
            raise Failed(f"{what}: no end after {limit} s, see {log}")
    if code:
        text = log.read_text(errors="replace").splitlines()
        errors = [l for l in text if "error:" in l.lower()][:5] or text[-5:]
        raise Failed(f"{what} failed, see {log}\n    " + "\n    ".join(l[:300] for l in errors))


def heavy(*cmd):
    if os.environ.get("DELIVER_LATER"):  # no session's, but it waits for room like one
        return ["env", "HEGEMON_CHAT=deliver", "hegemon", "heavy", "--memory", "3G", "--disk", "5G", "--", *cmd]
    if os.environ.get("HEGEMON_CHAT") and not os.environ.get("HEGEMON_HEAVY"):
        return ["hegemon", "heavy", "--memory", "3G", "--disk", "5G", "--", *cmd]
    return list(cmd)


built = {}  # a build serves the iPhone and the iPad; one that failed isn't tried twice


def app(kind, destination):
    if kind not in built:
        try:
            config = MAIN / "ios/Local.xcconfig"
            if config.exists():
                shutil.copy(config, TREE / "ios/Local.xcconfig")
            run("xcodegen", "xcodegen", "generate", at=TREE / "ios")
            run(f"build for {kind}", *heavy("xcodebuild", "-jobs", "6", "-scheme", "Hegemon", "-configuration", "Debug", "-destination", destination,
                "-derivedDataPath", f"build/{kind}", "-allowProvisioningUpdates", "build"), at=TREE / "ios", limit=5400)
            built[kind] = None
        except Failed as e:
            built[kind] = e
    if built[kind]:
        raise built[kind]
    folder = {"device": "Debug-iphoneos", "mac": "Debug-maccatalyst"}[kind]
    return TREE / "ios/build" / kind / "Build/Products" / folder / "Hegemon.app"


def on_device(name):
    mine = MAIN / "docs/mine.md"  # not in git: the ids are the user's
    found = re.search(rf"^- The user's {name}\b[^\n]*?`([0-9A-F-]{{20,}})`", mine.read_text() if mine.exists() else "", re.M)
    if not found:
        raise Failed(f"no id of the {name} in {mine}")
    bundle = app("device", "generic/platform=iOS")
    run(f"install on the {name}", "xcrun", "devicectl", "device", "install", "app", "--device", found[1], bundle, limit=300)
    try:
        run(f"launch on the {name}", "xcrun", "devicectl", "device", "process", "launch", "--device", found[1], "--terminate-existing", "ai.semenov.hegemon", limit=60)
    except Failed:
        return "installed, not launched (it's locked, perhaps)"
    return "installed and launched"


def on_mac():
    bundle, new, now = app("mac", "platform=macOS,variant=Mac Catalyst"), APPS / ".Hegemon.new.app", APPS / "Hegemon.app"
    shutil.rmtree(new, ignore_errors=True)
    run("copy the Mac app", "ditto", bundle, new)  # beside the old one: cut off here, that one is whole
    subprocess.run(["pkill", "-f", f"^{now}/"])
    shutil.rmtree(now, ignore_errors=True)
    new.rename(now)
    now.touch()  # the Dock keeps the icon by the date
    for left in (2, 1, 0):  # the old one may still be going
        time.sleep(1)
        try:
            run("open the Mac app", "open", now, limit=60)
            return "installed and opened"
        except Failed:
            if not left:
                return "installed, not opened"


def on_server():
    run("the server", "make", "install", limit=900)
    return "in place; the running one goes over to it by itself, in ten minutes at most"


def push():
    run("push", "git", "push", "origin", "main", at=HERE, limit=300)
    return "pushed"


DO = {"push": push, "phone": lambda: on_device("iPhone"), "ipad": lambda: on_device("iPad"), "mac": on_mac, "server": on_server}


def load():
    try:
        return json.loads(STATE.read_text())
    except (OSError, ValueError):
        return {}


def save(state):
    aside = STATE.with_suffix(".new")
    aside.write_text(json.dumps(state, indent=1))
    aside.replace(STATE)


def changed(x, old, new):
    if not old:
        return True
    if x == "push":
        return old != new
    try:
        return bool(git("diff", "--name-only", old, new, "--", *PATHS[x]))
    except Failed:  # a commit that's gone
        return True


def mac_later():
    """Leaves a process that builds the Mac app when its hour is over, unless one waits already. It outlives the session and its folder."""
    subprocess.Popen([sys.executable, "-u", str(MAIN / "tools/deliver.py"), "--later"], cwd="/", start_new_session=True,
                     env={k: v for k, v in os.environ.items() if not k.startswith("HEGEMON_") or k in ("HEGEMON_DELIVER", "HEGEMON_APPS", "HEGEMON_LOCKS", "HEGEMON_MAC_EVERY")},
                     stdin=subprocess.DEVNULL, stdout=open(HOME / "later.log", "a"), stderr=subprocess.STDOUT)


def later():
    lock = open(HOME / "later.lock", "w")
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        return 0  # one waits already, and takes main as it is then
    while (left := load().get("mac", {}).get("ended", 0) + MAC_EVERY - time.time()) > 0:
        time.sleep(min(left, 60))  # in small steps: the Mac sleeps meanwhile
    fcntl.flock(lock, fcntl.LOCK_UN)  # from here on a new one may wait: what lands while this one builds isn't in it
    mine = git("rev-parse", "refs/heads/main")
    r = subprocess.run(["hegemon", "use", "hegemon-deliver", "--", sys.executable, "-u", str(HERE / "tools/deliver.py"), "--now", str(time.time()), mine, "mac"],
                       env=os.environ | {"DELIVER_LATER": "1"})
    if r.returncode:
        error = load().get("mac", {}).get("error") or "see " + str(HOME / "later.log")
        subprocess.run(["hegemon", "send", MAIN.name, "--from", "deliver.py", "--key", "mac-app"], text=True,
                       input=f"The Mac app of main {mine[:7]} isn't in place, the one before it is. It needs a task:\n{error}")
    return r.returncode


def deliver(asked, mine, want, named=False):
    HOME.mkdir(parents=True, exist_ok=True)
    head, state, said, ready, bad = git("rev-parse", "refs/heads/main"), load(), [], False, False
    for x in want:
        s = state.setdefault(x, {})
        at = s.get("in", "")
        if s.get("ended", 0) >= asked and within(mine, s.get("tried", "")):
            # Somebody's run that began with mine in main ended while this one waited: its outcome is mine too.
            bad = bad or bool(s.get("error"))
            said.append(f"{NAMES[x]}: " + (f"NOT in place: {s['error']}" if s.get("error") else f"{s['said']} (main {at[:7]}, together with others' work)"))
            continue
        if not changed(x, at, head):
            said.append(f"{NAMES[x]}: nothing of it has changed since main {at[:7]}, which is in place")
            continue
        if x == "mac" and not named and not s.get("error") and (left := s.get("ended", 0) + MAC_EVERY - time.time()) > 0:
            mac_later()
            said.append(f"Mac app: not yet, it's built once an hour at most: main as it is then goes there by itself in {int(left / 60) + 1} minutes"
                        + (f" (main {at[:7]} is there)" if at else ""))
            continue
        print(f"{NAMES[x]}: main {head[:7]}" + (f", before {at[:7]}" if at else ""), flush=True)
        try:
            if not ready and x != "push":
                if not (TREE / ".git").exists():
                    git("worktree", "prune")
                    git("worktree", "add", "-q", "--detach", str(TREE), head)
                git("checkout", "-q", "-f", "--detach", head, at=TREE)
                git("clean", "-fdq", at=TREE)  # what git ignores stays: the builds
                ready = True
            how = DO["push"]() if x == "push" else DO[x]()
            s.update({"in": head, "said": how, "error": ""})
            said.append(f"{NAMES[x]}: {how} (main {head[:7]})")
        except (Failed, OSError) as e:
            bad = True
            s["error"] = str(e)
            said.append(f"{NAMES[x]}: NOT in place" + (f", main {at[:7]} is there" if at else "") + f": {e}")
        s.update({"tried": head, "ended": time.time()})
        save(state)
    print("\nWhat came of it:\n" + "\n".join("- " + l for l in said), flush=True)
    return 1 if bad else 0


def main():
    args = sys.argv[1:]
    if args[:1] == ["--now"]:
        return deliver(float(args[1]), args[2], args[3:] or USUAL, named=len(args) > 3)
    if args == ["--later"]:
        return later()
    if any(a not in PATHS for a in args):
        print(__doc__, file=sys.stderr)
        return 2
    mine = git("rev-parse", "HEAD")
    if not within(mine, "refs/heads/main"):
        print("What's here isn't in main yet: hegemon task merge, hegemon task land, then this. Nothing is installed from a branch.", file=sys.stderr)
        return 2
    if git("status", "--porcelain"):
        print("What isn't committed here stays out of it.", flush=True)
    want = [x for x in PATHS if x in args]  # none: the usual
    os.environ.pop("GIT_DIR", None)
    os.chdir(HERE)
    os.execvp("hegemon", ["hegemon", "use", "hegemon-deliver", "--", sys.executable, "-u", str(Path(__file__).resolve()), "--now", str(time.time()), mine, *want])


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Failed as e:
        print(e, file=sys.stderr)
        sys.exit(1)
