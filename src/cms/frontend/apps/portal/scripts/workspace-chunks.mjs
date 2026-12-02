// F050-AC-02 (ADR-0027 §3/§7): which output chunk holds the index module of each portal workspace, written next to the
// Vite manifest (dist/.vite/workspace-chunks.json) for check-chunks.mjs, and the `workspace-<name>-[hash].js` file
// names. A workspace whose index lazy-loads some of its own screens (school-lms: F122, F081, F134, F080) shares its
// internal modules with those screens; Rollup keeps such modules in the workspace chunk (already loaded when a screen
// is opened) and the chunk exports them, so the index module is not the chunk's facade and the Vite manifest has no
// `src/workspaces/<name>/index.tsx` key. The workspace is still one lazy chunk; this file is how the build tells.

export const WORKSPACES = ['game-ops', 'content-studio', 'school-lms', 'platform-admin', 'live-ops'];

const norm = (id) => id.split('\\').join('/').split('?')[0];

/** Workspace whose index module this is (`…/src/workspaces/<name>/index.tsx`), else null. */
export function workspaceIndexOf(id) {
  const m = /\/src\/workspaces\/([^/]+)\/index\.tsx$/.exec(norm(id));
  return m && WORKSPACES.includes(m[1]) ? m[1] : null;
}

/** Workspace folder of any module (`…/src/workspaces/<name>/…`), else null. */
export function workspaceOfModule(id) {
  const m = /\/src\/workspaces\/([^/]+)\//.exec(norm(id));
  return m && WORKSPACES.includes(m[1]) ? m[1] : null;
}

/** chunkFileNames: a chunk whose facade is workspace code, or that holds a workspace index, is named after it. */
export function workspaceChunkFileName(chunk) {
  const ws = (chunk.facadeModuleId && workspaceOfModule(chunk.facadeModuleId)) || chunk.moduleIds.map(workspaceIndexOf).find(Boolean);
  return ws ? `assets/workspace-${ws}-[hash].js` : 'assets/[name]-[hash].js';
}

/**
 * Workspace → chunks holding its index module: file, whether the index is the facade, and the other workspaces whose
 * modules are in the same chunk (must be none: a workspace never imports another, ESLint ew/no-cross-workspace-import).
 * @param {{ fileName: string; facadeModuleId: string | null; moduleIds: string[] }[]} chunks
 */
export function describeWorkspaceChunks(chunks) {
  const out = {};
  for (const c of chunks) {
    for (const id of c.moduleIds) {
      const ws = workspaceIndexOf(id);
      if (!ws) continue;
      const foreign = [...new Set(c.moduleIds.map(workspaceOfModule).filter((w) => w && w !== ws))].sort();
      (out[ws] ??= []).push({ file: c.fileName, facade: !!c.facadeModuleId && workspaceIndexOf(c.facadeModuleId) === ws, foreign });
    }
  }
  return out;
}

/** Vite plugin (build only): emits dist/.vite/workspace-chunks.json. */
export function workspaceChunksPlugin() {
  return {
    name: 'eduworld:workspace-chunks',
    apply: 'build',
    generateBundle(_options, bundle) {
      const chunks = Object.values(bundle).filter((c) => c.type === 'chunk');
      this.emitFile({ type: 'asset', fileName: '.vite/workspace-chunks.json', source: `${JSON.stringify(describeWorkspaceChunks(chunks), null, 2)}\n` });
    },
  };
}
