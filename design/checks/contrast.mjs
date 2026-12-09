// F005-AC-08 (TC-UI-002): every declared text/background pair reaches WCAG 2.1 AA in every admin mode
// (light, dark, compact) and every game density, normal and high contrast. A text color token of a
// semantic/component file without `$extensions.eduworld.contrastWith` fails the build.
import { contrastRatio, isHex, WCAG_AA } from '../lib/color.mjs';
import { DENSITY_BANDS } from '../style-dictionary.config.mjs';
import { aliasTarget } from '../lib/tokens.mjs';

/** Ant Design component overrides (ConfigProvider.components): every color must be covered by a declared pair. */
const ANTD_COMPONENT_COLOR = /^antd.components./;

const PAIR_FILES = /(^|\/)(semantic|component)\.json$/;

export function isTextColorToken(t) {
  return t.type === 'color' && PAIR_FILES.test(t.file) && t.path.split('.').includes('text');
}

/**
 * @param loaded result of loadContexts
 * @returns {{errors: object[], report: {generatedFor: string, pairs: object[], summary: object}}}
 */
export function checkContrast(loaded) {
  const errors = [];
  const pairs = [];
  for (const tokens of loaded.byFile.values()) {
    for (const t of tokens) {
      if (isTextColorToken(t) && !(t.extensions?.contrastWith?.length > 0)) {
        errors.push({ rule: 'contrast-pair-missing', file: t.file, path: t.path, message: 'text color token must declare $extensions.eduworld.contrastWith' });
      }
    }
  }
  for (const [ctxName, ctx] of Object.entries(loaded.contexts)) {
    const scopes = ctx.target === 'game' ? DENSITY_BANDS : [null];
    for (const [p, t] of ctx.tokens) {
      for (const pair of t.extensions?.contrastWith ?? []) {
        const level = pair.level ?? 'normal';
        const min = WCAG_AA[level];
        const fg = ctx.resolved.get(p);
        const bg = ctx.resolved.get(pair.token);
        if (min === undefined) {
          errors.push({ rule: 'contrast-pair-invalid', file: t.file, path: p, context: ctxName, message: `unknown level "${level}" (normal | large | graphic)` });
          continue;
        }
        if (!ctx.tokens.has(pair.token)) {
          errors.push({ rule: 'contrast-pair-invalid', file: t.file, path: p, context: ctxName, message: `contrastWith token ${pair.token} does not exist in this context` });
          continue;
        }
        if (!isHex(fg) || !isHex(bg)) continue; // unresolved aliases are reported by the alias check
        const ratio = contrastRatio(fg, bg);
        const pass = ratio >= min;
        for (const density of scopes) {
          pairs.push({ context: ctxName, ...(density ? { density } : {}), fg: p, fgValue: fg, bg: pair.token, bgValue: bg, level, ratio, min, pass });
        }
        if (!pass) {
          errors.push({ rule: 'contrast', file: t.file, path: p, context: ctxName, message: `${fg} on ${pair.token} ${bg} = ${ratio}:1 < ${min}:1 (WCAG 2.1 AA, ${level})` });
        }
      }
    }
  }
  // An antd component color override (e.g. Form.colorError for the field error text, Switch track) renders exactly
  // the token it aliases, so that token must be the text or the background of at least one declared pair in the same
  // context; otherwise the override would reach the UI with no contrast check (a11y2 2026-12-08).
  for (const [ctxName, ctx] of Object.entries(loaded.contexts)) {
    if (ctx.target === 'game') continue;
    const covered = new Set(pairs.filter((x) => x.context === ctxName).flatMap((x) => [x.fg, x.bg]));
    for (const [p, t] of ctx.tokens) {
      if (!ANTD_COMPONENT_COLOR.test(p) || t.type !== 'color') continue;
      const target = aliasTarget(t.value);
      if (target && !covered.has(target)) {
        errors.push({ rule: 'contrast-component-uncovered', file: t.file, path: p, context: ctxName, message: `antd component color aliases ${target}, which is in no declared contrastWith pair (declare one on the text token)` });
      }
    }
  }
  const failed = pairs.filter((x) => !x.pass).length;
  return {
    errors,
    report: { standard: 'WCAG 2.1 AA', thresholds: WCAG_AA, summary: { pairs: pairs.length, failed, passed: pairs.length - failed }, pairs },
  };
}
