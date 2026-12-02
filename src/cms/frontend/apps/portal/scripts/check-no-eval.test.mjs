// SECURITY_ARCHITECTURE §13.3: the build fails when the production bundle evaluates code at runtime (`new Function(`,
// `eval(`), because the portal CSP has no 'unsafe-eval'; `pnpm build` runs the check. Dead fallbacks of dependencies are
// replaced at build by strip-eval-fallbacks.mjs.
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';
import { describe, expect, it } from 'vitest';
import { findEval } from './check-no-eval.mjs';
import { EVAL_FALLBACKS, stripEvalFallbacks } from './strip-eval-fallbacks.mjs';

describe('check-no-eval', () => {
  it.each([
    ['var f=new Function("a","return a")'],
    ['x=new  Function ("return this")()'],
    ['eval("1+1")'],
    ['(0,eval)("this")'],
    [';eval (s)'],
  ])('flags %s', (code) => {
    expect(findEval(code)).toHaveLength(1);
  });

  it.each([['math.eval(expr)'], ['doEval(x)'], ['const evaluate=(x)=>x'], ['"Function"'], ['typeof Function'], ['x instanceof Function']])('ignores %s', (code) => {
    expect(findEval(code)).toEqual([]);
  });

  it('the dead new Function fallback of echarts GeoJSONResource is replaced by its JSON.parse branch at build', () => {
    // resolved from @eduworld/ops-ui, the package that depends on echarts
    const req = createRequire(path.resolve(__dirname, '../../../packages/ops-ui/package.json'));
    const file = path.join(path.dirname(req.resolve('echarts/package.json')), 'lib/coord/geo/GeoJSONResource.js');
    const code = fs.readFileSync(file, 'utf8');
    expect(findEval(code)).toHaveLength(1);
    const out = stripEvalFallbacks(file, code);
    expect(out).not.toBeNull();
    expect(findEval(out ?? '')).toEqual([]);
    expect(out).toContain('return !isString(source) ? source : JSON.parse(source);');
    expect(stripEvalFallbacks('/x/other.js', code)).toBeNull();
    expect(() => stripEvalFallbacks(file, 'changed source')).toThrow(/no longer contains/);
    expect(EVAL_FALLBACKS).toHaveLength(1);
    const vite = fs.readFileSync(path.resolve(__dirname, '../vite.config.ts'), 'utf8');
    expect(vite).toMatch(/stripEvalFallbacksPlugin\(\)/);
  });

  it('is part of pnpm build, after the chunk check', () => {
    const pkg = JSON.parse(fs.readFileSync(path.resolve(__dirname, '../package.json'), 'utf8'));
    expect(pkg.scripts.build).toMatch(/vite build && node scripts\/check-chunks\.mjs && node scripts\/check-no-eval\.mjs/);
  });
});
