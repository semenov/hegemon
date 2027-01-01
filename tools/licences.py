"""Whose licence a library from Maven has: in its own .pom, or in the one it takes after. For tools/android-release.py and tools/linux-release.py."""
import glob, re

def libraries(tree):
    """What Gradle's tree of dependencies names, each once, with the version that's really taken; a line without one is only a rule."""
    return sorted({(g, a, to or v) for g, a, v, to in re.findall(r'--- ([\w.-]+):([\w.-]+)(?::([\w.-]+))?(?: -> ([\w.-]+))?', tree) if to or v})

def licence(store, g, a, v):
    for _ in range(6):
        pom = glob.glob(f'{store}/caches/modules-2/files-2.1/{g}/{a}/{v}/*/*.pom')
        if not pom: return []
        said = open(pom[0], errors='replace').read(); names = re.findall(r'<license>.*?<name>(.*?)</name>', said, re.S)
        if names: return [' '.join(n.split()) for n in names]
        up = re.search(r'<parent>(.*?)</parent>', said, re.S)
        if not up: return []
        g, a, v = (re.search(rf'<{t}>\s*(.*?)\s*</{t}>', up[1], re.S)[1] for t in ('groupId', 'artifactId', 'version'))
    return []

def table(store, tree):
    """The lines, and those with nothing found."""
    lines, unknown = [], []
    for g, a, v in libraries(tree):
        names = licence(store, g, a, v)
        if not names: unknown.append(f'{g}:{a}:{v}')
        lines.append(f"{g}:{a}:{v}\t{', '.join(names) or '?'}")
    return lines, unknown
