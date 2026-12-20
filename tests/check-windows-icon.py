"""Confirm Wails' caption icon ID resolves to the actual embedded swallow sizes."""
from pathlib import Path
from struct import unpack_from
from sys import argv

exe = Path(argv[1]).read_bytes()
def u16(p):
    return unpack_from("<H", exe, p)[0]
def u32(p):
    return unpack_from("<I", exe, p)[0]

pe = u32(60)
sections = pe + 24 + u16(pe + 20)
rsrc = next(p for p in range(sections, sections + u16(pe + 6)*40, 40)
            if exe[p:p+5] == b".rsrc")
base, rva = u32(rsrc + 20), u32(rsrc + 12)

def entries(directory):
    count = u16(directory + 12) + u16(directory + 14)
    return {u32(i): base + (u32(i + 4) & 0x7fffffff)
            for i in range(directory + 16, directory + 16 + count*8, 8)}
def resource(kind, name):
    languages = entries(entries(entries(base)[kind])[name])
    data = next(iter(languages.values()))
    start = base + u32(data) - rva
    return exe[start:start+u32(data + 4)]

group = resource(14, 3)
sizes = set()
for i in range(unpack_from("<H", group, 4)[0]):
    pos = 6 + 14*i
    size = group[pos] or 256
    icon_id = unpack_from("<H", group, pos + 12)[0]
    assert resource(3, icon_id) == Path(f"dist/icon-{size}.png").read_bytes()
    sizes.add(size)
assert {16, 24, 32, 48, 256} <= sizes
print("Windows caption icon group 3 verified:", sorted(sizes))
