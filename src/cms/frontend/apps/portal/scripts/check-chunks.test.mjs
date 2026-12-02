// @vitest-environment node
// F050-AC-02: manifest check — one dynamic chunk per workspace (facade or not), none in the entry's static import
// closure, none holding code of another workspace.
import { describe, expect, it } from 'vitest';
import { checkManifest, WORKSPACES } from './check-chunks.mjs';
import { describeWorkspaceChunks, workspaceChunkFileName } from './workspace-chunks.mjs';

const good = () => {
  const m = { 'index.html': { file: 'assets/index-a.js', isEntry: true, imports: ['_vendor.js'], dynamicImports: [] } };
  m['_vendor.js'] = { file: 'assets/vendor-b.js' };
  for (const w of WORKSPACES) {
    const key = `src/workspaces/${w}/index.tsx`;
    m['index.html'].dynamicImports.push(key);
    m[key] = { file: `assets/workspace-${w}-x.js`, isDynamicEntry: true, imports: ['_vendor.js'] };
  }
  return m;
};

describe('checkManifest', () => {
  it('accepts 5 lazy workspace chunks', () => {
    expect(checkManifest(good())).toEqual([]);
  });

  it('rejects a workspace imported statically by the entry', () => {
    const m = good();
    m['index.html'].imports.push('src/workspaces/live-ops/index.tsx');
    expect(checkManifest(m)).toEqual(['live-ops: statically imported by the entry chunk (loaded on /)']);
  });

  it('rejects a missing workspace chunk and a non-dynamic one', () => {
    const m = good();
    delete m['src/workspaces/game-ops/index.tsx'];
    m['src/workspaces/school-lms/index.tsx'].isDynamicEntry = false;
    expect(checkManifest(m)).toEqual(expect.arrayContaining(['game-ops: no chunk for src/workspaces/game-ops/index.tsx', 'school-lms: chunk is not a dynamic entry']));
  });
});

describe('checkManifest with the workspace chunk map (workspace-chunks.mjs)', () => {
  // school-lms lazy-loads some of its screens: its index is in a chunk without facade (manifest key `_index-…`)
  const noFacade = () => {
    const m = good();
    delete m['src/workspaces/school-lms/index.tsx'];
    m['index.html'].dynamicImports = m['index.html'].dynamicImports.filter((k) => !k.includes('school-lms'));
    m['index.html'].dynamicImports.push('_index-s.js');
    m['_index-s.js'] = { file: 'assets/workspace-school-lms-s.js', name: 'index', isDynamicEntry: true, imports: ['_vendor.js'] };
    const chunks = Object.fromEntries(WORKSPACES.map((w) => [w, [{ file: `assets/workspace-${w}-x.js`, facade: true, foreign: [] }]]));
    chunks['school-lms'] = [{ file: 'assets/workspace-school-lms-s.js', facade: false, foreign: [] }];
    return { m, chunks };
  };

  it('accepts a workspace chunk whose index is not the facade', () => {
    const { m, chunks } = noFacade();
    expect(checkManifest(m, chunks)).toEqual([]);
    expect(checkManifest(m)).toEqual(['school-lms: no chunk for src/workspaces/school-lms/index.tsx']);
  });

  it('rejects that chunk when the entry imports it statically or it is not named per workspace', () => {
    const { m, chunks } = noFacade();
    m['index.html'].imports.push('_index-s.js');
    m['_index-s.js'].file = 'assets/index-s.js';
    chunks['school-lms'][0].file = 'assets/index-s.js';
    expect(checkManifest(m, chunks)).toEqual(['school-lms: chunk file assets/index-s.js is not named per workspace', 'school-lms: statically imported by the entry chunk (loaded on /)']);
  });

  it('rejects a workspace chunk holding code of another workspace', () => {
    const { m, chunks } = noFacade();
    chunks['school-lms'][0].foreign = ['platform-admin'];
    expect(checkManifest(m, chunks)).toEqual(['school-lms: chunk assets/workspace-school-lms-s.js also holds code of workspace platform-admin']);
  });
});

describe('workspace-chunks.mjs', () => {
  const ROOT = '/r/src/cms/frontend/apps/portal/src';
  it('names workspace chunks by facade or by the workspace index they hold', () => {
    expect(workspaceChunkFileName({ facadeModuleId: `${ROOT}/workspaces/live-ops/dashboard/LiveDashboardPage.tsx`, moduleIds: [] })).toBe('assets/workspace-live-ops-[hash].js');
    expect(workspaceChunkFileName({ facadeModuleId: null, moduleIds: [`${ROOT}/workspaces/school-lms/common/api.ts`, `${ROOT}/workspaces/school-lms/index.tsx`] })).toBe('assets/workspace-school-lms-[hash].js');
    expect(workspaceChunkFileName({ facadeModuleId: null, moduleIds: [`${ROOT}/shared/dashboard/errors.tsx`] })).toBe('assets/[name]-[hash].js');
    expect(workspaceChunkFileName({ facadeModuleId: 'D:\\r\\src\\workspaces\\game-ops\\index.tsx', moduleIds: [] })).toBe('assets/workspace-game-ops-[hash].js');
  });

  it('maps each workspace index to its chunk, facade flag and modules of other workspaces', () => {
    const out = describeWorkspaceChunks([
      { fileName: 'assets/workspace-school-lms-s.js', facadeModuleId: null, moduleIds: [`${ROOT}/workspaces/school-lms/index.tsx`, `${ROOT}/workspaces/school-lms/common/ui.tsx`] },
      { fileName: 'assets/workspace-game-ops-g.js', facadeModuleId: `${ROOT}/workspaces/game-ops/index.tsx`, moduleIds: [`${ROOT}/workspaces/game-ops/index.tsx`, `${ROOT}/workspaces/platform-admin/i18n/index.ts`] },
      { fileName: 'assets/index-e.js', facadeModuleId: `${ROOT}/main.tsx`, moduleIds: [`${ROOT}/main.tsx`] },
    ]);
    expect(out).toEqual({
      'school-lms': [{ file: 'assets/workspace-school-lms-s.js', facade: false, foreign: [] }],
      'game-ops': [{ file: 'assets/workspace-game-ops-g.js', facade: true, foreign: ['platform-admin'] }],
    });
  });
});
