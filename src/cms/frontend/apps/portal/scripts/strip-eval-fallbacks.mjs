// SECURITY_ARCHITECTURE §13.3: the portal CSP has no script-src 'unsafe-eval'. A few dependencies keep a dead
// `new Function` fallback for browsers without JSON; this Vite plugin (build only) replaces each one, by exact text, with
// the JSON.parse branch the browser always takes — same behaviour, no runtime code evaluation left for
// check-no-eval.mjs to find. A replacement whose text is no longer in the module fails the build (dependency upgrade:
// re-check the module, then update or drop the entry).

/** Module path (forward slashes) → exact text → replacement. */
export const EVAL_FALLBACKS = [
  {
    // echarts 5 GeoJSONResource.parseInput: JSON.parse unless JSON is missing (never in a supported browser)
    module: /\/echarts\/lib\/coord\/geo\/GeoJSONResource\.js$/,
    find: "typeof JSON !== 'undefined' && JSON.parse ? JSON.parse(source) : new Function('return (' + source + ');')()",
    replace: 'JSON.parse(source)',
  },
];

/**
 * @param {string} id module id
 * @param {string} code module source
 * @returns {string | null} the patched source, or null when no entry applies
 */
export function stripEvalFallbacks(id, code) {
  const p = id.split('\\').join('/').split('?')[0];
  const entries = EVAL_FALLBACKS.filter((e) => e.module.test(p));
  if (!entries.length) return null;
  let out = code;
  for (const e of entries) {
    if (!out.includes(e.find)) throw new Error(`strip-eval-fallbacks: ${p} no longer contains the expected fallback — re-check it (SECURITY_ARCHITECTURE §13.3)`);
    out = out.split(e.find).join(e.replace);
  }
  return out;
}

/** @returns {import('vite').Plugin} */
export function stripEvalFallbacksPlugin() {
  return {
    name: 'eduworld:strip-eval-fallbacks',
    apply: 'build',
    enforce: 'pre',
    transform(code, id) {
      const out = stripEvalFallbacks(id, code);
      return out === null ? null : { code: out, map: null };
    },
  };
}
