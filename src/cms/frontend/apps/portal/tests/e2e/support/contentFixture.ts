// Content fixture of the @F058 suites (F058 T004): names the seeded dev data (fixtures/content/activities.json) so the
// suites share one source instead of repeating file names, curriculum codes and accounts. FAKE DEV DATA (AGENTS R17).
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const FILE = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../fixtures/content/activities.json');

export interface ContentFixture {
  tag: string;
  tenant: { name: string; author: string; reviewer: string };
  curriculum: { subject: string; grade: string; topic: string; objective: string };
  audioExemptReason: string;
  quiz: {
    titlePrefix: string;
    questionType: string;
    questionCount: number;
    student: { username: string; grade: number; clientVersion: string; platform: string };
  };
  video: {
    title: string;
    file: string;
    durationSeconds: number;
    chapters: { startSeconds: number; endSeconds: number }[];
    subtitles: { language: string; file: string; isDefault: boolean }[];
    cue: { atSeconds: number; question: string; stem: string };
  };
}

export const CONTENT = JSON.parse(fs.readFileSync(FILE, 'utf8')) as ContentFixture;

/** Regular expression of a fixture pattern (curriculum codes are stored as regex sources). */
export const re = (source: string) => new RegExp(source);
