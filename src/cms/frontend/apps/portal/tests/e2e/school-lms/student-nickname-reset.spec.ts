// @F136 — F136 T042 (quickstart §2 step 14; F136-AC-21, F136-AC-22) on the REAL stack: ad.truong.a opens "Học sinh theo
// khối" (TH Demo A, the grade of the student), presses "Đặt lại nickname" on the row of the student named by
// EW_E2E_NICKNAME_RESET_USERNAME, sees the current nickname read from module game (listTenantStudentNicknames, 200)
// in the dialog, gives a reason and confirms: resetStudentNickname answers 200 with `nickname: null` and the success
// message names the student. The reset changes the student's game profile (the student picks a new name in the game),
// so the suite runs only when that variable names a seeded student of TH Demo A who has a nickname; skipped otherwise,
// like every suite without EW_E2E_PORTAL_URL, EW_E2E_PASSWORD (OQ F051-9). Run by its file path:
//   EW_E2E_PORTAL_URL=… EW_E2E_PASSWORD=… EW_E2E_NICKNAME_RESET_USERNAME=hs.binh.3a EW_E2E_NICKNAME_RESET_GRADE=3 \
//   pnpm exec playwright test -c apps/portal/tests/e2e/playwright.config.ts apps/portal/tests/e2e/school-lms/student-nickname-reset.spec.ts
// No secret is written anywhere (AGENTS R4).
import { expect, test, type Response } from '@playwright/test';
import { e2eReady, signIn } from '../support/auth';
import { openOptions, openSelect, selectedItem, spaGoto } from '../support/nav';

const TARGET = process.env.EW_E2E_NICKNAME_RESET_USERNAME ?? '';
const GRADE = process.env.EW_E2E_NICKNAME_RESET_GRADE ?? '3';
/** TH Demo A of the seed, shown as "Trường Tiểu học Demo A". */
const SCHOOL_A = /Demo A$/;

test.describe('@F136 Đặt lại nickname từ trang học sinh (School Admin)', () => {
  test.skip(!e2eReady || !TARGET, 'real stack + EW_E2E_NICKNAME_RESET_USERNAME not configured — OQ F051-9');

  test('ad.truong.a resets the nickname of a student of TH Demo A with a reason', async ({ page }) => {
    test.setTimeout(5 * 60_000);
    await signIn(page, 'ad.truong.a');
    await spaGoto(page, '/school-lms/students');
    await expect(selectedItem(page, 'Trường')).toHaveText(SCHOOL_A, { timeout: 120_000 });
    const listed: Promise<Response> = page.waitForResponse((r) => new RegExp(`/tenant/schools/[^/]+/grades/${GRADE}/students`).test(r.url()), {
      timeout: 60_000,
    });
    await openSelect(page, 'Khối');
    await openOptions(page).filter({ hasText: `Khối ${GRADE}` }).first().click();
    expect((await listed).status(), 'listTenantGradeStudents').toBe(200);
    const row = page.getByRole('row').filter({ hasText: TARGET }).first();
    await expect(row).toBeVisible({ timeout: 30_000 });

    // F136-AC-22: the dialog shows the current nickname read from module game when it opens.
    const current: Promise<Response> = page.waitForResponse((r) => r.url().includes('/tenant/students/game-nicknames'), { timeout: 30_000 });
    await row.getByRole('button', { name: 'Đặt lại nickname' }).click();
    const read = await current;
    expect(read.status(), 'listTenantStudentNicknames').toBe(200);
    const dialog = page.getByRole('dialog');
    await expect(dialog.getByText(/^Đặt lại nickname của /)).toBeVisible();
    const shown = dialog.getByTestId('current-nickname');
    await expect(shown).toBeVisible({ timeout: 30_000 });
    await expect(shown).not.toHaveText('Chưa có nickname');

    // F136-AC-21: reason required, resetStudentNickname 200 → nickname null, success message.
    await dialog.getByLabel('Lý do').fill('Quickstart F136: tên chưa phù hợp với bạn bè');
    const reset: Promise<Response> = page.waitForResponse((r) => r.url().includes('/game-profile/nickname:reset'), { timeout: 30_000 });
    await dialog.getByRole('button', { name: 'Đặt lại', exact: true }).click();
    const done = await reset;
    expect(done.status(), 'resetStudentNickname').toBe(200);
    expect(done.request().headers()['idempotency-key'], 'Idempotency-Key').toBeTruthy();
    const body = (await done.json()) as { student_id?: string; nickname?: unknown };
    expect(body.nickname).toBeNull();
    await expect(page.getByText(/^Đã đặt lại nickname của /)).toBeVisible({ timeout: 15_000 });
    await expect(dialog).toBeHidden();
    test.info().annotations.push({ type: 'F136', description: `nickname of ${body.student_id ?? ''} reset` });
  });
});
