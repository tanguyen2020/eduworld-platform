// Content-Security-Policy of the Admin Portal (SECURITY_ARCHITECTURE §13.3, DEPLOYMENT §9): exactly the sources the
// portal needs, built from the deploy configuration (config.json + EW_CDN_BASE_URL + EW_S3_PUBLIC_ENDPOINT | EW_S3_ENDPOINT, AGENTS R3) —
// media from the CDN and blob: (hls.js light attaches a MediaSource), no worker (hls.js runs with enableWorker false),
// no wildcard, no inline script, no 'unsafe-eval' (content editor validators are precompiled, gen-validators.mjs).
import fs from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { CSP_DIRECTIVES, cspSources, parseCsp, portalCsp } from './csp.mjs';

const origin = (host) => ['http:', '', host].join('/');
const API = origin('api.portal.test:9080');
const INTERNAL = origin('internal.portal.test:9180');
const CDN = origin('cdn.portal.test:8090');
const STORAGE = origin('storage.portal.test:4566');
const GAME = origin('play.portal.test:8060');
const CONFIG = { apiBaseUrl: `${API}/api/v1`, apiInternalBaseUrl: `${INTERNAL}/api/v1`, gamePreviewUrl: `${GAME}/preview/index.html`, env: 'test' };
const ENV = { EW_CDN_BASE_URL: `${CDN}/`, EW_S3_ENDPOINT: STORAGE };

describe('portalCsp', () => {
  it('has exactly the needed directives and sources', () => {
    expect(parseCsp(portalCsp(CONFIG, ENV))).toEqual({
      'default-src': ["'self'"],
      'script-src': ["'self'"],
      'style-src': ["'self'", "'unsafe-inline'"],
      'img-src': ["'self'", 'data:', CDN],
      'font-src': ["'self'", 'data:'],
      'media-src': ["'self'", CDN, 'blob:'],
      'connect-src': ["'self'", API, INTERNAL, CDN, STORAGE],
      'worker-src': ["'none'"],
      'frame-src': [GAME],
      'object-src': ["'none'"],
      'base-uri': ["'self'"],
      'form-action': ["'self'"],
      'frame-ancestors': ["'none'"],
    });
    expect(Object.keys(parseCsp(portalCsp(CONFIG, ENV)))).toEqual(CSP_DIRECTIVES);
  });

  it('origins only (no path), deduplicated; no game preview → frame-src none; no CDN/storage → not allowed', () => {
    const same = { ...CONFIG, apiInternalBaseUrl: `${API}/internal/api/v1`, gamePreviewUrl: undefined };
    const csp = parseCsp(portalCsp(same, {}));
    expect(csp['connect-src']).toEqual(["'self'", API]);
    expect(csp['media-src']).toEqual(["'self'", 'blob:']);
    expect(csp['img-src']).toEqual(["'self'", 'data:']);
    expect(csp['frame-src']).toEqual(["'none'"]);
  });

  it('connect-src takes the public presign endpoint over the internal one (F053: compose signs for localhost:4566)', () => {
    const PUBLIC = origin('localhost:4566');
    const csp = parseCsp(portalCsp(CONFIG, { ...ENV, EW_S3_ENDPOINT: origin('floci:4566'), EW_S3_PUBLIC_ENDPOINT: `${PUBLIC}/` }));
    expect(csp['connect-src']).toEqual(["'self'", API, INTERNAL, CDN, PUBLIC]);
    expect(parseCsp(portalCsp(CONFIG, { ...ENV, EW_S3_PUBLIC_ENDPOINT: ' ' }))['connect-src']).toContain(STORAGE);
    expect(() => portalCsp(CONFIG, { ...ENV, EW_S3_PUBLIC_ENDPOINT: 'ftp://x' })).toThrow(/EW_S3_PUBLIC_ENDPOINT/);
  });

  it('never a wildcard, a scheme-only source or an inline script', () => {
    const csp = portalCsp(CONFIG, ENV);
    for (const [, sources] of Object.entries(parseCsp(csp))) {
      for (const s of sources) {
        expect(s).not.toMatch(/\*/);
        expect(['http:', 'https:', 'ws:', 'wss:']).not.toContain(s);
      }
    }
    expect(parseCsp(csp)['script-src']).not.toContain("'unsafe-inline'");
  });

  it("script-src is 'self' only: no 'unsafe-eval' (the editors use precompiled validators) and no 'wasm-unsafe-eval'", () => {
    const csp = portalCsp(CONFIG, ENV);
    expect(parseCsp(csp)['script-src']).toEqual(["'self'"]);
    expect(csp).not.toMatch(/unsafe-eval/);
    // style-src keeps 'unsafe-inline' only (Ant Design CSS-in-JS <style> elements), documented in §13.3
    expect(parseCsp(csp)['style-src']).toEqual(["'self'", "'unsafe-inline'"]);
  });

  it.each([['*'], [origin('*.portal.test')], ['ftp://x.portal.test'], ['not a url'], ['http://u:p@x.portal.test']])('rejects the configured origin %s', (bad) => {
    expect(() => portalCsp(CONFIG, { ...ENV, EW_CDN_BASE_URL: bad })).toThrow(/EW_CDN_BASE_URL/);
    expect(() => cspSources(bad, 'apiBaseUrl')).toThrow(/apiBaseUrl/);
  });

  it('the vite preview server sends the policy built from the local config (same builder)', () => {
    const vite = fs.readFileSync(path.resolve(__dirname, '../vite.config.ts'), 'utf8');
    expect(vite).toMatch(/preview:\s*\{[\s\S]*'Content-Security-Policy': portalCsp\(/);
  });
});
