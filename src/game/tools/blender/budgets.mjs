// SPDX-License-Identifier: MIT — EduWorld first-party (ADR-0107).
// Asset budgets of lint_models.mjs, read from the owner documents (R33): `character_asset_budget` of
// docs/00-overview/CONFIG_DEFAULTS.md and the asset table of docs/08-game-client/PERFORMANCE_BUDGET.md §8.
import fs from 'node:fs';

const num = (s) => {
  const m = String(s).trim().replace(',', '.').match(/^([\d.]+)\s*(k?)$/i);
  if (!m) return NaN;
  return Number(m[1]) * (m[2] ? 1000 : 1);
};

/** `| `name` | value | …` row of a Markdown table → value cell. */
function configCell(md, name) {
  const line = md.split('\n').find((l) => l.startsWith(`| \`${name}\` |`));
  if (!line) throw new Error(`CONFIG_DEFAULTS has no row \`${name}\``);
  return line.split('|')[2].trim();
}

/** Row of the §8 asset table whose first cell starts with `label`. */
function assetRow(md, label) {
  const sec = md.split(/\n## 8\. /)[1]?.split(/\n## 9\. /)[0];
  if (!sec) throw new Error('PERFORMANCE_BUDGET has no §8');
  const line = sec.split('\n').find((l) => l.startsWith(`| ${label}`));
  if (!line) throw new Error(`PERFORMANCE_BUDGET §8 has no row "${label}"`);
  return line.split('|').slice(1, -1).map((c) => c.trim());
}

const lodTriple = (cell) => {
  const m = cell.match(/≤\s*([\d.,]+k?)(?:\s*\/\s*([\d.,]+k?))?(?:\s*\/\s*([\d.,]+k?))?/i);
  if (!m) throw new Error(`no triangle budget in "${cell}"`);
  const a = num(m[1]);
  const b = m[2] ? num(m[2]) : a;
  const c = m[3] ? num(m[3]) : b;
  return [a, b, c];
};

/** "gói vùng ≤ 40 MB" of `build_size` (PERFORMANCE_BUDGET §11) → 40. */
function zonePackage(cell) {
  const m = cell.match(/gói vùng\s*≤\s*([\d.,]+)\s*MB/i);
  if (!m) throw new Error(`cannot read the zone package size of build_size: "${cell}"`);
  return num(m[1]);
}

export function readBudgets(configDefaultsPath, performanceBudgetPath) {
  const cfg = fs.readFileSync(configDefaultsPath, 'utf8');
  const perf = fs.readFileSync(performanceBudgetPath, 'utf8');
  const cab = configCell(cfg, 'character_asset_budget');
  const tri = cab.match(/LOD0\/1\/2:\s*([\d.,]+k?)\/([\d.,]+k?)\/([\d.,]+k?)/i);
  const atlas = cab.match(/atlas\s*(\d+)²/i);
  const bones = cab.match(/≤\s*(\d+)\s*xương/i);
  const mats = cab.match(/≤\s*(\d+)\s*material/i);
  if (!tri || !atlas || !bones || !mats) throw new Error(`cannot read character_asset_budget: "${cab}"`);
  const chrRow = assetRow(perf, 'Nhân vật người chơi');
  const infl = chrRow.join(' ').match(/≤\s*(\d+)\s*bone influence/i);
  if (!infl) throw new Error('PERFORMANCE_BUDGET §8 character row has no bone influence limit');
  const character = {
    tris: [num(tri[1]), num(tri[2]), num(tri[3])], atlas: Number(atlas[1]), bones: Number(bones[1]),
    materials: Number(mats[1]), influences: Number(infl[1]),
  };
  const zoneAtlas = assetRow(perf, 'Tòa nhà')[2].match(/(\d+)²\s*$/) || assetRow(perf, 'Tòa nhà')[2].match(/–\s*(\d+)²/);
  const env = {
    prop_small: { tris: lodTriple(assetRow(perf, 'Prop nhỏ')[1]) },
    prop_large: { tris: lodTriple(assetRow(perf, 'Prop lớn')[1]) },
    building: { tris: lodTriple(assetRow(perf, 'Tòa nhà')[1]) },
    vegetation: { tris: lodTriple(assetRow(perf, 'Thực vật lặp')[1].replace(/^Cây\s*/i, '')) },
    terrain: { tris: lodTriple(assetRow(perf, 'Mặt đất')[1]) },
    zone_atlas: zoneAtlas ? Number(zoneAtlas[1]) : 2048,
    lod_required_above: lodTriple(assetRow(perf, 'Prop lớn')[1])[1],
    zone_package_mb: zonePackage(configCell(cfg, 'build_size')),
  };
  return { character, env };
}
