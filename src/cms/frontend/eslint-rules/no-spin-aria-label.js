// ESLint rule ew/no-spin-aria-label (DESIGN_SYSTEM §4.5, WCAG 4.1.2): antd `Spin` renders a plain `div`, on which
// `aria-label`/`aria-labelledby` are prohibited (axe aria-prohibited-attr) — screen readers ignore the name. Use
// `LoadingStatus` from @eduworld/ops-ui (the name sits on a `role="status"` wrapper) or put the label on a wrapper
// with a role that allows a name. Covers `Spin` imported from antd under any local name.
const ARIA_NAME = new Set(['aria-label', 'aria-labelledby']);

export default {
  meta: {
    type: 'problem',
    docs: { description: 'Forbid aria-label/aria-labelledby on antd Spin (prohibited on its div); use LoadingStatus (DESIGN_SYSTEM §4.5)' },
    messages: {
      spinAriaName: '{{attr}} on antd Spin is prohibited (its div has no role that takes a name; axe aria-prohibited-attr). Use <LoadingStatus label={…} /> from @eduworld/ops-ui (DESIGN_SYSTEM §4.5).',
    },
    schema: [],
  },
  create(context) {
    const spinNames = new Set(['Spin']);
    return {
      ImportDeclaration(node) {
        if (node.source.value !== 'antd') return;
        for (const s of node.specifiers) {
          if (s.type === 'ImportSpecifier' && (s.imported.name ?? s.imported.value) === 'Spin') spinNames.add(s.local.name);
        }
      },
      JSXOpeningElement(node) {
        const n = node.name;
        const isSpin = (n.type === 'JSXIdentifier' && spinNames.has(n.name)) || (n.type === 'JSXMemberExpression' && n.property.name === 'Spin');
        if (!isSpin) return;
        for (const a of node.attributes) {
          if (a.type === 'JSXAttribute' && a.name.type === 'JSXIdentifier' && ARIA_NAME.has(a.name.name)) {
            context.report({ node: a, messageId: 'spinAriaName', data: { attr: a.name.name } });
          }
        }
      },
    };
  },
};
