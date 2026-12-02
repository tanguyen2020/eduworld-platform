// F050-AC-02: after `vite build`, each of the 5 workspaces is its own dynamic chunk and the entry chunk does
// not import any of them statically (they load only when their route is opened). Reads dist/.vite/manifest.json and
// dist/.vite/workspace-chunks.json (workspace-chunks.mjs: the chunk holding each workspace index, needed when the index
// is not the chunk's facade because the workspace lazy-loads some of its own screens). A workspace chunk must not hold
// code of another workspace (ADR-0027 §3; lint: ew/no-cross-workspace-import).
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { WORKSPACES } from './workspace-chunks.mjs';

export { WORKSPACES };

/** Manifest key of the chunk holding the workspace index: its own key when it is the facade, else found by file. */
function chunkKeyOf(manifest, ws, held) {
  const facadeKey = `src/workspaces/${ws}/index.tsx`;
  if (manifest[facadeKey]) return facadeKey;
  if (held.length !== 1) return undefined;
  return Object.keys(manifest).find((k) => manifest[k].file === held[0].file);
}

/**
 * Returns problems (empty = OK) for a Vite manifest object and the workspace chunk map of workspace-chunks.mjs.
 * @param {Record<string, any>} manifest
 * @param {Record<string, { file: string; facade: boolean; foreign: string[] }[]>} [workspaceChunks]
 */
export function checkManifest(manifest, workspaceChunks = {}) {
  const problems = [];
  const entries = Object.entries(manifest);
  const entry = entries.find(([, c]) => c.isEntry);
  if (!entry) return ['no entry chunk in the manifest'];
  const staticClosure = new Set();
  const visit = (key) => {
    if (staticClosure.has(key)) return;
    staticClosure.add(key);
    for (const imp of manifest[key]?.imports ?? []) visit(imp);
  };
  visit(entry[0]);
  const files = [];
  for (const ws of WORKSPACES) {
    const held = workspaceChunks[ws] ?? [];
    if (held.length > 1) problems.push(`${ws}: index module in ${held.length} chunks (${held.map((h) => h.file).join(', ')})`);
    for (const h of held) if (h.foreign.length) problems.push(`${ws}: chunk ${h.file} also holds code of workspace ${h.foreign.join(', ')}`);
    const key = chunkKeyOf(manifest, ws, held);
    const chunk = key && manifest[key];
    if (!chunk) {
      problems.push(`${ws}: no chunk for src/workspaces/${ws}/index.tsx`);
      continue;
    }
    files.push(chunk.file);
    if (!chunk.isDynamicEntry) problems.push(`${ws}: chunk is not a dynamic entry`);
    else if (!/workspace-/.test(chunk.file)) problems.push(`${ws}: chunk file ${chunk.file} is not named per workspace`);
    if (staticClosure.has(key)) problems.push(`${ws}: statically imported by the entry chunk (loaded on /)`);
  }
  if (new Set(files).size !== files.length) problems.push('two workspaces share a chunk');
  return problems;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const dir = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'dist', '.vite');
  const manifest = JSON.parse(fs.readFileSync(path.join(dir, 'manifest.json'), 'utf8'));
  const workspaceChunks = JSON.parse(fs.readFileSync(path.join(dir, 'workspace-chunks.json'), 'utf8'));
  const problems = checkManifest(manifest, workspaceChunks);
  if (problems.length) {
    console.error(`check-chunks: ${problems.length} problem(s)\n  ${problems.join('\n  ')}`);
    process.exit(1);
  }
  for (const w of WORKSPACES) {
    const held = workspaceChunks[w]?.[0];
    const file = manifest[`src/workspaces/${w}/index.tsx`]?.file ?? held?.file;
    console.log(`  ${w} → ${file}${held && !held.facade ? ' (index not the facade: the chunk also serves its lazy screens)' : ''}`);
  }
  console.log('check-chunks: 5 workspace chunks, none loaded by the entry, none holding another workspace');
}
