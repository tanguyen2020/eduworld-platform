#!/usr/bin/env node
// Size gate of the client artifacts (F133 T012, F133-AC-04, NFR-PERF-006). Limits (CONFIG_DEFAULTS `build_size`)
// are read from their owner, PERFORMANCE_BUDGET §11 (R33) — never typed here:
//   - Android installer (each APK/AAB), iOS installer (IPA or zipped .xcarchive): file size;
//   - Web first download: Brotli size of every file of the Web export folder (what the CDN serves pre-compressed);
//   - each zone bundle (.pck): Brotli size ("≤ 40 MB nén");
//   - textured characters (F138 T035, F138-AC-26): the Brotli size of the kit's entries inside the Web core PCK
//     (imported `.glb` scenes + atlas of assets/models/chr/textured, read from the PCK file table) against
//     `chr_textured_core_budget` of CONFIG_DEFAULTS (--defaults, R33);
//   - imported zone kits (F140 T022, F140-AC-16): the Brotli size of the social_zone playground entries (kit `.glb`
//     scenes + atlas, Playground scene, navmesh, lightmap) inside the Web PCK against the zone package limit;
//   - audio (F137 T038, F137-AC-29): with --audio=<report of `lint_audio.mjs --budget --json`>, one row per catalog
//     bundle (core ≤ audio_core_budget, each zone ≤ audio_zone_budget). The limits are the ones the lint read from
//     CONFIG_DEFAULTS (R33), copied from the report, so the release report blocks on them next to the Web download.
// 1 MB = 1 000 000 bytes (the stricter reading). Brotli quality 9 is a little larger than the quality the CDN upload
// uses, so the gate errs on the safe side.
//
//   node scripts/godot/check-build-size.mjs [--android=<apk|aab>]… [--ios=<ipa>] [--web=<dir>] [--bundles=<dir>] \
//        [--audio=<lint_audio budget json>] [--report=<file.md>] [--json=<file.json>] [--budget=<markdown file, default docs/…/PERFORMANCE_BUDGET.md>]
//        [--defaults=<markdown file, default docs/…/CONFIG_DEFAULTS.md>]
// Exit 0 within budget, 1 over budget, 2 usage error (nothing to measure, missing file). The Markdown report is
// attached to each release (F133-AC-04).
import fs from 'node:fs';
import path from 'node:path';
import zlib from 'node:zlib';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const DEFAULT_BUDGET = path.join(here, '..', '..', 'docs', '08-game-client', 'PERFORMANCE_BUDGET.md');
const DEFAULT_DEFAULTS = path.join(here, '..', '..', 'docs', '00-overview', 'CONFIG_DEFAULTS.md');
/** Imported files of the textured character kit inside a PCK (F138): the `.glb` scenes / atlas textures of
 * assets/models/chr/textured as `.godot/imported/<file>-<md5>.<ext>` and their `.import` files. */
const CHR_TEXTURED = /(^|\/)(?:chr|anim)_[a-z0-9_]+_a(?:\.glb|_albedo\.png)(?:-[0-9a-f]{32}\.[a-z0-9.]+|\.import)$/;
const ROWS = {
  android: /^Bản cài Android/,
  ios: /^Bản cài iOS/,
  web: /^Web tải đầu/,
  bundle: /^Gói nội dung mỗi vùng/,
  cache: /^Bộ nhớ cache nội dung/,
};
const UNIT = { KB: 1e3, MB: 1e6, GB: 1e9 };

/** Byte limits of §11 of PERFORMANCE_BUDGET (Markdown text). */
export function parseBudget(markdown) {
  const start = markdown.search(/^## 11\./m);
  if (start < 0) throw new Error('check-build-size: §11 not found in the budget document');
  const rest = markdown.slice(start + 1);
  const end = rest.search(/^## /m);
  const section = end >= 0 ? rest.slice(0, end) : rest;
  const out = {};
  for (const line of section.split(/\r?\n/)) {
    const cells = line.split('|').map((c) => c.trim());
    if (cells.length < 4) continue;
    for (const [key, re] of Object.entries(ROWS)) {
      if (!re.test(cells[1])) continue;
      const m = cells[2].match(/≤\s*([0-9]+(?:[.,][0-9]+)?)\s*(KB|MB|GB)/);
      if (!m) throw new Error(`check-build-size: no "≤ N MB" limit in the row "${cells[1]}"`);
      out[key] = Math.round(Number(m[1].replace(',', '.')) * UNIT[m[2]]);
    }
  }
  for (const [key, label] of [['android', 'Android'], ['ios', 'iOS'], ['web', 'Web'], ['bundle', 'bundle']]) {
    if (!(key in out)) throw new Error(`check-build-size: §11 has no ${label} limit row`);
  }
  return out;
}

/** `chr_textured_core_budget` (MB nén) of CONFIG_DEFAULTS (Markdown text) in bytes. */
export function parseChrBudget(markdown) {
  const line = markdown.split(/\r?\n/).find((l) => l.startsWith('| `chr_textured_core_budget`'));
  const m = line && line.split('|')[2].match(/([0-9]+(?:[.,][0-9]+)?)/);
  if (!m) throw new Error('check-build-size: no chr_textured_core_budget row in CONFIG_DEFAULTS');
  return Math.round(Number(m[1].replace(',', '.')) * UNIT.MB);
}

/** File table of a Godot 4 PCK (format 2: directory after the header; format 3, Godot 4.4+: at `dir_offset`):
 * [{path, offset, size}] with absolute offsets. Encrypted directories are refused. */
export function pckEntries(buf) {
  if (buf.length < 24 || buf.toString('latin1', 0, 4) !== 'GDPC') throw new Error('check-build-size: not a PCK (GDPC magic)');
  const version = buf.readUInt32LE(4);
  const flags = buf.readUInt32LE(20);
  if (flags & 1) throw new Error('check-build-size: encrypted PCK directory');
  const fileBase = Number(buf.readBigUInt64LE(24));
  let at;
  if (version >= 3) at = Number(buf.readBigUInt64LE(32));
  else if (version === 2) at = 32 + 16 * 4;
  else throw new Error(`check-build-size: PCK format ${version} not supported`);
  const relative = (flags & 2) !== 0;
  const count = buf.readUInt32LE(at); at += 4;
  const out = [];
  for (let i = 0; i < count; i++) {
    const len = buf.readUInt32LE(at); at += 4;
    const name = buf.toString('utf8', at, at + len).replace(/\0+$/, ''); at += len;
    const offset = Number(buf.readBigUInt64LE(at)); at += 8;
    const size = Number(buf.readBigUInt64LE(at)); at += 8;
    at += 16; // md5
    at += 4; // flags
    out.push({ path: name.replace(/^res:\/\//, ''), offset: relative ? fileBase + offset : offset, size });
  }
  return out;
}

/** Entries of the imported environment kit of a zone inside a PCK (F140 T022, F140-AC-16): the playground `.glb`
 * scenes / atlas (`prop_playground_*`, `env_playground_*`, `veg_*` of assets/models/{prop,env,veg}/textured), the
 * generated scene, its navmesh and lightmap. */
const ZONE_KITS = {
  social_zone: [
    /(^|\/)(?:prop_playground_|env_playground_|veg_)[a-z0-9_]+(?:\.glb|_albedo\.png)(?:-[0-9a-f]{32}\.[a-z0-9.]+|\.import)$/,
    /(^|\/)scenes\/world\/zones\/social_zone\/(?:Playground\.tscn|navmesh_social_zone\.res|Zone\.lmbake|Zone\.exr)/,
    /-Playground\.scn$/,
  ],
};

/** Brotli bytes and count of the entries of the imported kit of `zone` in a PCK buffer. */
export function zoneKitBytes(buf, zone) {
  let bytes = 0;
  let files = 0;
  for (const e of pckEntries(buf)) {
    if (!(ZONE_KITS[zone] || []).some((re) => re.test(e.path))) continue;
    bytes += brotli(buf.subarray(e.offset, e.offset + e.size));
    files += 1;
  }
  return { bytes, files };
}

/** Brotli bytes and count of the textured character entries of a PCK buffer. */
export function chrTexturedBytes(buf) {
  let bytes = 0;
  let files = 0;
  for (const e of pckEntries(buf)) {
    if (!CHR_TEXTURED.test(e.path)) continue;
    bytes += brotli(buf.subarray(e.offset, e.offset + e.size));
    files += 1;
  }
  return { bytes, files };
}

const brotli = (buf) => zlib.brotliCompressSync(buf, { params: { [zlib.constants.BROTLI_PARAM_QUALITY]: 9,
  [zlib.constants.BROTLI_PARAM_SIZE_HINT]: buf.length } }).length;

function filesOf(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
    e.isDirectory() ? filesOf(path.join(dir, e.name)) : [path.join(dir, e.name)]);
}

/** Rows {name, kind, bytes, limit, ok, how} for the given artifacts. */
export function measure({ android = [], ios = [], web = '', bundles = '', audio = null, chr = 0 }, budget) {
  const rows = [];
  const row = (name, kind, bytes, how, limit = budget[kind]) => rows.push({ name, kind, bytes, limit, ok: bytes <= limit, how });
  for (const f of [].concat(android)) row(`android ${path.basename(f)}`, 'android', fs.statSync(f).size, 'file size');
  for (const f of [].concat(ios)) row(`ios ${path.basename(f)}`, 'ios', fs.statSync(f).size, 'file size');
  if (web) {
    const total = filesOf(web).reduce((sum, f) => sum + brotli(fs.readFileSync(f)), 0);
    row('web first download', 'web', total, 'Brotli, all files');
    const pck = filesOf(web).find((f) => f.endsWith('.pck'));
    if (chr > 0 && pck) {
      const kit = chrTexturedBytes(fs.readFileSync(pck));
      row('chr textured core', 'chr', kit.bytes, `Brotli, ${kit.files} files of ${path.basename(pck)}`, chr);
    }
    if (pck) {
      for (const zone of Object.keys(ZONE_KITS)) {
        const kit = zoneKitBytes(fs.readFileSync(pck), zone);
        if (kit.files) row(`zone ${zone} playground`, 'bundle', kit.bytes, `Brotli, ${kit.files} files of ${path.basename(pck)}`);
      }
    }
  }
  if (bundles) {
    for (const f of filesOf(bundles).filter((f) => f.endsWith('.pck')).sort()) {
      row(`bundle ${path.basename(f)}`, 'bundle', brotli(fs.readFileSync(f)), 'Brotli');
    }
  }
  if (audio) {
    for (const b of audioBudget(audio)) row(`audio ${b.bundle}`, 'audio', b.bytes, `lint_audio --budget (${b.files} files)`, b.limit);
  }
  return rows;
}

/** Budget rows [{bundle, bytes, limit, files}] of a `lint_audio.mjs --budget --json` report; throws when it has none. */
export function audioBudget(report) {
  const rows = Array.isArray(report?.budget) ? report.budget : [];
  if (rows.length === 0) throw new Error('check-build-size: the audio report has no budget rows (run lint_audio.mjs with --budget --json)');
  for (const b of rows) {
    if (typeof b.bundle !== 'string' || !Number.isFinite(b.bytes) || !Number.isFinite(b.limit) || b.limit <= 0) {
      throw new Error('check-build-size: malformed audio budget row');
    }
  }
  return rows;
}

const mb = (n) => `${(n / 1e6).toFixed(2)} MB`;

export function renderReport(rows, budget) {
  const lines = [
    '# Báo cáo dung lượng client (F133-AC-04)',
    '',
    'Ngưỡng `build_size` đọc từ `docs/08-game-client/PERFORMANCE_BUDGET.md` §11 (1 MB = 1 000 000 byte).',
    '',
    '| Artifact | Cách đo | Dung lượng | Ngưỡng | Kết quả |',
    '|---|---|---|---|---|',
    ...rows.map((r) => `| ${r.name} | ${r.how} | ${mb(r.bytes)} | ${mb(r.limit)} | ${r.ok ? '✅' : '❌ vượt'} |`),
    '',
    `Cache thiết bị tối đa: ${budget.cache ? mb(budget.cache) : '—'} (client tự xóa LRU, không đo ở CI).`,
  ];
  return lines.join('\n') + '\n';
}

function main(argv) {
  const opts = { android: [], ios: [], web: '', bundles: '', audio: '', report: '', json: '', budget: DEFAULT_BUDGET,
    defaults: DEFAULT_DEFAULTS };
  for (const a of argv) {
    const m = a.match(/^--([a-z]+)=(.*)$/);
    if (!m || !(m[1] in opts)) { console.error(`check-build-size: unknown argument ${a}`); return 2; }
    if (Array.isArray(opts[m[1]])) opts[m[1]].push(m[2]); else opts[m[1]] = m[2];
  }
  const inputs = [...opts.android, ...opts.ios, opts.web, opts.bundles, opts.audio].filter(Boolean);
  if (inputs.length === 0) { console.error('usage: check-build-size.mjs --android=… --ios=… --web=<dir> --bundles=<dir>'); return 2; }
  for (const f of inputs) if (!fs.existsSync(f)) { console.error(`check-build-size: ${f} not found`); return 2; }
  const budget = parseBudget(fs.readFileSync(opts.budget, 'utf8'));
  const audio = opts.audio ? JSON.parse(fs.readFileSync(opts.audio, 'utf8')) : null;
  const chr = opts.web ? parseChrBudget(fs.readFileSync(opts.defaults, 'utf8')) : 0;
  const rows = measure({ ...opts, audio, chr }, budget);
  const text = renderReport(rows, budget);
  process.stdout.write(text);
  if (opts.report) fs.writeFileSync(opts.report, text);
  if (opts.json) fs.writeFileSync(opts.json, JSON.stringify({ budget, rows }, null, 2) + '\n');
  const over = rows.filter((r) => !r.ok);
  for (const r of over) {
    const owner = r.kind === 'chr' ? 'chr_textured_core_budget' : r.kind !== 'audio' ? 'PERFORMANCE_BUDGET §11'
      : r.name === 'audio core' ? 'audio_core_budget' : 'audio_zone_budget';
    console.error(`check-build-size: ${r.name} ${mb(r.bytes)} > ${mb(r.limit)} (${owner})`);
  }
  return over.length ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === path.resolve(process.argv[1])) {
  try { process.exit(main(process.argv.slice(2))); } catch (e) { console.error(e.message); process.exit(2); }
}
