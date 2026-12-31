#!/usr/bin/env python3
"""What a process takes, only looked at from outside: the processor, wake-ups, memory, the disk, the network (docs/speed.md).
tools/process-cost.py <pid> [seconds, 60] [children: count programs it starts too]"""
import ctypes, subprocess, sys, time
lib = ctypes.CDLL("/usr/lib/libproc.dylib")
names = "user system idle_wakeups interrupt_wakeups pageins wired resident footprint start exit cuser csystem cidle cinterrupt cpageins celapsed read written".split()
class Usage(ctypes.Structure):  # rusage_info_v4
    _fields_ = [("uuid", ctypes.c_uint8 * 16)] + [(n, ctypes.c_uint64) for n in names] + [("more", ctypes.c_uint64 * 40)]
class Base(ctypes.Structure): _fields_ = [("numer", ctypes.c_uint32), ("denom", ctypes.c_uint32)]
base = Base(); ctypes.CDLL(None).mach_timebase_info(ctypes.byref(base)); ms = base.numer / base.denom / 1e6

def usage(pid):
    u = Usage()
    if lib.proc_pid_rusage(pid, 4, ctypes.byref(u)): sys.exit(f"no process {pid}, or not ours")
    return {n: getattr(u, n) for n in names} | {"logical": u.more[16]}
def net(pid):
    out = subprocess.run(["nettop", "-P", "-x", "-L", "1", "-p", str(pid), "-J", "bytes_in,bytes_out"], capture_output=True, text=True).stdout.strip().split("\n")
    f = out[-1].split(",")
    return (int(f[1]), int(f[2])) if len(f) > 2 and f[1].isdigit() else (0, 0)
def measure(pid, secs=60):
    a, na, t = usage(pid), net(pid), time.time()
    time.sleep(secs)
    b, nb, took = usage(pid), net(pid), time.time() - t
    d = lambda n: (b[n] - a[n]) / took
    return {"cpu %": (d("user") + d("system")) * ms / 10, "programs' cpu %": (d("cuser") + d("csystem")) * ms / 10, "wake-ups/s": d("interrupt_wakeups"), "footprint MB": b["footprint"] / 1048576,
            "disk written KB/min": d("written") * 60 / 1024, "disk read KB/min": d("read") * 60 / 1024, "net in KB/min": (nb[0] - na[0]) / took * 60 / 1024, "net out KB/min": (nb[1] - na[1]) / took * 60 / 1024}
if __name__ == "__main__":
    print(", ".join(f"{k} {v:.2f}" for k, v in measure(int(sys.argv[1]), float(sys.argv[2]) if len(sys.argv) > 2 else 60).items()))
