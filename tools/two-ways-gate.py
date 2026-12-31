"""Passes on what comes to <address>:<port> to <address>:<to>; ended, all its connections are cut (tools/two-ways.sh)."""
import socket, sys, threading
at, port, to = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])

def pump(a, b):
    try:
        while d := a.recv(65536):
            b.sendall(d)
    except OSError:
        pass
    for s in (a, b):
        try: s.shutdown(socket.SHUT_RDWR)
        except OSError: pass

door = socket.create_server((at, port))
while True:
    a, _ = door.accept()
    try: b = socket.create_connection((at, to))
    except OSError: a.close(); continue
    for x, y in ((a, b), (b, a)): threading.Thread(target=pump, args=(x, y), daemon=True).start()
