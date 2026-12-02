// ESLint rule ew/no-cross-workspace-import (F050-AC-02, ADR-0027 §3/§7, ADMIN_PORTAL §1.2): code of one portal workspace
// (apps/portal/src/workspaces/<name>/) never imports code of another workspace. Each workspace is its own lazy chunk;
// a cross import makes Rollup merge workspace code into a shared chunk (check-chunks fails) and couples the workspaces.
// Pieces used by several workspaces live in apps/portal/src/shared/ (or packages/ops-ui when they are generic UI).
import path from 'node:path';

const WORKSPACES_DIR = /\/apps\/portal\/src\/workspaces\/([^/]+)\//;

/** Workspace folder of an absolute path, or null when the path is outside apps/portal/src/workspaces/<name>/. */
export function workspaceOf(file) {
  const m = WORKSPACES_DIR.exec(`${file.replace(/\\/g, '/')}/`);
  return m ? m[1] : null;
}

export default {
  meta: {
    type: 'problem',
    docs: { description: 'Forbid imports from one Admin Portal workspace into another (ADR-0027 §3, F050-AC-02)' },
    messages: {
      crossWorkspace: 'Workspace "{{from}}" imports "{{source}}" from workspace "{{to}}". Move the shared piece to apps/portal/src/shared/ (or packages/ops-ui) instead (ADR-0027 §3: one lazy chunk per workspace).',
    },
    schema: [],
  },
  create(context) {
    const filename = context.filename ?? context.getFilename();
    const from = workspaceOf(filename);
    if (!from) return {};
    const check = (node, source) => {
      if (typeof source !== 'string' || !source.startsWith('.')) return;
      const to = workspaceOf(path.resolve(path.dirname(filename), source));
      if (to && to !== from) context.report({ node, messageId: 'crossWorkspace', data: { from, to, source } });
    };
    return {
      ImportDeclaration(node) { check(node.source, node.source.value); },
      ExportNamedDeclaration(node) { if (node.source) check(node.source, node.source.value); },
      ExportAllDeclaration(node) { check(node.source, node.source.value); },
      ImportExpression(node) { if (node.source.type === 'Literal') check(node.source, node.source.value); },
      CallExpression(node) {
        const arg = node.arguments[0];
        if (arg?.type !== 'Literal') return;
        const callee = node.callee;
        // require('…') and vi.mock('…') / vi.importActual('…') in tests
        if ((callee.type === 'Identifier' && callee.name === 'require') || (callee.type === 'MemberExpression' && callee.object.type === 'Identifier' && callee.object.name === 'vi')) {
          check(arg, arg.value);
        }
      },
    };
  },
};
