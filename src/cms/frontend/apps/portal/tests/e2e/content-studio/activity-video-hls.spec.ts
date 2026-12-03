// @F058 T039 — F058-AC-21 (TC-VID-004) on the REAL stack: the HLS preview player of the Video Manager on the seeded
// "[DEV] Video bảng nhân (3:20)" of `make seed-media` (tenant th-demo-a, published v1: 2 chapters 0–100 s / 100–200 s,
// vi (default) + en subtitles, required cue `cue-0130` at 01:30 with "[DEV] Câu chèn video: 3 × 4 = ?"), as
// `qlcm.truong.a`:
//   1. the player picks the HLS variant (the browser's own HLS player in Chromium), the signed playlist and its
//      segments load through the CDN (every response 200, or 206 for a byte range, path token of CONTENT_MODEL §7), playback crossing 01:30
//      pauses at the cue (playhead 90 s), the focus is on "Tiếp tục" (keyboard), Enter resumes; the chapter list seeks
//      (chapter 2 at 01:40 lands after the cue); subtitles on/off per language; the cue question comes from the server preview
//      session without any answer key (R6); axe clean in light, dark and compact;
//   2. without native HLS (canPlayType stubbed in the page — the Firefox path) hls.js plays the HLS variant (never the MP4
//      fallback): the CDN answers the portal origin with CORS (DEPLOYMENT §9, F058-HLS-1 closed 2026-11-29), every
//      playlist/segment response 200/206 carries Access-Control-Allow-Origin, playback crossing 01:30 pauses at the cue,
//      and the cross-origin vi subtitle (a CORS <track>) loads and shows its cue text at the playhead.
// Every test also asserts that no Content-Security-Policy violation happened (the CSP of SECURITY_ARCHITECTURE §13.3
// is sent by `vite preview` and the CDN of portal.<domain>; the dev server sends none).
// Nothing is written (preview sessions live in Valkey only, ADR-0031). URLs carry the CDN token: only the file names
// and statuses are kept. Needs EW_E2E_PORTAL_URL, EW_E2E_PASSWORD; skipped otherwise (OQ F051-9). No secret is
// written anywhere (AGENTS R4).
import { expect, test, type Locator, type Page, type Response } from '@playwright/test';
import { axeViolations, describeFindings } from '../support/a11y';
import { applyAppearance, APPEARANCES } from '../support/appearance';
import { e2eReady } from '../support/auth';
import { CONTENT, re } from '../support/contentFixture';
import { spaGoto } from '../support/nav';
import { enterTenant, openSession, type Session } from '../support/session';

const VIDEO = CONTENT.video.title; // seeded dev data named by the F058 fixture (T004)
const CUE_STEM = re(CONTENT.video.cue.stem);
/** Success of the CDN: 200, or 206 for the byte ranges the native HLS player asks for (never 403/410). */
const OK = new Set([200, 206]);
/** Keys of an answer key / scoring rule that must never reach the portal (R6, TC-LRN-007). */
const ANSWER_KEYS = new Set(['correct', 'correct_option_id', 'correct_option_ids', 'correct_answer', 'answer', 'answers', 'answer_key', 'accepted_answers', 'is_correct', 'scoring', 'scoring_rule', 'explanation', 'feedback', 'misconception_tag']);

interface HlsHit {
  file: string;
  status: number;
  cors: boolean;
}

const HLS_FILE = /\/hls_(\d+)\/(index\.m3u8|seg_\d+\.ts)$/;

/**
 * HLS requests to the CDN, file name + status only (the path carries the token). A request the browser blocks (CORS
 * of an XHR without Access-Control-Allow-Origin: net::ERR_FAILED) is recorded with status 0. A load the player cancels
 * itself (net::ERR_ABORTED: hls.js aborts a fragment on seek or load timeout on a busy machine, then loads it again and
 * that response is recorded) is not a CDN answer and is left out.
 */
function watchHls(page: Page): HlsHit[] {
  const hits: HlsHit[] = [];
  page.on('response', (r: Response) => {
    const m = HLS_FILE.exec(new URL(r.url()).pathname);
    if (m) hits.push({ file: `hls_${m[1]}/${m[2]}`, status: r.status(), cors: !!r.headers()['access-control-allow-origin'] });
  });
  page.on('requestfailed', (r) => {
    const m = HLS_FILE.exec(new URL(r.url()).pathname);
    if (m && r.failure()?.errorText !== 'net::ERR_ABORTED') hits.push({ file: `hls_${m[1]}/${m[2]}`, status: 0, cors: false });
  });
  return hits;
}

function answerKeysIn(v: unknown, path = ''): string[] {
  if (!v || typeof v !== 'object') return [];
  return Object.entries(v as Record<string, unknown>).flatMap(([k, x]) => [...(ANSWER_KEYS.has(k) ? [`${path}/${k}`] : []), ...answerKeysIn(x, `${path}/${k}`)]);
}

const modes = (video: Locator) => video.evaluate((v: HTMLVideoElement) => Object.fromEntries([...v.textTracks].map((t) => [t.language, t.mode])));

/** CSP violations reported by Chromium on the console: the violated directive only (the blocked URL may carry a token). */
function watchCsp(page: Page): string[] {
  const found: string[] = [];
  page.on('console', (m) => {
    const d = /violates the following Content Security Policy directive: "([^"]+)"/.exec(m.text());
    if (d) found.push(d[1]!);
  });
  return found;
}

/**
 * The <track> of `lang`: its readyState (2 = loaded; 3 = error, e.g. a cross-origin VTT without CORS) and the text of
 * its first cue once the playhead is inside it (what the browser draws over the video).
 */
async function subtitleAtFirstCue(video: Locator, lang: string): Promise<{ readyState: number; cues: number; start: number }> {
  return video.evaluate((v: HTMLVideoElement, l) => {
    const el = [...v.querySelectorAll('track')].find((t) => t.srclang === l)!;
    const cues = el.track.cues;
    return { readyState: el.readyState, cues: cues?.length ?? 0, start: cues && cues.length ? cues[0]!.startTime : -1 };
  }, lang);
}
const activeCueText = (video: Locator, lang: string) =>
  video.evaluate((v: HTMLVideoElement, l) => {
    const t = [...v.textTracks].find((x) => x.language === l);
    return [...(t?.activeCues ?? [])].map((c) => (c as VTTCue).text).join(' | ');
  }, lang);

test.describe('@F058 HLS preview — HLS qua CDN, dừng ở cue 01:30, phụ đề, chương (TC-VID-004)', () => {
  test.skip(!e2eReady, 'real stack not configured (EW_E2E_PORTAL_URL, EW_E2E_PASSWORD) — OQ F051-9');
  test.describe.configure({ mode: 'serial' });

  let s: Session;
  let videoId: string | undefined;
  let csp: string[] = [];

  test.beforeAll(async ({ browser }) => {
    test.setTimeout(3 * 60_000);
    s = await openSession(browser, 'qlcm.truong.a');
    csp = watchCsp(s.page);
    // fetched by the page itself: the browser's own resolution of the portal origin
    const policy = await s.page.evaluate(async () => (await fetch('/', { cache: 'no-store' })).headers.get('content-security-policy'));
    test.info().annotations.push({ type: 'csp', description: policy ?? 'no CSP header (vite dev server)' });
    await enterTenant(s.page, /TH Demo A/);
    const list = s.page.waitForResponse((r) => /\/api\/v1\/cms\/learning\/activities(\?|$)/.test(r.url()) && r.request().method() === 'GET', { timeout: 60_000 });
    await spaGoto(s.page, '/content-studio/activities');
    const rows = ((await (await list).json()) as { data: { activity_id: string; title?: { vi?: string } }[] }).data;
    videoId = rows.find((a) => a.title?.vi === VIDEO)?.activity_id;
  });
  test.afterAll(async () => s?.close());

  async function openPreview(page: Page): Promise<{ preview: Locator; video: Locator }> {
    await spaGoto(page, `/content-studio/activities/${videoId}`);
    const preview = page.getByTestId('video-preview');
    await expect(preview).toBeVisible({ timeout: 60_000 });
    await preview.scrollIntoViewIfNeeded();
    const video = preview.locator('video');
    await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.readyState), { timeout: 60_000, message: 'the preview loads its metadata' }).toBeGreaterThanOrEqual(1);
    return { preview, video };
  }

  test('HLS through the CDN: segments 200/206, pause at 01:30, keyboard resume, chapters, subtitles, cue question without answers, axe', async () => {
    test.setTimeout(6 * 60_000);
    test.skip(!videoId, `missing seed data: ${VIDEO} (make seed-media)`);
    const { page } = s;
    const hls = watchHls(page);
    const { preview, video } = await openPreview(page);
    const source = preview.getByTestId('preview-source');
    await expect(source).toHaveAttribute('data-kind', /^(native-hls|hls\.js)$/);
    await expect(source).toHaveAttribute('data-variant', 'hls_720');
    expect(await video.evaluate((v: HTMLVideoElement) => Math.round(v.duration))).toBe(200);

    // subtitles on/off: vi is the default track, en switches, Tắt disables every track
    const subs = preview.getByTestId('preview-subtitles');
    await expect.poll(() => modes(video)).toEqual({ vi: 'showing', en: 'disabled' });
    await subs.getByText('en', { exact: true }).click();
    await expect.poll(() => modes(video)).toEqual({ vi: 'disabled', en: 'showing' });
    await subs.getByText('Tắt', { exact: true }).click();
    await expect.poll(() => modes(video)).toEqual({ vi: 'disabled', en: 'disabled' });
    await subs.getByText('vi', { exact: true }).click();
    await expect.poll(() => modes(video)).toEqual({ vi: 'showing', en: 'disabled' });

    // playback crossing 01:30 (from 01:25) pauses exactly at the cue
    await video.evaluate((v: HTMLVideoElement) => {
      v.muted = true;
      v.currentTime = 85;
      return v.play();
    });
    const cue = preview.getByTestId('preview-cue');
    await expect(cue).toBeVisible({ timeout: 60_000 });
    await expect(cue).toContainText('cue-0130 (01:30)');
    expect(await video.evaluate((v: HTMLVideoElement) => v.paused)).toBe(true);
    await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.currentTime)).toBeCloseTo(90, 0);
    expect(Math.abs((await video.evaluate((v: HTMLVideoElement) => v.currentTime)) - 90)).toBeLessThan(0.3);

    // the segments came through the CDN with the path token: playlist + segments, every response 200
    const files = hls.map((h) => h.file);
    expect(files, 'the hls_720 playlist is fetched').toContain('hls_720/index.m3u8');
    expect(files.filter((f) => f.endsWith('.ts')).length, 'segments around 01:25–01:30 are fetched').toBeGreaterThanOrEqual(1);
    expect(hls.filter((h) => !OK.has(h.status)), 'every HLS response is 200/206 (no 403/410)').toEqual([]);
    test.info().annotations.push({ type: 'hls', description: `${hls.length} HLS responses 200/206 (${files.filter((f) => f.endsWith('.ts')).length} segments)` });
    // file names and statuses only (the URLs carry the CDN token)
    test.info().annotations.push({ type: 'hls-files', description: JSON.stringify(hls.map((h) => `${h.file} ${h.status}`)) });

    // the cue question from the server preview session (no answer key in the response)
    const sessionResponse = page.waitForResponse((r) => r.url().endsWith('/cms/learning/preview/sessions') && r.request().method() === 'POST', { timeout: 60_000 });
    await cue.getByRole('button', { name: 'Hiện câu hỏi (không có đáp án)' }).click();
    const body = (await (await sessionResponse).json()) as { items?: unknown[] };
    expect((await sessionResponse).status()).toBe(201);
    expect(answerKeysIn(body.items), 'no answer key in the preview items (R6)').toEqual([]);
    await expect(cue.getByTestId('preview-cue-question')).toContainText(CUE_STEM, { timeout: 60_000 });

    // axe of the player with the cue panel open, light / dark / compact
    for (const a of APPEARANCES) {
      await applyAppearance(page, a);
      const found = await axeViolations(page, '[data-testid="video-preview"]');
      expect(found, `${a}:\n${describeFindings(found)}`).toEqual([]);
    }
    await applyAppearance(page, 'light');

    // keyboard: the focus is on Tiếp tục, Enter resumes past the cue (it does not fire again)
    await cue.getByRole('button', { name: 'Tiếp tục' }).focus();
    await expect(cue.getByRole('button', { name: 'Tiếp tục' })).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(cue).toBeHidden();
    await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.currentTime), { timeout: 30_000 }).toBeGreaterThan(90.5);
    await expect(cue).toBeHidden();

    // chapter list: "Luyện tập" seeks to 01:40 (after the cue: no pause), "Mở đầu" back to 0; aria-current follows
    const chapters = preview.getByRole('navigation', { name: 'Danh sách chương' });
    await chapters.getByRole('button', { name: 'Luyện tập · 01:40' }).click();
    await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.currentTime)).toBeGreaterThanOrEqual(100);
    await expect(chapters.getByRole('button', { name: 'Luyện tập · 01:40' })).toHaveAttribute('aria-current', 'true');
    await expect(cue).toBeHidden();
    await chapters.getByRole('button', { name: 'Mở đầu · 00:00' }).click();
    await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.currentTime)).toBeLessThan(1);
    await expect(chapters.getByRole('button', { name: 'Mở đầu · 00:00' })).toHaveAttribute('aria-current', 'true');
    await video.evaluate((v: HTMLVideoElement) => v.pause());
    expect(hls.filter((h) => !OK.has(h.status))).toEqual([]);
    expect(csp, 'no Content-Security-Policy violation').toEqual([]);
  });

  test('without native HLS: hls.js plays the HLS variant through the CDN with CORS (not MP4), pause at 01:30, cross-origin subtitle cue text', async () => {
    test.setTimeout(4 * 60_000);
    test.skip(!videoId, `missing seed data: ${VIDEO} (make seed-media)`);
    const { page } = s;
    // the Firefox path: this page has MSE but no native HLS (the player detects it on mount; no reload)
    await spaGoto(page, '/content-studio/activities');
    await page.evaluate(() => {
      const own = HTMLMediaElement.prototype.canPlayType;
      HTMLMediaElement.prototype.canPlayType = function (t: string) {
        return /mpegurl/i.test(t) ? '' : own.call(this, t);
      };
    });
    const hls = watchHls(page);
    const { preview, video } = await openPreview(page);
    const source = preview.getByTestId('preview-source');
    await expect.poll(() => hls.length, { timeout: 30_000, message: 'hls.js asks the CDN for the playlist' }).toBeGreaterThan(0);
    await expect(source).toHaveAttribute('data-kind', 'hls.js');
    await expect(source).toHaveAttribute('data-variant', 'hls_720');
    await expect(preview.getByTestId('preview-fallback')).toHaveCount(0);
    expect(await video.evaluate((v: HTMLVideoElement) => v.currentSrc.startsWith('blob:')), 'hls.js feeds the <video> through a MediaSource (blob:)').toBe(true);

    // playback through hls.js crossing 01:30 pauses at the cue; every playlist/segment XHR got CORS for the portal origin
    await video.evaluate((v: HTMLVideoElement) => {
      v.muted = true;
      v.currentTime = 85;
      return v.play();
    });
    await expect(preview.getByTestId('preview-cue')).toBeVisible({ timeout: 60_000 });
    await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.currentTime)).toBeCloseTo(90, 0);
    await expect(source).toHaveAttribute('data-kind', 'hls.js');
    const files = hls.map((h) => h.file);
    expect(files, 'hls.js fetched the hls_720 playlist').toContain('hls_720/index.m3u8');
    expect(files.filter((f) => f.endsWith('.ts')).length, 'hls.js fetched segments').toBeGreaterThanOrEqual(1);
    expect(hls.filter((h) => !OK.has(h.status) || !h.cors), 'every HLS response 200/206 with Access-Control-Allow-Origin').toEqual([]);
    test.info().annotations.push({ type: 'hls.js-files', description: JSON.stringify(hls.map((h) => `${h.file} ${h.status}${h.cors ? ' cors' : ''}`)) });

    // the cross-origin vi subtitle (CORS <track>, crossorigin=anonymous) is loaded and its cue text is shown at the playhead
    await expect.poll(async () => (await subtitleAtFirstCue(video, 'vi')).readyState, { timeout: 30_000, message: 'vi track loaded (2), not error (3)' }).toBe(2);
    const vi = await subtitleAtFirstCue(video, 'vi');
    expect(vi.cues, 'the vi WebVTT has cues').toBeGreaterThan(0);
    await expect.poll(() => modes(video)).toEqual({ vi: 'showing', en: 'disabled' });
    await video.evaluate((v: HTMLVideoElement, at) => {
      v.currentTime = at;
    }, vi.start + 0.2);
    await expect.poll(() => activeCueText(video, 'vi'), { timeout: 30_000, message: 'the vi cue at the playhead has text' }).not.toBe('');
    test.info().annotations.push({ type: 'subtitle', description: `vi: ${vi.cues} cues, first at ${vi.start}s, text shown: ${await activeCueText(video, 'vi')}` });
    await video.evaluate((v: HTMLVideoElement) => v.pause());
    expect(csp, 'no Content-Security-Policy violation').toEqual([]);
  });
});
