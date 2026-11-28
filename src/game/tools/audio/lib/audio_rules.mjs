// Rules shared by lint_audio.mjs, manifest.mjs and their tests (F137 T022; ADR-0106; WORLD_RENDERING §8.4).
// The numbers are not written here (R33): loudness targets, tolerance, true peak and the size budgets are read from
// the owner registry docs/00-overview/CONFIG_DEFAULTS.md (`audio_loudness_targets`, `audio_core_budget`,
// `audio_zone_budget`). The licence allow list is the decision of ADR-0106 §4 (CC0-1.0 or MIT only).
import fs from 'node:fs';

export const ALLOWED_LICENSES = Object.freeze(['CC0-1.0', 'MIT']);
export const KINDS = Object.freeze(['music', 'ambience', 'sfx', 'ui', 'stinger']);
/** Longest clip per kind (seconds): SFX/UI ≤ 1 s, stinger ≤ 3 s (F137-AC-14). Music/ambience have no limit. */
export const MAX_DURATION_S = Object.freeze({ sfx: 1, ui: 1, stinger: 3 });
/** Channels per kind (ADR-0106 §7: SFX/UI mono, music/ambience stereo; stingers play on the SFX bus → mono). */
export const CHANNELS = Object.freeze({ music: 2, ambience: 2, sfx: 1, ui: 1, stinger: 1 });
/** Bus per kind (GODOT_ARCHITECTURE §10.3; ambience loops on SFX, F137-AC-27). */
export const BUS = Object.freeze({ music: 'Music', ambience: 'SFX', sfx: 'SFX', ui: 'SFX', stinger: 'SFX' });
/** Audio file extensions the lint looks for anywhere under the game project. */
export const AUDIO_EXTENSIONS = Object.freeze(['.ogg', '.oga', '.wav', '.mp3', '.flac', '.opus', '.m4a', '.aac', '.aif', '.aiff']);
/** Project-relative prefixes that are not shipped audio (test files are first-party MIT test doubles, F137-AC-32). */
export const SKIPPED_PREFIXES = Object.freeze(['tests/', 'addons/', '.godot/', 'build/', 'reports/', 'tools/audio/tests/']);
/** Short clips are looped to at least this length before the EBU R128 measure (integrated loudness needs 400 ms
 *  blocks; a 0.1 s click has none). The same rule is used by normalize.sh, so measure and target agree. */
export const MEASURE_MIN_S = 3;

const num = (s) => Number(String(s).replace('−', '-').replace(',', '.'));

/** Row cells of the CONFIG_DEFAULTS table for parameter `name` (backticked in the first cell), or null. */
export function configRow(markdown, name) {
  for (const line of markdown.split(/\r?\n/)) {
    const cells = line.split('|').map((c) => c.trim());
    if (cells.length > 3 && cells[1] === `\`${name}\``) return cells.slice(1, -1);
  }
  return null;
}

/** {targets: {kind: LUFS}, truePeakMax, tolerance, coreBudget, zoneBudget} from the CONFIG_DEFAULTS text. */
export function parseConfigDefaults(markdown) {
  const norm = (s) => s.replace(/−/g, '-');
  const loud = configRow(markdown, 'audio_loudness_targets');
  if (!loud) throw new Error('CONFIG_DEFAULTS has no `audio_loudness_targets` row');
  const v = norm(loud[1]);
  const pick = (re, what) => {
    const m = v.match(re);
    if (!m) throw new Error(`audio_loudness_targets: cannot read ${what} from "${loud[1]}"`);
    return num(m[1]);
  };
  const sfx = pick(/SFX\/UI\/stinger\s*(-?\d+(?:[.,]\d+)?)\s*LUFS/i, 'SFX/UI/stinger');
  const targets = {
    music: pick(/nhạc\s*(-?\d+(?:[.,]\d+)?)\s*LUFS/i, 'music'),
    ambience: pick(/ambience\s*(-?\d+(?:[.,]\d+)?)\s*LUFS/i, 'ambience'),
    sfx, ui: sfx, stinger: sfx,
  };
  const truePeakMax = pick(/true peak\s*≤\s*(-?\d+(?:[.,]\d+)?)\s*dBTP/i, 'true peak');
  const tolerance = pick(/±\s*(\d+(?:[.,]\d+)?)\s*LU/i, 'tolerance');
  const mb = (name) => {
    const row = configRow(markdown, name);
    if (!row) throw new Error(`CONFIG_DEFAULTS has no \`${name}\` row`);
    const m = row[1].match(/^(\d+(?:[.,]\d+)?)/);
    if (!m || !/MB/.test(row[2])) throw new Error(`${name}: expected "<N>" with unit MB, got "${row[1]}" / "${row[2]}"`);
    return Math.round(num(m[1]) * 1e6);
  };
  return { targets, truePeakMax, tolerance, coreBudget: mb('audio_core_budget'), zoneBudget: mb('audio_zone_budget') };
}

export function readConfigDefaults(file) {
  return parseConfigDefaults(fs.readFileSync(file, 'utf8'));
}

/**
 * Minimal Ogg Vorbis inspection (no decoding): the first page must carry the Vorbis identification header, the last
 * page gives the total sample count (granule position). Returns {ok, codec, channels, sampleRate, durationS, reason}.
 */
export function inspectOgg(buf) {
  if (buf.length < 58 || buf.toString('latin1', 0, 4) !== 'OggS') return { ok: false, reason: 'not an Ogg file' };
  const segments = buf[26];
  const body = 27 + segments;
  if (buf.length < body + 16) return { ok: false, reason: 'truncated Ogg page' };
  const head = buf.toString('latin1', body, body + 7);
  if (head === 'OpusHea') return { ok: false, codec: 'opus', reason: 'Ogg Opus, expected Ogg Vorbis' };
  if (head !== '\x01vorbis') return { ok: false, reason: 'Ogg stream is not Vorbis' };
  const channels = buf[body + 11];
  const sampleRate = buf.readUInt32LE(body + 12);
  // Last page: scan backwards for the capture pattern.
  let granule = -1n;
  for (let i = buf.length - 27; i >= 0; i--) {
    if (buf[i] === 0x4f && buf.toString('latin1', i, i + 4) === 'OggS') {
      granule = buf.readBigInt64LE(i + 6);
      break;
    }
  }
  if (granule < 0n || !sampleRate) return { ok: false, reason: 'no end granule position' };
  return { ok: true, codec: 'vorbis', channels, sampleRate, durationS: Number(granule) / sampleRate };
}

/** Glob-free path helpers: project-relative POSIX path of a `res://` path. */
export const fromRes = (p) => String(p).replace(/^res:\/\//, '');
