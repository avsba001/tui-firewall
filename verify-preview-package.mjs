// Check that each data member's parent has appeared as an actual directory.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { posix } from 'node:path';
import { gunzipSync } from 'node:zlib';
const ar = readFileSync(process.argv[2]);
assert.equal(ar.subarray(0, 8).toString(), '!<arch>\n');
const members = new Map();
for (let off = 8; off < ar.length;) {
  const h = ar.subarray(off, off+60);
  assert.equal(h.subarray(58, 60).toString(), '`\n');
  const name = h.subarray(0, 16).toString().trim().replace(/\/$/, '');
  const size = Number(h.subarray(48, 58).toString().trim());
  assert.ok(Number.isSafeInteger(size) && size >= 0 && off+60+size <= ar.length);
  members.set(name, ar.subarray(off+60, off+60+size));
  off += 60+size+size%2;
}
assert.deepEqual([...members.keys()], ['debian-binary', 'control.tar.gz', 'data.tar.gz']);
assert.equal(members.get('debian-binary').toString(), '2.0\n');
const tar = gunzipSync(members.get('data.tar.gz'));
const dirs = new Set();
const files = new Set();
for (let i = 0; i < tar.length && tar[i] !== 0;) {
  const name = tar.subarray(i, i+100).toString().split('\0')[0].replace(/\/$/, '');
  const size = parseInt(tar.subarray(i+124, i+136).toString(), 8);
  assert.ok(Number.isSafeInteger(size) && size >= 0 && i+512+size <= tar.length);
  const mode = parseInt(tar.subarray(i+100, i+108).toString(), 8);
  const type = String.fromCharCode(tar[i+156]);
  if (name !== '.') {
    const parent = name.slice(0, name.lastIndexOf('/'));
    assert.ok(dirs.has(parent), `${name} appears before its directory ${parent}`);
  }
  if (type === '5') {
    assert.equal(size, 0);
    assert.equal(mode, 0o755);
    dirs.add(name);
  } else {
    assert.equal(type, '0');
    if (posix.dirname(name) === './usr/bin') assert.equal(mode, 0o755);
    files.add(name);
  }
  i += 512 + Math.ceil(size/512)*512;
}
for (const name of ['usr/bin/tui-firewall-zh-preview','usr/share/doc/tui-firewall-zh-preview/copyright','usr/share/doc/tui-firewall-zh-preview/ZH-PREVIEW.md']) assert.ok(files.has('./'+name));
console.log(`${dirs.size} directories and ${files.size} files verified: all parent directories precede their files.`);
