// @F052 T003 — Playwright suite of the school administration screens (workspace C) on the REAL stack (OQ F051-9), with the
// sample CSV of the feature (fixtures/sis/students_sample.csv: 3 students of the school, the last with a username that is
// already taken):
//   F052-AC-01/08/11 `ad.truong.a` sees only the own school and runs the CSV as a DRY RUN: two clicks on "Tải lên và nhập" → one
//             import, one Idempotency-Key, one upload to the presigned URL without Authorization, the progress is shown;
//   F052-AC-09 the import reaches a final status with 3 rows and the new usernames of the file are not in the student list
//             afterwards — only with a malware scanner on the stack (EW_E2E_MALWARE_SCANNER=1), skipped otherwise;
//   F052-AC-07 `ad.truong.b` (pgd-demo) opens that school → "Không tìm thấy", the server answers as for an unknown school;
//   F052-AC-25 `qlcm.truong.a` has no "Tải lên và nhập" (no tenant.sis.import) and the server refuses the import with 403;
//   F052-AC-24 `sa.admin` without one tenant picked is asked to pick one and no school API is called.
// The import is a dry run: no student is created. Local compose presigns uploads with the docker host of the storage: see
// `routeDevObjectStorage`. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (AGENTS R4).
import { randomUUID } from 'node:crypto';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { expect, test, type Page, type Request } from '@playwright/test';
import { e2eReady } from '../support/auth';
import { directApi, problemCode } from '../support/directApi';
import { openOptions, openSelect, spaGoto } from '../support/nav';
import { apiPath, recordNetwork, type NetworkLog } from '../support/network';
import { waitReady } from '../support/platformAdmin';
import { routeDevObjectStorage } from '../support/questionEditor';
import { enterTenant, openSession } from '../support/session';

const CSV = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../fixtures/sis/students_sample.csv');
const IMPORTS = /\/api\/v1\/schools\/[^/]+\/sis-imports$/;
const IMPORT = /\/api\/v1\/schools\/[^/]+\/sis-imports\/[^/?]+$/;
const NEW_USERNAMES = ['hs.mock.an', 'hs.mock.binh'];

/** Id of the school (TH Demo A) as `ad.truong.a` sees it, reused by the isolation and authorization checks. */
let schoolId: string | undefined;

async function openImportTab(page: Page): Promise<void> {
  await spaGoto(page, '/school-lms/sis-sync');
  await openSelect(page, 'Trường');
  await openOptions(page).filter({ hasText: /Demo A/ }).first().click();
  await expect(page.getByRole('tab', { name: 'Nhập CSV', selected: true })).toBeVisible({ timeout: 30_000 });
}

/** Uploads the sample CSV as a dry run with a double click and checks the requests; resolves with the created import. */
async function startDryRun(page: Page): Promise<{ import_id: string }> {
  await openImportTab(page);
  await expect(page.getByRole('switch', { name: 'Chạy thử' })).toBeChecked();
  const start = page.getByRole('button', { name: 'Tải lên và nhập' });
  await expect(start).toBeDisabled();
  await page.locator('input[type=file]').setInputFiles(CSV);
  await expect(start).toBeEnabled();
  const creates: Request[] = [];
  const uploads: Request[] = [];
  page.on('request', (r) => {
    if (IMPORTS.test(r.url()) && r.method() === 'POST') creates.push(r);
    if (r.method() === 'PUT' && !/\/api\/v1\//.test(r.url())) uploads.push(r);
  });
  const created = page.waitForResponse((r) => IMPORTS.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
  const uploaded = page.waitForResponse((r) => r.request().method() === 'PUT' && !/\/api\/v1\//.test(r.url()), { timeout: 60_000 });
  const polled = page.waitForResponse((r) => IMPORT.test(r.url()) && r.status() === 200, { timeout: 60_000 });
  await start.dblclick();
  const c = await created;
  expect(c.status(), `createSisImport ${c.ok() ? '' : await c.text()}`).toBeLessThan(300);
  expect(c.request().postDataJSON()).toMatchObject({ file_name: 'students_sample.csv', entity_kinds: ['students'], dry_run: true });
  expect((c.request().postDataJSON() as { sha256: string }).sha256).toMatch(/^[0-9a-f]{64}$/);
  expect((await uploaded).ok(), 'upload to the presigned URL').toBe(true);
  expect(((await (await polled).json()) as { dry_run: boolean }).dry_run).toBe(true);
  expect(new Set(creates.map((r) => r.headers()['idempotency-key'])).size, 'one Idempotency-Key for both clicks').toBe(1);
  expect(creates[0]!.headers()['idempotency-key']).toBeTruthy();
  expect(uploads).toHaveLength(1);
  expect(uploads[0]!.headers()['authorization'], 'presigned upload: no Authorization').toBeUndefined();
  await expect(page.getByTestId('sis-import-progress')).toBeVisible({ timeout: 30_000 });
  return (await c.json()) as { import_id: string };
}

test.describe('@F052 school administration (real stack)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  test('AC-01/08/11: own school only; two clicks on a CSV dry run → one import, one Idempotency-Key, one upload', async ({ browser }) => {
    test.setTimeout(6 * 60_000);
    const s = await openSession(browser, 'ad.truong.a');
    try {
      const { page } = s;
      const api = directApi(page);
      await routeDevObjectStorage(page);
      const schools = page.waitForResponse((r) => /\/api\/v1\/tenant\/schools(\?|$)/.test(r.url()), { timeout: 60_000 });
      await spaGoto(page, '/school-lms/schools');
      const list = (await (await schools).json()) as { items: { school_id: string; code: string }[] };
      expect(list.items.map((x) => x.code), 'a school admin receives the own school only').toEqual(['DEMOA1']);
      schoolId = list.items[0]!.school_id;
      await waitReady(api);

      await startDryRun(page);
    } finally {
      await s.close();
    }
  });

  test('AC-07: ad.truong.b opens the school of another tenant → "Không tìm thấy", the server refuses it like an unknown school', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, 'ad.truong.b');
    try {
      const { page } = s;
      const api = directApi(page);
      await spaGoto(page, `/school-lms/schools/${schoolId}`);
      await expect(page.getByText(/^Không tìm thấy/).first()).toBeVisible({ timeout: 60_000 });
      await expect(page.getByText('DEMOA1')).toHaveCount(0);
      await waitReady(api);
      // 403 or 404 (AC-07), and the same answer as for a school that does not exist: nothing tells that this one does
      const answer = async (id: string) => {
        const r = await api.call('GET', `/tenant/schools/${id}`);
        return { status: r.status(), code: await problemCode(r) };
      };
      const other = await answer(schoolId!);
      expect([403, 404], 'getTenantSchool').toContain(other.status);
      expect(await answer(randomUUID()), 'unknown school').toEqual(other);
    } finally {
      await s.close();
    }
  });

  test('AC-25: qlcm.truong.a cannot import: no button, the server answers 403', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    const s = await openSession(browser, 'qlcm.truong.a');
    try {
      const { page } = s;
      const api = directApi(page);
      await enterTenant(page, /TH Demo A/);
      await spaGoto(page, '/school-lms/schools');
      await waitReady(api);
      await spaGoto(page, '/school-lms/sis-sync');
      await page.waitForLoadState('networkidle', { timeout: 15_000 }).catch(() => undefined);
      await expect(page.getByRole('button', { name: 'Tải lên và nhập' })).toHaveCount(0);
      const r = await api.call('POST', `/schools/${schoolId}/sis-imports`, { idempotent: true, body: { file_name: 'e2e-f052.csv', size_bytes: 10, sha256: '0'.repeat(64), entity_kinds: ['students'], dry_run: true } });
      expect(r.status(), 'createSisImport without tenant.sis.import').toBe(403);
      expect(await problemCode(r)).toBe('PERMISSION_DENIED');
    } finally {
      await s.close();
    }
  });

  test('AC-24: sa.admin must pick exactly one tenant first', async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    let net!: NetworkLog;
    const s = await openSession(browser, 'sa.admin', (c) => void (net = recordNetwork(c)));
    try {
      const { page } = s;
      await spaGoto(page, '/school-lms/sis-sync');
      await expect(page.getByRole('main').getByText(/Chọn (đúng )?một (tenant|đơn vị)/).first()).toBeVisible({ timeout: 60_000 });
      await page.waitForLoadState('networkidle', { timeout: 10_000 }).catch(() => undefined);
      expect(net.api().map(apiPath).filter((p) => /^\/(tenant\/schools|schools\/)/.test(p)), 'no school API without a tenant').toEqual([]);
    } finally {
      await s.close();
    }
  });

  test('AC-09: the dry run ends with the counts of the file and nothing is applied', async ({ browser }) => {
    test.skip(process.env.EW_E2E_MALWARE_SCANNER !== '1', 'the worker processes a file only after the malware scan: needs the clamav service (EW_E2E_MALWARE_SCANNER=1)');
    test.setTimeout(6 * 60_000);
    const s = await openSession(browser, 'ad.truong.a');
    try {
      const { page } = s;
      const api = directApi(page);
      await routeDevObjectStorage(page);
      await spaGoto(page, '/school-lms/schools');
      await waitReady(api);
      const final = page.waitForResponse(async (r) => IMPORT.test(r.url()) && r.status() === 200 && /^(completed|completed_with_issues|failed|expired)$/.test(((await r.json()) as { status: string }).status), { timeout: 4 * 60_000 });
      await startDryRun(page);
      const result = (await (await final).json()) as { status: string; rows_total: number; rows_applied: number; rows_rejected: number; reconciliation_issue_count: number };
      test.info().annotations.push({ type: 'import', description: JSON.stringify({ status: result.status, total: result.rows_total, applied: result.rows_applied, rejected: result.rows_rejected, issues: result.reconciliation_issue_count }) });
      expect(result.status).toMatch(/^completed/);
      expect(result.rows_total).toBe(3);
      const progress = page.getByTestId('sis-import-progress');
      await expect(progress).toContainText(/Đã nhập xong/, { timeout: 30_000 });
      await expect(progress.locator('.ant-descriptions-item').filter({ hasText: 'Tổng số dòng' })).toContainText('3');
      // dry run: the students of the file do not exist
      const grade = await api.call('GET', `/tenant/schools/${schoolId}/grades/3/students?q=hs.mock`);
      expect(grade.status()).toBe(200);
      const text = JSON.stringify(await grade.json());
      for (const u of NEW_USERNAMES) expect(text, `${u} not created by a dry run`).not.toContain(u);
    } finally {
      await s.close();
    }
  });
});
