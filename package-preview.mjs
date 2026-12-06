// Build a Debian archive using only Node built-ins, from a prebuilt ELF.
import { readFileSync, writeFileSync } from 'node:fs';
import { gzipSync } from 'node:zlib';
const name = 'tui-firewall-zh-preview';
const version = '1.2.0+zhpreview7';
const read = path => readFileSync(new URL(path, import.meta.url));
const elf = read(`../${name}`);
if (elf.subarray(0, 4).toString('hex') !== '7f454c46' || elf[4] !== 2 || elf[5] !== 1 || elf.readUInt16LE(18) !== 62) throw Error('expected a 64-bit x86 ELF');
const doc = `usr/share/doc/${name}/`;
const entries = [
  [`usr/bin/${name}`, elf, 0o755],
  [`${doc}copyright`, read('LICENSE'), 0o644],
  [`${doc}ZH-PREVIEW.md`, read('ZH-PREVIEW.md'), 0o644],
];
const installedSize = entries.reduce((sum, [, data]) => sum + Math.ceil(data.length / 1024), 0);
const control = Buffer.from(`Package: ${name}\nVersion: ${version}\nArchitecture: amd64\nMaintainer: Unofficial Preview <noreply@example.invalid>\nSection: utils\nPriority: optional\nInstalled-Size: ${installedSize}\nHomepage: https://github.com/tui-tools/tui-firewall\nDescription: Unofficial Simplified Chinese UI preview for tui-firewall\n Installs a separate command without replacing the upstream package.\n`);
function tar(entries) {
  const parts = [];
  for (const [name, data, mode, type = '0'] of entries) {
    const header = Buffer.alloc(512);
    function oct(value, offset, size) { header.write(value.toString(8).padStart(size - 1, '0') + '\0', offset, size, 'ascii'); }
    if (Buffer.byteLength(name) >= 100) throw Error(`tar path too long: ${name}`);
    header.write(name, 0, 100, 'ascii');
    oct(mode, 100, 8); oct(0, 108, 8); oct(0, 116, 8); oct(data.length, 124, 12); oct(0, 136, 12);
    header.fill(32, 148, 156); header[156] = type.charCodeAt(0);
    header.write('ustar\0', 257, 6, 'ascii'); header.write('00', 263, 2, 'ascii');
    const checksum = header.reduce((sum, b) => sum + b, 0);
    header.write(checksum.toString(8).padStart(6, '0') + '\0 ', 148, 8, 'ascii');
    parts.push(header, data, Buffer.alloc((512 - data.length % 512) % 512));
  }
  return Buffer.concat([...parts, Buffer.alloc(1024)]);
}
function ar(members) {
  const parts = [Buffer.from('!<arch>\n')];
  for (const [name, data] of members) {
    const fields = [[name+'/',16],['0',12],['0',6],['0',6],['100644',8],[String(data.length),10]];
    const header = fields.map(([value, length]) => value.padEnd(length, ' ')).join('') + '`\n';
    if (header.length !== 60) throw Error('invalid ar header');
    parts.push(Buffer.from(header), data);
    if (data.length % 2) parts.push(Buffer.from('\n'));
  }
  return Buffer.concat(parts);
}
// dpkg does not infer missing parent directories from file paths.
const dataEntries = [['./', Buffer.alloc(0), 0o755, '5']];
const seen = new Set();
for (const [path, ...file] of entries) {
  const segments = path.split('/');
  for (let i = 1; i < segments.length; i++) {
    const parent = './' + segments.slice(0, i).join('/') + '/';
    if (!seen.has(parent)) {
      dataEntries.push([parent, Buffer.alloc(0), 0o755, '5']);
      seen.add(parent);
    }
  }
  dataEntries.push(['./' + path, ...file]);
}
const members = [
  ['debian-binary', Buffer.from('2.0\n')],
  ['control.tar.gz', gzipSync(tar([['./control', control, 0o644]]))],
  ['data.tar.gz', gzipSync(tar(dataEntries))],
];
writeFileSync(new URL(`../${name}_${version}_amd64.deb`, import.meta.url), ar(members));
