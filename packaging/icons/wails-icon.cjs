// Wails v2.17.4 loads RT_GROUP_ICON #3 for the native Windows caption.
// rsrc assigns #1. Change only the single group's numeric name in the
// generated COFF directory, preserving all RT_ICON payloads and relocations.
const fs = require("node:fs");
const assert = require("node:assert/strict");
const file = process.argv[2];
const data = fs.readFileSync(file);
const word = (i) => data.readUInt16LE(i);
const dword = (i) => data.readUInt32LE(i);
assert.equal(word(0), 0x8664);
assert.equal(word(2), 1);
const section = 20 + word(16);
assert.equal(data.toString("ascii", section, section + 5), ".rsrc");
const base = dword(section + 20);
function ids(dir) {
  assert.equal(word(dir + 12), 0);
  return Array.from({ length: word(dir + 14) }, (_, i) => dir + 16 + i * 8);
}
const group = ids(base).find((at) => dword(at) === 14);
assert.ok(group, "RT_GROUP_ICON missing");
const offset = dword(group + 4);
assert.ok(offset >>> 31);
const names = ids(base + (offset & 0x7fffffff));
assert.equal(names.length, 1);
assert.equal(dword(names[0]), 1);
data.writeUInt32LE(3, names[0]);
fs.writeFileSync(file, data);
