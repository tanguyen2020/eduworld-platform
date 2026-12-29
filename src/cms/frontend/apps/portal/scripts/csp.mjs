// Content-Security-Policy of the Admin Portal (SECURITY_ARCHITECTURE §13.3 owns the policy, DEPLOYMENT §9 where it is
// sent). One builder for every place that serves the portal: the CDN of portal.<domain> (header of the HTML
// responses, value printed by the CLI below at deploy time) and `vite preview` (vite.config.ts). The sources are the
// origins of the deploy configuration — never a URL in source (AGENTS R3), never a wildcard:
//   - config.json of the environment: apiBaseUrl, apiInternalBaseUrl (connect-src), gamePreviewUrl (frame-src);
//   - EW_CDN_BASE_URL (the CDN of the signed media URLs, same value as core-api): img-src, media-src, connect-src
//     (hls.js light fetches the playlist and the segments with XHR);
//   - EW_S3_PUBLIC_ENDPOINT, else EW_S3_ENDPOINT (the endpoint the presigned PUT URLs are signed for, same value as
//     core-api): connect-src.
// Fixed parts: media-src blob: (hls.js attaches a MediaSource object URL), worker-src 'none' (hls.js runs with
// enableWorker false, MathJax renders without a worker), script-src 'self' only — no 'unsafe-eval': the JSON Schema
// validators of the content editors are precompiled at build time (gen-validators.mjs) and check-no-eval.mjs fails the
// build when the bundle contains new Function( / eval( — style-src 'unsafe-inline' (the one accepted exception: Ant
// Design CSS-in-JS inserts <style> elements and a static CDN cannot nonce them; styles only, never scripts), img-src data: (inline SVG images of the renderers),
// font-src data: (the MathLive math keyboard embeds its fonts in its stylesheet), no inline
// script, frame-ancestors 'none'.
//   node apps/portal/scripts/csp.mjs --config <config.json>   (env EW_CDN_BASE_URL, EW_S3_PUBLIC_ENDPOINT | EW_S3_ENDPOINT) → the header value

import fs from 'node:fs';
import { fileURLToPath } from 'node:url';

/** Directive order of the header (and of parseCsp). */
export const CSP_DIRECTIVES = ['default-src', 'script-src', 'style-src', 'img-src', 'font-src', 'media-src', 'connect-src', 'worker-src', 'frame-src', 'object-src', 'base-uri', 'form-action', 'frame-ancestors'];

/**
 * The origin of a configured URL as a CSP source: http(s) only, no wildcard, no credentials.
 * @param {string | undefined} raw
 * @param {string} name configuration key, for the error message
 * @returns {string[]} [] when the value is absent
 */
export function cspSources(raw, name) {
  const v = typeof raw === 'string' ? raw.trim() : '';
  if (!v) return [];
  let url;
  try {
    url = new URL(v);
  } catch {
    throw new Error(`${name} must be an http(s) URL`);
  }
  if (!/^https?:$/.test(url.protocol) || v.includes('*') || url.username || url.password) throw new Error(`${name} must be an http(s) URL without wildcard or credentials`);
  return [url.origin];
}

const uniq = (xs) => [...new Set(xs)];

/**
 * @param {{ apiBaseUrl: string, apiInternalBaseUrl: string, gamePreviewUrl?: string }} config config.json of the environment
 * @param {Record<string, string | undefined>} env EW_CDN_BASE_URL, EW_S3_PUBLIC_ENDPOINT (else EW_S3_ENDPOINT)
 * @returns {string} the Content-Security-Policy header value
 */
export function portalCsp(config, env) {
  const api = [...cspSources(config.apiBaseUrl, 'apiBaseUrl'), ...cspSources(config.apiInternalBaseUrl, 'apiInternalBaseUrl')];
  const cdn = cspSources(env.EW_CDN_BASE_URL, 'EW_CDN_BASE_URL');
  const storage = env.EW_S3_PUBLIC_ENDPOINT?.trim() ? cspSources(env.EW_S3_PUBLIC_ENDPOINT, 'EW_S3_PUBLIC_ENDPOINT') : cspSources(env.EW_S3_ENDPOINT, 'EW_S3_ENDPOINT');
  const game = cspSources(config.gamePreviewUrl, 'gamePreviewUrl');
  const d = {
    'default-src': ["'self'"],
    'script-src': ["'self'"],
    'style-src': ["'self'", "'unsafe-inline'"],
    'img-src': ["'self'", 'data:', ...cdn],
    'font-src': ["'self'", 'data:'],
    'media-src': ["'self'", ...cdn, 'blob:'],
    'connect-src': uniq(["'self'", ...api, ...cdn, ...storage]),
    'worker-src': ["'none'"],
    'frame-src': game.length ? game : ["'none'"],
    'object-src': ["'none'"],
    'base-uri': ["'self'"],
    'form-action': ["'self'"],
    'frame-ancestors': ["'none'"],
  };
  return CSP_DIRECTIVES.map((k) => `${k} ${uniq(d[k]).join(' ')}`).join('; ');
}

/** @param {string} header @returns {Record<string, string[]>} */
export function parseCsp(header) {
  return Object.fromEntries(
    header
      .split(';')
      .map((p) => p.trim().split(/\s+/))
      .filter((p) => p[0])
      .map(([k, ...v]) => [k, v]),
  );
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  const i = process.argv.indexOf('--config');
  if (i < 0 || !process.argv[i + 1]) {
    console.error('usage: node csp.mjs --config <config.json>');
    process.exit(2);
  }
  process.stdout.write(`${portalCsp(JSON.parse(fs.readFileSync(process.argv[i + 1], 'utf8')), process.env)}\n`);
}
