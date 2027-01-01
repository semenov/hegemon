#!/usr/bin/env python3
"""Puts what's in main where the user has it: GitHub, the iPhone, the Mac app, the real server. For a task after `lunokod task land`
(CLAUDE.md, In a copy of the project), and for the chat in the project's folder:

    tools/deliver.py              all of it, as far as it has changed since the last time
    tools/deliver.py ipad         the iPad only, when the matter is about it; also: push, phone, mac, server

Not with each landing, unless asked for by name: the Mac app is built once an hour at most, the server installed once in half an hour, as each
new one cuts off all that work (docs/restart.md). What lands sooner goes there with the next, which comes by itself when the time is over
(a process of its own waits for that; if it fails, the project's chat is told). A fix that can't wait, for lost messages or a crash:
`tools/deliver.py server`, then the whole.

Three lanes, each one at a time, with a folder and a lock of its own (lunokod use): GitHub and the server, the iPhone and the iPad, the Mac app.
So nobody waits for the server behind a build that waits for memory. Each takes main as it is when its turn comes, so what else has landed
meanwhile goes along, and those who waited see that theirs is in place and build nothing. Nobody waits for tasks that aren't finished.
The server goes first: it's in place in seconds, and it restarts minutes later. What's under way here then goes on, as it's nobody's child
(detached); the session that waited for it runs this once more, and hears how it went.
What it builds in is a clean worktree of main: nothing uncommitted gets in, neither the user's nor a task's.
At the end a line for each says what came of it, and only that may go into a report; the exit code is 1 if anything isn't in place.
"""
import contextlib, fcntl, json, os, re, shutil, subprocess, sys, time
from pathlib import Path

HERE = Path(__file__).resolve().parent.parent
OURS, WAS = Path.home() / ".lunokod", Path.home() / ".hegemon"
if WAS.is_dir() and not WAS.is_symlink():
    OURS = WAS  # until the server has moved it (docs/renaming.md)
HOME = Path(os.environ.get("LUNOKOD_DELIVER", OURS / "deliver"))
STATE = HOME / "lunokod.json"
APPS = Path(os.environ.get("LUNOKOD_APPS", "/Applications"))
SERVER = ["backend", "Makefile", "tools/sign.sh", "tools/go.sh"]
# What the app is made of: not its tests, but the server's texts, which it has too (project.yml).
APP = ["ios", "backend/russian.json", "backend/words", ":!ios/LunokodTests", ":!ios/LunokodUITests"]
PATHS = {"push": None, "phone": APP, "ipad": APP, "mac": APP, "server": SERVER}
NAMES = {"push": "GitHub", "phone": "iPhone", "ipad": "iPad", "mac": "Mac app", "server": "server"}
USUAL = ["push", "phone", "mac", "server"]
# The lock, the folder, what goes there. The server gives room to a build under lunokod-deliver first (goesFirst, backend/line_move.go).
LANES = {"server": ("lunokod-deliver-server", HOME / "lunokod-server", ["push", "server"]),
         "app": ("lunokod-deliver", HOME / "lunokod", ["phone", "ipad"]),
         "mac": ("lunokod-deliver-mac", HOME / "lunokod-mac", ["mac"])}
TREE = None  # this lane's

# Seconds from one to the next. With many tasks at once each landing built the Mac app, minutes of all the cores, and restarted the server.
EVERY = {"mac": float(os.environ.get("LUNOKOD_MAC_EVERY", 3600)), "server": float(os.environ.get("LUNOKOD_SERVER_EVERY", 1800))}
OFTEN = {"mac": "it's built once an hour at most", "server": "it's installed once in half an hour at most"}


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


def run(what, *cmd, at=None, limit=1800):
    print(f"  {what}: {' '.join(map(str, cmd))[:160]}", flush=True)
    log = HOME / f"{re.sub('[^a-z]+', '-', what.lower())}.log"
    with open(log, "w") as f:
        try:
            code = subprocess.run([str(c) for c in cmd], cwd=at or TREE, stdin=subprocess.DEVNULL, stdout=f, stderr=subprocess.STDOUT, timeout=limit).returncode
        except subprocess.TimeoutExpired:
            raise Failed(f"{what}: no end after {limit} s, see {log}")
    if code:
        text = log.read_text(errors="replace").splitlines()
        errors = [l for l in text if "error:" in l.lower()][:5] or text[-5:]
        raise Failed(f"{what} failed, see {log}\n    " + "\n    ".join(l[:300] for l in errors))


def heavy(*cmd):
    if os.environ.get("DELIVER_LATER"):  # no session's, but it waits for room like one
        return ["env", "LUNOKOD_CHAT=deliver", "lunokod", "heavy", "--memory", "3G", "--disk", "5G", "--", *cmd]
    if os.environ.get("LUNOKOD_CHAT") and not os.environ.get("LUNOKOD_HEAVY"):
        return ["lunokod", "heavy", "--memory", "3G", "--disk", "5G", "--", *cmd]
    return list(cmd)


built = {}  # a build serves the iPhone and the iPad; one that failed isn't tried twice


def app(kind, destination):
    if kind not in built:
        try:
            config = MAIN / "ios/Local.xcconfig"
            if config.exists():
                shutil.copy(config, TREE / "ios/Local.xcconfig")
            run(f"xcodegen for {kind}", "xcodegen", "generate", at=TREE / "ios")
            run(f"build for {kind}", *heavy("xcodebuild", "-jobs", "6", "-scheme", "Lunokod", "-configuration", "Debug", "-destination", destination,
                "-derivedDataPath", f"build/{kind}", "-allowProvisioningUpdates", "build"), at=TREE / "ios", limit=5400)
            built[kind] = None
        except Failed as e:
            built[kind] = e
    if built[kind]:
        raise built[kind]
    folder = {"device": "Debug-iphoneos", "mac": "Debug-maccatalyst"}[kind]
    return TREE / "ios/build" / kind / "Build/Products" / folder / "Lunokod.app"


def on_device(name):
    mine = MAIN / "docs/mine.md"  # not in git: the ids are the user's
    found = re.search(rf"^- The user's {name}\b[^\n]*?`([0-9A-F-]{{20,}})`", mine.read_text() if mine.exists() else "", re.M)
    if not found:
        raise Failed(f"no id of the {name} in {mine}")
    bundle = app("device", "generic/platform=iOS")
    run(f"install on the {name}", "xcrun", "devicectl", "device", "install", "app", "--device", found[1], bundle, limit=300)
    try:
        run(f"launch on the {name}", "xcrun", "devicectl", "device", "process", "launch", "--device", found[1], "--terminate-existing", "app.lunokod", limit=60)
    except Failed:
        return "installed, not launched (it's locked, perhaps)"
    return "installed and launched"


def on_mac():
    bundle, new, now = app("mac", "platform=macOS,variant=Mac Catalyst"), APPS / ".Lunokod.new.app", APPS / "Lunokod.app"
    shutil.rmtree(new, ignore_errors=True)
    run("copy the Mac app", "ditto", bundle, new)  # beside the old one: cut off here, that one is whole
    for one in (now, APPS / "Hegemon.app"):  # the second: the same app until Jan 1, 2027. Both at once would be one device twice
        subprocess.run(["pkill", "-f", f"^{one}/"])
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


@contextlib.contextmanager
def locked(path, wait=True):
    """Gives False if somebody has it and there's no waiting."""
    with open(path, "w") as f:
        try:
            fcntl.flock(f, fcntl.LOCK_EX | (0 if wait else fcntl.LOCK_NB))
        except OSError:
            yield False
            return
        yield True


def save(x, s):
    with locked(HOME / "state.lock"):  # the lanes go at the same time
        state = load()
        state[x] = s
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


def leave(x):
    """Leaves a process that puts x in place when its time comes, unless one waits already. It outlives the session and its folder."""
    subprocess.Popen([sys.executable, "-u", str(MAIN / "tools/deliver.py"), "--later", x], cwd="/", start_new_session=True,
                     env={k: v for k, v in os.environ.items() if not k.startswith(("LUNOKOD_", "HEGEMON_", "TOWER_")) or k in ("LUNOKOD_DELIVER", "LUNOKOD_APPS", "LUNOKOD_LOCKS", "LUNOKOD_MAC_EVERY", "LUNOKOD_SERVER_EVERY")},
                     stdin=subprocess.DEVNULL, stdout=open(HOME / "later.log", "a"), stderr=subprocess.STDOUT)


def later(x):
    with locked(HOME / f"later-{x}.lock", wait=False) as first:
        if not first:
            return 0  # one waits already, and takes main as it is then
        while (left := load().get(x, {}).get("ended", 0) + EVERY[x] - time.time()) > 0:
            time.sleep(min(left, 60))  # in small steps: the Mac sleeps meanwhile
    # From here on a new one may wait: what lands while this one builds isn't in it.
    os.environ["DELIVER_LATER"] = "1"
    mine = git("rev-parse", "refs/heads/main")
    code = deliver(mine, [x], named=True)
    if code:
        error = load().get(x, {}).get("error") or "see " + str(HOME / "later.log")
        subprocess.run(["lunokod", "send", MAIN.name, "--from", "deliver.py", "--key", f"{x}-app" if x == "mac" else x], text=True,
                       input=f"The {NAMES[x]} of main {mine[:7]} isn't in place, the one before it is. It needs a task:\n{error}")
    return code


def settled(x, asked, mine, head, named):
    """What there is to say of x if nothing is to be done now, and whether that's bad; else None."""
    s = load().get(x, {})
    at = s.get("in", "")
    if s.get("ended", 0) >= asked and within(mine, s.get("tried", "")):
        # Somebody's run that began with mine in main ended while this one waited: its outcome is mine too.
        return (f"NOT in place: {s['error']}", True) if s.get("error") else (f"{s['said']} (main {at[:7]}, together with others' work)", False)
    if not changed(x, at, head):
        return f"nothing of it has changed since main {at[:7]}, which is in place", False
    if x in EVERY and not named and not s.get("error") and (left := s.get("ended", 0) + EVERY[x] - time.time()) > 0:
        leave(x)
        return (f"not yet, {OFTEN[x]}: main as it is then goes there by itself in {int(left / 60) + 1} minutes" + (f" (main {at[:7]} is there)" if at else ""), False)
    return None


def of_others(x, lane, mine):
    """The tasks whose changes of x wait to be put in place, if they're all others' and somebody is at it: no reason to stand in line."""
    s = load().get(x, {})
    if x == "push" or not s.get("in") or s.get("error"):
        return ""
    with locked(HOME / f"{lane}.lock", wait=False) as free:
        if free:
            return ""
    task = lambda *a: git("log", "--format=%(trailers:key=Task,valueonly,separator=%x20)|", *a).replace("\n", "").split("|")[:-1]
    try:
        me, those = task("-1", mine)[0], task(f"{s['in']}..{mine}", "--", *PATHS[x])
    except (Failed, IndexError):
        return ""
    return ", ".join(sorted(set(those))) if me and those and all(those) and me not in those else ""


def tree(head):
    if not (TREE / ".git").exists():
        git("worktree", "prune")
        git("worktree", "add", "-q", "--detach", str(TREE), head)
    elif subprocess.run(["git", "-C", str(TREE), "rev-parse"], capture_output=True).returncode:
        git("worktree", "repair", str(TREE))  # the project's folder has another name since
    git("checkout", "-q", "-f", "--detach", head, at=TREE)
    git("clean", "-fdq", at=TREE)  # what git ignores stays: the builds


def lane(name, asked, mine, named, result, want):
    """One lane's part, with its lock held; what came of it goes into the file."""
    global TREE
    TREE = LANES[name][1]
    said, bad, ready = {}, False, False
    with locked(HOME / f"{name}.lock"):
        head = git("rev-parse", "refs/heads/main")
        for x in want:
            if done := settled(x, asked, mine, head, named):
                said[x], bad = done[0], bad or done[1]
                continue
            s = load().get(x, {})
            at = s.get("in", "")
            print(f"{NAMES[x]}: main {head[:7]}" + (f", before {at[:7]}" if at else ""), flush=True)
            try:
                if not ready and x != "push":
                    tree(head)
                    ready = True
                how = DO[x]()
                s.update({"in": head, "said": how, "error": ""})
                said[x] = f"{how} (main {head[:7]})"
            except (Failed, OSError) as e:
                bad = True
                s["error"] = str(e)
                said[x] = "NOT in place" + (f", main {at[:7]} is there" if at else "") + f": {e}"
            s.update({"tried": head, "ended": time.time()})
            save(x, s)
    aside = Path(result + ".new")
    aside.write_text(json.dumps({"said": said, "bad": bad}))
    aside.replace(result)
    return 0


def detached(cmd, log):
    """Starts it as nobody's child and in a session of its own: a restart of the server ends all that its sessions have started."""
    code = "import subprocess, sys; print(subprocess.Popen(sys.argv[2:], stdin=subprocess.DEVNULL, stdout=open(sys.argv[1], 'w'), stderr=subprocess.STDOUT, start_new_session=True).pid)"
    return int(subprocess.run([sys.executable, "-c", code, str(log), *cmd], check=True, capture_output=True, text=True, cwd=HERE).stdout)


def alive(pid):
    try:
        os.kill(pid, 0)
        return True
    except ProcessLookupError:
        return False


def deliver(mine, want, named):
    HOME.mkdir(parents=True, exist_ok=True)
    for old in HOME.glob("run-*"):  # of those whose session was cut off
        if time.time() - old.stat().st_mtime > 86400:
            old.unlink(missing_ok=True)
    said, bad = {}, False
    for name, (lock, _, has) in LANES.items():
        asked, todo = time.time(), []
        for x in [x for x in has if x in want]:
            if done := settled(x, asked, mine, git("rev-parse", "refs/heads/main"), named):
                said[x], bad = done[0], bad or done[1]
            elif not named and (whose := of_others(x, name, mine)):
                said[x] = f"not waited for: what's new for it is of {whose}, and is being put there by their own runs. If that's yours too: tools/deliver.py {x}"
            else:
                todo.append(x)
        if not todo:
            continue
        log = HOME / f"run-{name}-{os.getpid()}.log"
        result = log.with_suffix(".json")
        pid = detached(["lunokod", "use", lock, "--", sys.executable, "-u", str(Path(__file__).resolve()), "--lane", name, str(asked), mine, "named" if named else "usual", str(result), *todo], log)
        with open(log, errors="replace") as f:
            going = True
            while going:
                going = alive(pid)  # before the reading, so that its last words are read
                print(f.read(), end="", flush=True)
                time.sleep(0.2 if going else 0)
        try:
            came = json.loads(result.read_text())
        except (OSError, ValueError):
            came = {"said": {x: f"NOT in place: its run ended without a word, see {log}" for x in todo}, "bad": True}
        else:
            log.unlink(missing_ok=True)
            result.unlink(missing_ok=True)
        said.update(came["said"])
        bad = bad or came["bad"]
    print("\nWhat came of it:\n" + "\n".join(f"- {NAMES[x]}: {said[x]}" for x in PATHS if x in said), flush=True)
    return 1 if bad else 0


def main():
    args = sys.argv[1:]
    if args[:1] == ["--lane"]:
        return lane(args[1], float(args[2]), args[3], args[4] == "named", args[5], args[6:])
    if args[:1] == ["--later"] and args[1:] in (["mac"], ["server"]):
        return later(args[1])
    if args[:1] == ["--now"] and args[3:] == ["mac"]:  # from a process of before the lanes (Dec 31), which still waited for the Mac app's hour
        return deliver(args[2], ["mac"], named=True)
    if any(a not in PATHS for a in args):
        print(__doc__, file=sys.stderr)
        return 2
    mine = git("rev-parse", "HEAD")
    if not within(mine, "refs/heads/main"):
        print("What's here isn't in main yet: lunokod task merge, lunokod task land, then this. Nothing is installed from a branch.", file=sys.stderr)
        return 2
    if git("status", "--porcelain"):
        print("What isn't committed here stays out of it.", flush=True)
    os.environ.pop("GIT_DIR", None)
    os.chdir(HERE)
    return deliver(mine, args or USUAL, named=bool(args))


if __name__ == "__main__":
    try:
        sys.exit(main())
    except Failed as e:
        print(e, file=sys.stderr)
        sys.exit(1)
