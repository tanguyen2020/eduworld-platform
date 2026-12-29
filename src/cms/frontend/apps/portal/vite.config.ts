/// <reference types="vitest/config" />
// Vite config of the Admin Portal (F050). Port: LOCAL_DEVELOPMENT §3.2 (web 5173). No environment URL here:
// the app reads /config.json at runtime (AGENTS R3). Game imports fail the build (F050-AC-07).
import { defineConfig, loadEnv, type Plugin } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from 'tailwindcss';
import fs from 'node:fs';
import path from 'node:path';
import { forbidGameImports } from '../../tooling/forbid-game-imports.mjs';
import tailwindConfig from './tailwind.config';
import { DEV_INTERNAL_ENV, DEV_INTERNAL_PREFIX, devInternalProxy } from './scripts/dev-internal-proxy.mjs';
import { portalCsp } from './scripts/csp.mjs';
import { stripEvalFallbacksPlugin } from './scripts/strip-eval-fallbacks.mjs';
import { workspaceChunkFileName, workspaceChunksPlugin } from './scripts/workspace-chunks.mjs';

const REPO_ROOT = path.resolve(__dirname, '../../../../..');

/** public/config.json if present (git-ignored, the environment's own), else the local defaults of public/config.example.json. */
const runtimeConfigFile = () => {
  const own = path.join(__dirname, 'public/config.json');
  return fs.existsSync(own) ? own : path.join(__dirname, 'public/config.example.json');
};

/**
 * Dev only: serve public/config.json if present, else public/config.example.json (local defaults). Without a proxy
 * target for the internal gateway, requests to its same-origin prefix are dropped like an unreachable gateway, so
 * the portal shows its VPN notice instead of a 404.
 */
function devRuntimeConfig(internalProxy: boolean): Plugin {
  return {
    name: 'eduworld:dev-runtime-config',
    apply: 'serve',
    configureServer(server) {
      server.middlewares.use('/config.json', (_req, res) => {
        const file = runtimeConfigFile();
        res.setHeader('Content-Type', 'application/json');
        res.setHeader('Cache-Control', 'no-store');
        res.end(fs.readFileSync(file));
      });
      if (!internalProxy) {
        server.config.logger.warn(`${DEV_INTERNAL_ENV} is not set: internal workspaces stay behind the VPN notice`);
        server.middlewares.use(DEV_INTERNAL_PREFIX, (req) => req.socket.destroy());
      }
    },
  };
}

export default defineConfig(({ mode }) => {
  // Dev only: same-origin prefix to the internal gateway, which serves no CORS (F004-AC-21); target from
  // EW_PORTAL_DEV_INTERNAL_GATEWAY (shell or apps/portal/.env.local), LOCAL_DEVELOPMENT §6.4.
  const env = { ...loadEnv(mode, __dirname, 'EW_'), ...process.env };
  const internalProxy = devInternalProxy(env);
  return {
    // stripEvalFallbacksPlugin: no dead `new Function` fallback of a dependency in the bundle (CSP without 'unsafe-eval');
    // workspaceChunksPlugin: dist/.vite/workspace-chunks.json, which chunk holds each workspace index (check-chunks.mjs)
    plugins: [forbidGameImports() as Plugin, react(), devRuntimeConfig(internalProxy !== null), stripEvalFallbacksPlugin(), workspaceChunksPlugin()],
    // Tailwind CSS utility layer (ADR-0098): PostCSS plugin configured inline, theme = admin token variables
    css: { postcss: { plugins: [tailwindcss(tailwindConfig)] } },
    server: {
      port: 5173,
      strictPort: true,
      fs: { allow: [path.resolve(__dirname, '../..'), path.join(REPO_ROOT, 'design/fonts')] },
      proxy: internalProxy ?? undefined,
    },
    // vite preview serves the built portal with the CSP of SECURITY_ARCHITECTURE §13.3, from the same builder as the CDN of
    // portal.<domain> (scripts/csp.mjs: origins of the runtime config + EW_CDN_BASE_URL, EW_S3_PUBLIC_ENDPOINT | EW_S3_ENDPOINT). Not the dev
    // server: its HMR client needs inline scripts.
    preview: {
      port: 5173,
      strictPort: true,
      headers: { 'Content-Security-Policy': portalCsp(JSON.parse(fs.readFileSync(runtimeConfigFile(), 'utf8')), env) },
    },
    build: {
      manifest: true,
      sourcemap: true,
      rollupOptions: {
        output: {
          // one named chunk per workspace (F050-AC-02)
          // MathJax 4 (+ its fonts loaded by range) in its own chunk shared by the Content Studio workspace and the font
          // ranges, so the workspace stays its own dynamic entry and nothing of it reaches the entry chunk (F053)
          manualChunks: (id) => {
            const p = id.split('\\').join('/');
            return /\/(@mathjax|mhchemparser|speech-rule-engine)\//.test(p) && !p.includes('/svg/dynamic/') ? 'vendor-mathjax' : undefined;
          },
          // workspace-<name>-[hash].js for workspace code, including a workspace chunk whose index is not its facade
          chunkFileNames: workspaceChunkFileName,
        },
      },
    },
    test: {
      name: 'portal',
      // whole-portal tests (router + Ant Design) on a shared, throttled CPU (2 workers)
      testTimeout: 120_000,
      // unmounting a whole portal (cleanup in setup.ts) can exceed the 10 s default on that CPU (F079)
      hookTimeout: 120_000,
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.mjs'],
      css: false,
    },
  };
});
