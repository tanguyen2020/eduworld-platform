#!/usr/bin/env node
// TEST-ONLY TLS fixture for the F092 T030 client test "a certificate outside the CA bundle is rejected"
// (LOCAL_DEVELOPMENT §6.7). Generates, at test time and OUTSIDE the repository, with the openssl CLI:
//   ca-bundle.pem          the bundle the client trusts (= "EduWorld TEST-ONLY trusted CA")
//   server-trusted.pem     localhost / 127.0.0.1 leaf signed by the trusted CA   -> must be accepted
//   server-rogue.pem       same names, signed by "EduWorld TEST-ONLY rogue CA"     -> must be rejected
//   server-selfsigned.pem  same names, self-signed                                -> must be rejected
//   server.key             key of the three leaves; ca-*.key stay next to them; fixture.json describes the set
// Every certificate is valid for 1 day. Nothing here is a real key: never copy these files into the repo,
// a build or a CA bundle that ships. Usage: node scripts/dev/tls-fixture.mjs [--out=<dir>]  (default: OS temp).
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..');
export const DEFAULT_DIR = path.join(os.tmpdir(), 'eduworld-tls-fixture');
export const VALID_DAYS = 1;
export const FILES = {
  bundle: 'ca-bundle.pem',
  trusted: 'server-trusted.pem',
  rogue: 'server-rogue.pem',
  selfsigned: 'server-selfsigned.pem',
  key: 'server.key',
  manifest: 'fixture.json',
};

/** True when `dir` is the repository or inside it (generated keys must never land in the work tree). */
export function insideRepo(dir, root = REPO_ROOT) {
  const rel = path.relative(path.resolve(root), path.resolve(dir));
  return rel === '' || (!rel.startsWith('..') && !path.isAbsolute(rel));
}

function caConfig(cn) {
  return [
    '[req]', 'prompt = no', 'distinguished_name = dn', 'x509_extensions = v3_ca',
    '[dn]', `CN = ${cn}`, 'O = EduWorld TEST-ONLY fixture',
    '[v3_ca]', 'basicConstraints = critical, CA:true', 'keyUsage = critical, keyCertSign, cRLSign',
    'subjectKeyIdentifier = hash', '',
  ].join('\n');
}

const LEAF_EXT = [
  'basicConstraints = critical, CA:false', 'keyUsage = critical, digitalSignature, keyEncipherment',
  'extendedKeyUsage = serverAuth', 'subjectAltName = DNS:localhost, IP:127.0.0.1', '',
].join('\n');

function leafConfig(cn) {
  return [
    '[req]', 'prompt = no', 'distinguished_name = dn', 'x509_extensions = v3_leaf',
    '[dn]', `CN = ${cn}`, 'O = EduWorld TEST-ONLY fixture', '[v3_leaf]', LEAF_EXT,
  ].join('\n');
}

function openssl(args, cwd, bin) {
  execFileSync(bin, args, { cwd, stdio: ['ignore', 'ignore', 'pipe'] });
}

/** Generates the fixture into `dir` (created if needed, files overwritten); returns the manifest. */
export function generate({ dir = DEFAULT_DIR, opensslBin = process.env.OPENSSL || 'openssl', root = REPO_ROOT } = {}) {
  if (insideRepo(dir, root)) throw new Error(`refusing to write TEST-ONLY keys inside the repository (${dir}); pick a directory outside it`);
  fs.mkdirSync(dir, { recursive: true });
  const w = (name, text) => fs.writeFileSync(path.join(dir, name), text);
  const days = String(VALID_DAYS);
  for (const [name, cn] of [['ca-trusted', 'EduWorld TEST-ONLY trusted CA'], ['ca-rogue', 'EduWorld TEST-ONLY rogue CA']]) {
    w(`${name}.cnf`, caConfig(cn));
    openssl(['req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-sha256', '-days', days, '-keyout', `${name}.key`,
      '-out', `${name}.pem`, '-config', `${name}.cnf`], dir, opensslBin);
  }
  w('leaf.cnf', leafConfig('localhost'));
  w('leaf.ext', LEAF_EXT);
  openssl(['req', '-new', '-newkey', 'rsa:2048', '-nodes', '-sha256', '-keyout', FILES.key, '-out', 'server.csr', '-config', 'leaf.cnf'], dir, opensslBin);
  for (const [ca, out] of [['ca-trusted', FILES.trusted], ['ca-rogue', FILES.rogue]]) {
    openssl(['x509', '-req', '-in', 'server.csr', '-CA', `${ca}.pem`, '-CAkey', `${ca}.key`, '-set_serial',
      `0x${Date.now().toString(16)}${ca === 'ca-rogue' ? '1' : '0'}`, '-sha256', '-days', days, '-extfile', 'leaf.ext', '-out', out], dir, opensslBin);
  }
  openssl(['req', '-x509', '-new', '-key', FILES.key, '-sha256', '-days', days, '-config', 'leaf.cnf', '-out', FILES.selfsigned], dir, opensslBin);
  fs.copyFileSync(path.join(dir, 'ca-trusted.pem'), path.join(dir, FILES.bundle));
  for (const tmp of ['server.csr', 'leaf.cnf', 'leaf.ext', 'ca-trusted.cnf', 'ca-rogue.cnf']) fs.rmSync(path.join(dir, tmp), { force: true });
  const manifest = {
    test_only: true,
    note: 'TEST-ONLY TLS fixture of scripts/dev/tls-fixture.mjs (F092 T030). Not a real key; delete after the run.',
    created_at: new Date().toISOString(),
    valid_days: VALID_DAYS,
    names: ['localhost', '127.0.0.1'],
    dir,
    files: Object.fromEntries(Object.entries(FILES).map(([k, f]) => [k, path.join(dir, f)])),
  };
  w(FILES.manifest, `${JSON.stringify(manifest, null, 2)}\n`);
  return manifest;
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const out = process.argv.slice(2).find((a) => a.startsWith('--out='));
  try {
    const m = generate({ dir: out ? path.resolve(out.slice(6)) : DEFAULT_DIR });
    console.log(JSON.stringify(m, null, 2));
  } catch (e) {
    console.error(`tls-fixture: ${e.message}`);
    process.exitCode = 1;
  }
}
