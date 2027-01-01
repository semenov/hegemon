"""How much of the stack each function of the built app takes, the largest first: read from the machine code, so nothing has to run.
A phone's main thread has 1 MB for everything, SwiftUI's own nesting included (docs/testing.md, The stack).
Usage: stack-frames.py <Lunokod.app or a binary in it> [how many] [words in the name]. What a function takes while it runs, for views whose size is only known then, isn't in it."""
import os, re, subprocess, sys
at = sys.argv[1]; many = int(sys.argv[2]) if len(sys.argv) > 2 else 40; words = sys.argv[3] if len(sys.argv) > 3 else ''
if os.path.isdir(at):
    at = next(p for p in (f'{at}/Lunokod.debug.dylib', f'{at}/Contents/MacOS/Lunokod.debug.dylib', f'{at}/Lunokod', f'{at}/Contents/MacOS/Lunokod') if os.path.exists(p))
out = subprocess.Popen(['xcrun', 'llvm-objdump', '-d', '--no-show-raw-insn', '--no-leading-addr', '--macho', '--arch=arm64', at], stdout=subprocess.PIPE, text=True, errors='replace').stdout
num = lambda s: int(s, 0)
sizes, name, size, regs, lines = {}, None, 0, {}, 0
for l in out:
    if l.rstrip().endswith(':') and not l[0].isspace():
        if name: sizes[name] = size
        name, size, regs, lines = l.rstrip()[:-1], 0, {}, 0
        continue
    lines += 1
    if lines > 60: continue  # the prologue only
    if m := re.search(r'\bmovz?\s+[wx](\d+), #(-?\w+)(?:, lsl #(\d+))?', l): regs[m[1]] = num(m[2]) << int(m[3] or 0)
    elif m := re.search(r'\bmovk\s+[wx](\d+), #(\w+)(?:, lsl #(\d+))?', l):
        s = int(m[3] or 0); regs[m[1]] = regs.get(m[1], 0) & ~(0xffff << s) | num(m[2]) << s
    elif m := re.search(r'\bsub\s+sp, sp, #(\w+)(?:, lsl #(\d+))?', l): size += num(m[1]) << int(m[2] or 0)
    elif m := re.search(r'\bsub\s+sp, sp, x(\d+)', l): size += regs.get(m[1], 0)
    elif m := re.search(r'\[sp, #-(\w+)\]!', l): size += num(m[1])
if name: sizes[name] = size
top = sorted(sizes.items(), key=lambda x: -x[1])
names = subprocess.run(['xcrun', 'swift-demangle', '--simplified'], input='\n'.join(n for n, _ in top[:4000]), capture_output=True, text=True).stdout.splitlines()
shown = 0
for (_, s), n in zip(top, names):
    if words and words not in n: continue
    print(f'{s / 1024:8.1f} KB  {n[:200]}'); shown += 1
    if shown >= many: break
