// Question editor helpers of the @F053 suites (real stack, OQ F051-9): the fixture (fixtures/content/formulas.json,
// F053 T004), locators of the editor of /content-studio/question-bank and the soft-delete of what a suite created
// (AGENTS R21: DELETE of the API = soft-delete). FAKE DEV DATA only; no answer key is sent to a student (AGENTS R6).
import { expect, type Locator, type Page, type Response } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import zlib from 'node:zlib';
import type { DirectApi } from './directApi';
import { openOptions, spaGoto } from './nav';

const FIXTURES = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../fixtures/content');

export interface Formula {
  id: string;
  latex: string;
  display: boolean;
}
export interface FormulaFixture {
  tag: string;
  namePrefix: string;
  accounts: { author: string; reviewer: string; tenantManager: string; otherTenant: string; systemAdmin: string };
  tenant: { name: string; code: string };
  media: { image: { file: string; mime: string; altText: string; license: string }; audio: { file: string; mime: string } };
  audioExemptReason: string;
  formulas: { math: Formula[]; physics: Formula[]; chemistry: Formula[] };
  invalid: { forbidden: { latex: string; code: string }; syntax: { latex: string; code: string } };
  limits: { stem: number; option: number; feedback: number; misconceptionTag: number; changeNote: number };
}

export const F053 = JSON.parse(fs.readFileSync(path.join(FIXTURES, 'formulas.json'), 'utf8')) as FormulaFixture;
/** Absolute path of a fixture file (`media/...`). */
export const fixtureFile = (rel: string) => path.join(FIXTURES, rel);
/** Unique name of a run: `e2e-f053-<stamp>` (every item a suite creates starts with it). */
export const runName = (what: string) => `${F053.namePrefix}-${Date.now().toString(36)} ${what}`;

export const QUESTION_NEW = '/content-studio/question-bank/new';
export const questionUrl = (id: string) => `/content-studio/question-bank/${id}`;
export const CREATE_QUESTION = /\/api\/v1\/cms\/learning\/questions$/;
export const UPDATE_DRAFT = /\/api\/v1\/cms\/learning\/questions\/[^/?]+\/versions\/\d+$/;
export const TRANSITION = /\/api\/v1\/cms\/learning\/content\/question\/[^/]+\/versions\/\d+:transition$/;
export const PUBLISH = /\/api\/v1\/cms\/learning\/content\/question\/[^/]+\/versions\/\d+:publish$/;
export const BAR = 'Trạng thái và thao tác';
export const BLOCKERS = 'Chưa thể gửi duyệt hoặc xuất bản, còn thiếu:';

export const statusBar = (page: Page) => page.getByRole('region', { name: BAR });
export const blockers = (page: Page) => page.getByRole('list', { name: BLOCKERS });

/** Text box of a rich-content group (`Đề bài`, `Phương án 2`, …) in a language column. */
export function textIn(page: Page, group: string, lang: 'Tiếng Việt' | 'Tiếng Anh' = 'Tiếng Việt'): Locator {
  return page.getByRole('group', { name: group, exact: true }).getByRole('textbox', { name: `Đoạn văn (${lang})` }).first();
}

/** Picks one option of an antd select by its accessible name. */
export async function choose(page: Page, label: string, option: RegExp): Promise<void> {
  await page.getByRole('combobox', { name: label, exact: true }).click({ force: true });
  await openOptions(page).filter({ hasText: option }).first().click();
  await page.keyboard.press('Escape');
}

/**
 * Fills a new single-choice question: stem, options (vi), the correct one (1-based) and the metadata createQuestion
 * requires — grade, subject (Toán), a topic of the current curriculum version (which pins curriculum_version_id),
 * one LO of that topic and the difficulty.
 */
export async function fillSingleChoice(page: Page, q: { stem: string; options: string[]; correct: number; grade: number; topic?: RegExp; objective?: RegExp }): Promise<void> {
  await textIn(page, 'Đề bài').fill(q.stem);
  for (const [i, text] of q.options.entries()) await textIn(page, `Phương án ${i + 1}`).fill(text);
  await page.getByRole('radio', { name: 'Đáp án đúng' }).nth(q.correct - 1).check();
  await fillMeta(page, q);
}

/** Grade, subject, topic (first one of the current curriculum version unless given), LO (first unless given), difficulty. */
export async function fillMeta(page: Page, q: { grade: number; topic?: RegExp; objective?: RegExp; difficulty?: number }): Promise<void> {
  await choose(page, 'Khối lớp', new RegExp(`(^|\\D)${q.grade}$`));
  await choose(page, 'Môn học', /^Toán/);
  await expect(page.getByText(/^Chủ đề theo chương trình /)).toBeVisible({ timeout: 30_000 });
  await choose(page, 'Chủ đề', q.topic ?? /\S/);
  await page.getByRole('combobox', { name: 'Mục tiêu học tập (LO)', exact: true }).click({ force: true });
  const lo = q.objective ? openOptions(page).filter({ hasText: q.objective }).first() : openOptions(page).first();
  await expect(lo).toBeVisible({ timeout: 30_000 });
  await lo.click();
  await page.keyboard.press('Escape');
  await page.getByRole('spinbutton', { name: 'Độ khó (1–5)', exact: true }).fill(String(q.difficulty ?? 2));
}

/** Opens a new question editor. */
export async function openNewQuestion(page: Page): Promise<void> {
  // the same route again would keep the mounted form (and its question type): go through the list first
  if (new URL(page.url()).pathname === QUESTION_NEW) {
    await spaGoto(page, '/content-studio/question-bank');
    await expect(page.getByRole('heading', { name: 'Tạo câu hỏi', level: 1 })).toBeHidden({ timeout: 30_000 });
  }
  await spaGoto(page, QUESTION_NEW);
  await expect(page.getByRole('heading', { name: 'Tạo câu hỏi', level: 1 })).toBeVisible({ timeout: 60_000 });
  await expect(textIn(page, 'Đề bài')).toBeVisible({ timeout: 30_000 });
}

/** Saves a new question (createQuestion 201 with an Idempotency-Key) and returns its id once the URL is the editor's. */
export async function saveNewQuestion(page: Page): Promise<{ id: string; response: Response }> {
  const created = page.waitForResponse((r) => CREATE_QUESTION.test(r.url()) && r.request().method() === 'POST', { timeout: 60_000 });
  await statusBar(page).getByRole('button', { name: 'Lưu', exact: true }).click();
  const response = await created;
  // a refusal names its field errors (no secret in them)
  expect(response.status(), `createQuestion ${response.status() === 201 ? '' : await response.text()}`).toBe(201);
  expect(response.request().headers()['idempotency-key'], 'createQuestion Idempotency-Key').toBeTruthy();
  const body = (await response.json()) as { content_id?: string; question_id?: string };
  const id = body.content_id ?? body.question_id ?? '';
  expect(id).toBeTruthy();
  await page.waitForURL((u) => u.pathname === questionUrl(id), { timeout: 30_000 });
  return { id, response };
}

/** Soft-deletes a question a suite created (DELETE with If-Match of its current row version). */
export async function softDeleteQuestion(api: DirectApi, id: string, tenant?: string | null): Promise<number> {
  const got = await api.call('GET', `/cms/learning/questions/${id}`, { tenant });
  if (got.status() === 404) return 404;
  const etag = got.headers()['etag'];
  const del = await api.call('DELETE', `/cms/learning/questions/${id}`, { tenant, headers: etag ? { 'if-match': etag } : {} });
  return del.status();
}

const CRC_TABLE = Array.from({ length: 256 }, (_, n) => {
  let c = n;
  for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
  return c >>> 0;
});
function crc32(buf: Buffer): number {
  let c = 0xffffffff;
  for (const b of buf) c = CRC_TABLE[(c ^ b) & 0xff]! ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}
function pngChunk(type: string, data: Buffer): Buffer {
  const len = Buffer.alloc(4);
  len.writeUInt32BE(data.length);
  const body = Buffer.concat([Buffer.from(type, 'ascii'), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(body));
  return Buffer.concat([len, body, crc]);
}

/**
 * A fixture file with bytes unique to this run (media are keyed by sha256, so the same bytes of an earlier run would
 * come back as `duplicate_of` an asset of that run): the image is a fresh 8×8 PNG of a random colour, the audio the
 * fixture WAV with its samples nudged. Synthetic data only.
 */
export function uniqueMedia(kind: 'image' | 'audio'): { name: string; mimeType: string; buffer: Buffer } {
  if (kind === 'image') {
    const [r, g, b] = [0, 1, 2].map(() => Math.floor(Math.random() * 256));
    const ihdr = Buffer.alloc(13);
    ihdr.writeUInt32BE(8, 0);
    ihdr.writeUInt32BE(8, 4);
    ihdr.set([8, 2, 0, 0, 0], 8); // 8-bit RGB
    const row = Buffer.from([0, ...Array.from({ length: 8 }, () => [r!, g!, b!]).flat()]);
    const idat = zlib.deflateSync(Buffer.concat(Array.from({ length: 8 }, () => row)));
    const png = Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), pngChunk('IHDR', ihdr), pngChunk('IDAT', idat), pngChunk('IEND', Buffer.alloc(0))]);
    return { name: path.basename(F053.media.image.file), mimeType: 'image/png', buffer: png };
  }
  const wav = Buffer.from(fs.readFileSync(fixtureFile(F053.media.audio.file)));
  for (let i = 44; i < wav.length; i += 97) wav[i] = (wav[i]! + 1 + Math.floor(Math.random() * 3)) & 0xff;
  return { name: path.basename(F053.media.audio.file), mimeType: 'audio/wav', buffer: wav };
}

/**
 * DEV HARNESS ONLY, for a stack started before 2026-12-10 (not a mock — the bytes reach the real object storage).
 * Since F053 (spec Clarifications 2026-12-10) the local compose signs presigned URLs for EW_S3_PUBLIC_ENDPOINT
 * (`http://localhost:4566`) and s3-init sets the bucket CORS for EW_S3_CORS_ALLOWED_ORIGINS, so nothing needs routing
 * and these variables stay unset. An older stack presigns with the docker service host (`floci:4566`), which a browser
 * on the host cannot resolve: with EW_E2E_S3_INTERNAL_ORIGIN (that origin) and EW_E2E_S3_PUBLIC_ORIGIN (its published
 * port on the host) set, requests to it go to the public origin with the signed Host header kept, and the browser gets
 * the CORS answer the storage would give the portal origin. Unset: nothing is routed. Staging/production presign a
 * public endpoint (ADR-0075), so nothing of this applies there.
 */
export async function routeDevObjectStorage(page: Page): Promise<void> {
  const internal = process.env.EW_E2E_S3_INTERNAL_ORIGIN;
  const pub = process.env.EW_E2E_S3_PUBLIC_ORIGIN;
  if (!internal || !pub) return;
  const host = new URL(internal).host;
  await page.context().route((u) => u.origin === new URL(internal).origin, async (route) => {
    const req = route.request();
    const origin = req.headers()['origin'] ?? '*';
    const cors = { 'access-control-allow-origin': origin, 'access-control-allow-methods': 'PUT, GET, HEAD', 'access-control-allow-headers': req.headers()['access-control-request-headers'] ?? '*', 'access-control-expose-headers': 'ETag' };
    if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers: cors });
    const u = new URL(req.url());
    const response = await route.fetch({ url: `${pub.replace(/\/$/, '')}${u.pathname}${u.search}`, headers: { ...req.headers(), host } });
    await route.fulfill({ response, headers: { ...response.headers(), ...cors } });
  });
}
