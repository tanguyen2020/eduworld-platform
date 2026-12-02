// SECURITY_ARCHITECTURE §13.3: the portal CSP has no script-src 'unsafe-eval', so no shipped script may evaluate code
// at runtime. After `vite build`, fails (exit 1) when a JavaScript file of dist/ contains `new Function(` or a call to
// `eval(` — direct or indirect `(0,eval)(` — (not a method such as `x.eval(`, not an identifier ending in eval).
// Run by `pnpm build` after check-chunks.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const PATTERNS = [
  { name: 'new Function(', re: /\bnew\s+Function\s*\(/g },
  { name: 'eval(', re: /(?<![\w$.])eval\s*(?:\)\s*)?\(/g },
];

/**
 * @param {string} code
 * @returns {{ pattern: string, index: number, excerpt: string }[]} the runtime code evaluations found (empty = OK)
 */
export function findEval(code) {
  const out = [];
  for (const { name, re } of PATTERNS) {
    for (const m of code.matchAll(re)) out.push({ pattern: name, index: m.index ?? 0, excerpt: code.slice(Math.max(0, (m.index ?? 0) - 60), (m.index ?? 0) + 60) });
  }
  return out;
}

/** @param {string} dir @returns {string[]} the .js/.mjs files under dir */
export function jsFiles(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    const p = path.join(dir, e.name);
    if (e.isDirectory()) return jsFiles(p);
    return /\.m?js$/.test(e.name) ? [p] : [];
  });
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const dist = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'dist');
  if (!fs.existsSync(dist)) {
    console.error('check-no-eval: no dist/ — run vite build first');
    process.exit(2);
  }
  const files = jsFiles(dist);
  let problems = 0;
  for (const f of files) {
    for (const hit of findEval(fs.readFileSync(f, 'utf8'))) {
      problems++;
      console.error(`check-no-eval: ${path.relative(dist, f)} @${hit.index}: ${hit.pattern} … ${hit.excerpt.replace(/\s+/g, ' ')} …`);
    }
  }
  if (problems) {
    console.error(`check-no-eval: ${problems} runtime code evaluation(s) in the bundle — the portal CSP has no 'unsafe-eval' (SECURITY_ARCHITECTURE §13.3)`);
    process.exit(1);
  }
  console.log(`check-no-eval: ${files.length} JavaScript file(s), no new Function( / eval(`);
}
