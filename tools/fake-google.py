#!/usr/bin/env python3
"""A pretend Google for the relay's notifications (relay/google.go): signs it in, takes a message and hands it to our app on an emulator the way
Google's services do, so that Firebase's own code in the app receives it, also when the app isn't running. tools/android-push.sh starts it.

  tools/fake-google.py <folder> <port> <the emulator's serial> <adb>

In the folder: account.json, for the relay's GOOGLE_PUSH_KEY; google.log, a line for each message. An address that begins with "dead" is no longer valid."""
import base64, http.server, json, os, shlex, subprocess, sys, time, urllib.parse

folder, port, serial, adb = sys.argv[1], int(sys.argv[2]), sys.argv[3], sys.argv[4]
app = "ai.semenov.hegemon"
key = subprocess.run(["openssl", "genpkey", "-algorithm", "RSA", "-pkeyopt", "rsa_keygen_bits:2048"], capture_output=True, text=True, check=True).stdout
with open(os.path.join(folder, "account.json"), "w") as f:
    json.dump({"type": "service_account", "project_id": "pretend", "private_key_id": "1", "private_key": key,
               "client_email": "push@pretend", "token_uri": f"http://127.0.0.1:{port}/token"}, f)


def note(line):
    with open(os.path.join(folder, "google.log"), "a") as f:
        f.write(line + "\n")


def deliver(m):
    high = "high" if m.get("android", {}).get("priority") == "HIGH" else "normal"
    extras = {"from": "1", "google.message_id": f"m{time.time_ns()}", "google.delivered_priority": high, "google.original_priority": high, **m["data"]}
    cmd = ["am", "broadcast", "--user", "0", "-a", "com.google.android.c2dm.intent.RECEIVE", "-n", f"{app}/com.google.firebase.iid.FirebaseInstanceIdReceiver",
           "--el", "google.sent_time", str(int(time.time() * 1000))]
    if high == "high":
        cmd += ["-f", "0x10000000"]  # as a message of high priority comes: in the foreground's queue
    for k, v in extras.items():
        cmd += ["--es", k, v]
    # Only Google's services may send this; root may too. For one of high priority they let the app start its service from the background for a while. Without
    # that Firebase's code gets it another way, but leaves it in its queue, and the next one, when a start works, waits behind it unseen.
    let = f"cmd deviceidle tempwhitelist -d 10000 {app} >/dev/null; " if high == "high" else ""
    r = subprocess.run([adb, "-s", serial, "shell", let + "su 0 " + shlex.join(cmd)], capture_output=True, text=True, timeout=30)
    return "delivered" if "Broadcast completed" in r.stdout else "NOT delivered: " + (r.stdout + r.stderr).strip()[-300:]


class Google(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        if self.path == "/token":
            claims = urllib.parse.parse_qs(body.decode())["assertion"][0].split(".")[1]
            note("signed in: " + base64.urlsafe_b64decode(claims + "==").decode())
            return self.say(200, {"access_token": "pretend", "expires_in": 3600})
        if self.path != "/v1/projects/pretend/messages:send" or self.headers.get("Authorization") != "Bearer pretend":
            return self.say(401, {"error": {"status": "UNAUTHENTICATED"}})
        m = json.loads(body)["message"]
        if m["token"].startswith("dead"):
            note("a dead address")
            return self.say(404, {"error": {"status": "NOT_FOUND", "details": [{"errorCode": "UNREGISTERED"}]}})
        size = sum(len(k) + len(v) for k, v in m["data"].items())
        note(f"{m['android']['priority']}, {sorted(m['data'])}, {size} bytes: {deliver(m)}")
        self.say(200, {"name": "projects/pretend/messages/1"})

    def say(self, status, o):
        b = json.dumps(o).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)

    def log_message(self, *a):
        pass


http.server.ThreadingHTTPServer(("127.0.0.1", port), Google).serve_forever()
