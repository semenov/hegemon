#!/usr/bin/env python3
"""A bad network between the app, a relay and a server of its own, for BadNetTests and the UI test BadNet (docs/testing.md, A bad network).
tools/bad-net.py <empty dir with relayd and lunokod> <port>; ends on Ctrl-C, SIGTERM or GET /stop.

Three ways go through it, each spoiled by itself: `phone` (the app to the relay) and `mac` (the server to the relay), both on <port> and told apart by what they
ask for, `direct` (<port>+3, the app straight to the server). The relay itself is on <port>+1. Orders are GET requests to <port>+9:
  /net?way=phone&state=ok|hole|dead|cut|refuse|hotel&delay=<ms each way>&rate=<bytes a second>&loss=<0..1>
     hole: all is accepted and nothing passes (a lift); after it what was held goes on, but late, as TCP's repeats do
     dead: what's open now never passes anything again and doesn't say so, what's new is fine (another network, a NAT that forgot)
     cut: what's open now is broken, what's new is fine;  refuse: that, and nobody is let in;  hotel: a sign-in page answers everything
     loss: how often a piece waits for a repeat, 0.3 to 1.2 s. Without delay, rate or loss they're none.
  /server?do=off|on|restart|sleep|wake   sleep: stopped where it stands, its connections dead, as a Mac with its lid closed
  /relay?do=off|on
  /heard?text=<words>   how many times the agent was given a message with them
  /link   the pairing link, anew each time;  /log   what was ordered
  /port   the server's own for the direct way: without the server it refuses, as the real one does, while the door at <port>+3 takes all
"""
import atexit, http.server, json, os, random, signal, socket, subprocess, sys, threading, time, urllib.parse

S, PORT = os.path.abspath(sys.argv[1]), int(sys.argv[2])
HERE = os.path.dirname(os.path.abspath(__file__))
HOTEL = b"HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nContent-Length: 42\r\nConnection: close\r\n\r\n<html><body>Welcome! Sign in.</body></html"


def open_door(port, way):
    door = socket.socket()
    door.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    door.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 32768)  # or a slow way swallows megabytes at once
    door.bind(("127.0.0.1", port))
    door.listen(64)
    def accept():
        while True:
            a, _ = door.accept()
            threading.Thread(target=lambda a=a: way(a).take(a), daemon=True).start()
    threading.Thread(target=accept, daemon=True).start()

def whose(a):
    """The way of what has just come to the relay's port. A file is brought by one and fetched by the other."""
    a.settimeout(10)
    try: ask = a.recv(200, socket.MSG_PEEK)
    except OSError: ask = b""
    a.settimeout(None)
    return ways["mac" if ask.startswith((b"GET /v1/mac", b"GET /v1/blobs", b"GET /v1/about", b"POST /v1/", b"DELETE ")) else "phone"]


class Way:
    """One way, to the port `to`; `port`: a door of its own."""
    def __init__(self, to, port=None):
        self.to, self.lock = to, threading.RLock()
        self.state, self.delay, self.rate, self.loss = "ok", 0.0, 0, 0.0
        self.since, self.open, self.count = 0.0, set(), 0
        if port: open_door(port, lambda a: self)

    def set(self, state, delay, rate, loss):
        with self.lock:
            was, held = self.state, time.time() - self.since
            self.delay, self.rate, self.loss = delay, rate, loss
            if state in ("dead", "cut", "refuse", "hotel"):
                for c in list(self.open):
                    c.dead = True
                    if state != "dead":
                        c.close()
            if was == "hole" and state == "ok":
                for c in self.open:
                    if c.held: c.until = time.time() + min(held / 2, 20)
            self.state = {"dead": "ok", "cut": "ok"}.get(state, state)
            if state == "hole":
                self.since = time.time()
                for c in self.open: c.held = True

    def take(self, a):
        self.count += 1
        if self.state == "refuse":
            a.setsockopt(socket.SOL_SOCKET, socket.SO_LINGER, b"\1\0\0\0\0\0\0\0")
            a.close()
        elif self.state == "hotel": self.sign_in(a)
        else: Pair(self, a)

    def sign_in(self, a):
        try:
            a.settimeout(5)
            a.recv(4096)
            a.sendall(HOTEL)
            a.close()
        except OSError:
            pass


class Pair:
    def __init__(self, way, a):
        self.way, self.a, self.b, self.dead, self.until, self.held = way, a, None, False, 0.0, way.state == "hole"
        with way.lock: way.open.add(self)
        self.wait()  # the other end isn't reached before the way is open
        self.held = False
        try:
            self.b = socket.socket()
            self.b.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 32768)
            self.b.connect(("127.0.0.1", way.to))
        except OSError:
            return self.close()
        for s in (self.a, self.b): s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
        for x, y in ((self.a, self.b), (self.b, self.a)): threading.Thread(target=self.pump, args=(x, y), daemon=True).start()

    def wait(self):
        while self.dead or self.way.state == "hole" or time.time() < self.until:
            if self not in self.way.open: return
            time.sleep(0.02)

    def pump(self, x, y):
        late, news = [], threading.Condition()  # what's under way: (when it arrives, bytes)

        def deliver():
            while True:
                with news:
                    while not late: news.wait()
                    at, d = late.pop(0)
                    news.notify_all()
                time.sleep(max(0, at - time.time()))
                self.wait()
                try:
                    if not d: y.shutdown(socket.SHUT_WR); return
                    y.sendall(d)
                except OSError:
                    return self.close()
        threading.Thread(target=deliver, daemon=True).start()
        free = 0.0
        while True:
            self.wait()
            w = self.way
            try: d = x.recv(4096 if w.rate else 65536)
            except OSError: d = b""
            now = time.time()
            if w.rate:
                free = max(free, now) + len(d) / w.rate
                time.sleep(max(0, free - now))
            stall = random.uniform(0.3, 1.2) if w.loss and random.random() < w.loss else 0
            with news:
                at = time.time() + w.delay + stall
                late.append((max(at, late[-1][0]) if late else at, d))
                news.notify_all()
                while len(late) > 64: news.wait()
            if not d: return

    def close(self):
        with self.way.lock: self.way.open.discard(self)
        for s in (self.a, self.b):
            try: s and s.shutdown(socket.SHUT_RDWR)
            except OSError: pass
            try: s and s.close()
            except OSError: pass


def setting(rel): return os.path.join(S, rel)

env = {**os.environ, "LUNOKOD_STATE": setting("state"), "LUNOKOD_CONFIG": setting("config.json"), "PATH": setting("bin") + ":" + os.environ["PATH"],
       "LUNOKOD_AGENTS": "staged", "CLAUDE_MOCK_HEARD": setting("heard")}
for d in ("state", "data", "bin", "shots", "projects/shop"): os.makedirs(setting(d), exist_ok=True)
with open(os.path.join(HERE, "claude-mock.py")) as f, open(setting("bin/claude"), "w") as g: g.write(f.read())
os.chmod(setting("bin/claude"), 0o755)
subprocess.run(["git", "-C", setting("projects/shop"), "init", "-q"])
json.dump({"relay": f"ws://127.0.0.1:{PORT}", "projects_dir": setting("projects"), "mac_name": "studio"}, open(setting("config.json"), "w"))
procs = {}

def start(what):
    if what in procs: return
    log = open(setting(what + ".log"), "a")
    if what == "relay":
        e = {**os.environ, "PORT": str(PORT + 1), "DATA_DIR": setting("data"), "MAIL_FILE": setting("letter.txt"), "PUBLIC_URL": f"http://127.0.0.1:{PORT}"}
        procs[what] = subprocess.Popen([setting("relayd")], env=e, stdout=log, stderr=log)
    else:
        procs[what] = subprocess.Popen([setting("lunokod"), "serve"], env=env, stdout=log, stderr=log)

def end(what):
    p = procs.pop(what, None)
    if p:
        p.send_signal(signal.SIGCONT)
        p.terminate()
        try: p.wait(15)
        except subprocess.TimeoutExpired: p.kill(); p.wait()

atexit.register(lambda: [end(w) for w in ("server", "relay")])
ways = {"phone": Way(PORT + 1), "mac": Way(PORT + 1)}
open_door(PORT, whose)
start("relay"); time.sleep(0.5); start("server")
for _ in range(80):
    if os.path.exists(setting("state/direct.json")): break
    time.sleep(0.25)
ways["direct"] = Way(json.load(open(setting("state/direct.json")))["port"], PORT + 3)
ordered, began = [], time.time()

def order(path, q):
    if path == "/net":
        ways[q["way"]].set(q.get("state", "ok"), float(q.get("delay", 0)) / 1000, int(q.get("rate", 0)), float(q.get("loss", 0)))
    elif path == "/server":
        do = q["do"]
        if do in ("off", "restart"): end("server")
        if do in ("on", "restart"): start("server")
        if do == "sleep":
            procs["server"].send_signal(signal.SIGSTOP)
            for w in ("mac", "direct"): ways[w].set("dead", 0, 0, 0)
        if do == "wake": procs["server"].send_signal(signal.SIGCONT)
    elif path == "/relay":
        (end if q["do"] == "off" else start)("relay")
    elif path == "/heard":
        try: return str(sum(q["text"] in line for line in open(setting("heard"))))
        except OSError: return "0"
    elif path == "/link":
        out = subprocess.run([setting("lunokod"), "pair", "--no-wait"], env=env, capture_output=True, text=True).stdout
        return next(w for w in out.split() if w.startswith("lunokod://"))
    elif path == "/port": return str(ways["direct"].to)
    elif path == "/log": return "\n".join(ordered)
    elif path == "/stop": threading.Timer(0.2, lambda: os.kill(os.getpid(), signal.SIGTERM)).start()
    else: raise KeyError(path)
    return "ok"

class Orders(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        u = urllib.parse.urlparse(self.path)
        try: code, said = 200, order(u.path, dict(urllib.parse.parse_qsl(u.query)))
        except Exception as e: code, said = 500, repr(e)
        if u.path not in ("/heard", "/log"):
            ordered.append(f"{time.time() - began:.1f} {self.path}")
            print(ordered[-1], code, flush=True)
        self.send_response(code); self.end_headers(); self.wfile.write(said.encode())
    def log_message(self, *a): pass

signal.signal(signal.SIGTERM, lambda *a: sys.exit())
print("ready", flush=True)
try: http.server.ThreadingHTTPServer(("127.0.0.1", PORT + 9), Orders).serve_forever()
except KeyboardInterrupt: pass
