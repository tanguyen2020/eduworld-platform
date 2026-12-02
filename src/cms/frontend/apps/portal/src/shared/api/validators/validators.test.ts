// SECURITY_ARCHITECTURE §13.3 (portal CSP without 'unsafe-eval'): the validators precompiled by gen-validators.mjs
// (ajv standalone code) behave exactly like the same schemas compiled by ajv at runtime, as the editors did before —
// for every exported validator, same result and same errors (keyword, instancePath, schemaPath, params, message) on
// valid fixtures and on invalid ones derived from them; the committed modules equal the generator output and contain
// no runtime code evaluation.
import Ajv2020, { type ValidateFunction } from 'ajv/dist/2020';
import { newQuestionDraft, QUESTION_TYPES, type OptionItem, type QuestionDraft, type QuestionType } from '@eduworld/ops-ui/content';
import fs from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { expected } from '../../../../scripts/gen-validators.mjs';
import { validatorModules } from '../../../../scripts/validator-specs.mjs';
import * as activityValidators from './activity-validators.gen.js';
import * as questionValidators from './question-validators.gen.js';
import type { GeneratedValidator } from './question-validators.gen.js';

const GENERATED: Record<string, Record<string, GeneratedValidator>> = {
  'question-validators.gen.js': questionValidators as unknown as Record<string, GeneratedValidator>,
  'activity-validators.gen.js': activityValidators as unknown as Record<string, GeneratedValidator>,
};

const U = (n: number) => `0193a4d2-0000-7000-8000-${String(n).padStart(12, '0')}`;
const text = (s: string) => ({ blocks: [{ type: 'paragraph', text: s }] });

/** A question draft the author completed (answers chosen, texts typed) — like the editor sends. */
function filled(type: QuestionType): QuestionDraft {
  const d = newQuestionDraft(type);
  const rp = d.render_payload;
  const fill = (list: unknown) => (list as OptionItem[]).map((o, i) => ({ ...o, content: text(`Mục ${i + 1}`) }));
  switch (type) {
    case 'single_choice': {
      const opts = fill(rp.options);
      opts[1] = { ...opts[1]!, feedback: { vi: 'Chưa đúng', en: 'Not quite' }, misconception_tag: 'off_by_one' };
      return { ...d, render_payload: { ...rp, options: opts }, answer_key: { correct_option_id: opts[0]!.id } };
    }
    case 'multiple_choice': {
      const opts = fill(rp.options);
      return { ...d, render_payload: { ...rp, options: opts }, answer_key: { correct_option_ids: [opts[0]!.id, opts[2]!.id] } };
    }
    case 'true_false':
      return { ...d, answer_key: { value: false } };
    case 'fill_in_blank': {
      const b = (rp.blanks as { id: string }[])[0]!.id;
      return { ...d, answer_key: { blanks: { [b]: { accepted: ['Hà Nội'], match: 'normalized' } } } };
    }
    case 'short_answer':
      return { ...d, answer_key: { accepted: ['mèo'], match: 'normalized' } };
    case 'numeric':
      return { ...d, answer_key: { value: 12.5, tolerance: { type: 'absolute', value: 0.01 }, accept_equivalent_forms: true } };
    case 'matching': {
      const left = fill(rp.left);
      const right = fill(rp.right);
      return { ...d, render_payload: { ...rp, left, right }, answer_key: { pairs: [[left[0]!.id, right[1]!.id], [left[1]!.id, right[0]!.id]] } };
    }
    case 'ordering': {
      const items = fill(rp.items);
      return { ...d, render_payload: { ...rp, items }, answer_key: { order: items.map((x) => x.id) } };
    }
    case 'drag_drop': {
      const draggables = fill(rp.draggables);
      const zones = (rp.zones as { id: string }[]).map((z) => ({ ...z, label: 'Số chẵn' }));
      return { ...d, render_payload: { ...rp, draggables, zones }, answer_key: { placements: { [draggables[0]!.id]: zones[0]!.id } } };
    }
    case 'image_based':
      return { ...d, render_payload: { ...rp, image_media_ref: U(9) }, answer_key: { regions: [{ id: 'h_heart', shape: 'circle', cx: 512, cy: 300, r: 60 }], correct_region_ids: ['h_heart'] } };
    case 'interactive':
      return { ...d, render_payload: { widget: 'balance_scale', widget_version: '1.0', config: { max_moves: 6 } }, answer_key: { validator: 'balance_scale.equal', params: { target: 8 } } };
  }
}

const TYPE_DEF: Record<QuestionType, string> = {
  single_choice: 'singleChoice',
  multiple_choice: 'multipleChoice',
  true_false: 'trueFalse',
  fill_in_blank: 'fillBlank',
  short_answer: 'shortAnswer',
  numeric: 'numeric',
  matching: 'matching',
  ordering: 'ordering',
  drag_drop: 'dragDrop',
  image_based: 'imageBased',
  interactive: 'interactive',
};

const QUESTION_TYPES_ALL = QUESTION_TYPES as readonly QuestionType[];
const questionSamples: Record<string, unknown[]> = {
  richContent: [
    text('Đề bài mẫu'),
    { blocks: [{ type: 'heading', text: 'Phần 1', level: 2 }, { type: 'math', latex: '\\frac{1}{2}' }, { type: 'image', media_ref: U(1), alt: 'Hình' }], audio_ref: U(2) },
  ],
  scoringRule: [{ mode: 'all_or_nothing' }, { mode: 'partial', partial_method: 'proportional', min_score: 0 }],
};
for (const t of QUESTION_TYPES_ALL) {
  const def = TYPE_DEF[t];
  const draft = newQuestionDraft(t);
  const done = filled(t);
  questionSamples[`${def}RenderPayload`] = [done.render_payload, draft.render_payload];
  questionSamples[`${def}AnswerKey`] = [done.answer_key, draft.answer_key];
  questionSamples.scoringRule!.push(draft.scoring_rule);
}

const QV = U(101);
const quizSchema = JSON.parse(fs.readFileSync(path.resolve(__dirname, '../schemas/activities/quiz.schema.json'), 'utf8')) as { properties: { content: { properties: { allowed_question_types: { default: string[] } } } } };
const questionsConfig = (allowed?: string[]) => ({
  content: { question_source: { kind: 'questions', questions: [{ question_version_id: QV }] }, ...(allowed ? { allowed_question_types: allowed } : {}) },
  evaluation: { strategies: ['auto'], max_score: 10 },
  feedback: { timing: 'immediate' },
  completion_rule: { mode: 'submit' },
});
const activitySamples: Record<string, unknown[]> = {
  quiz: [questionsConfig(quizSchema.properties.content.properties.allowed_question_types.default), { ...questionsConfig(), content: { question_source: { kind: 'questions', questions: [] }, timed: { total_seconds: 5 } }, feedback: { timing: 'soon' } }],
  interactive_exercise: [questionsConfig(['fill_in_blank', 'numeric']), questionsConfig(['single_choice'])],
  video_lesson: [
    {
      content: { video_asset_id: U(11), duration_ms: 600000, chapters: [{ chapter_id: 'intro', title: { vi: 'Mở đầu' }, start_ms: 0, end_ms: 60000 }], subtitles: [{ language: 'vi', subtitle_asset_id: U(12), is_default: true }], embedded_questions: [{ cue_id: 'cue_1', at_ms: 90000, question_version_id: QV }] },
      interaction: { allow_seek: 'watched_only', playback_rates: [0.75, 1, 1.25] },
      evaluation: { strategies: ['completion', 'auto'], max_score: 10 },
      feedback: { timing: 'immediate' },
      completion_rule: { mode: 'min_watched_ratio', min_watched_ratio: 0.9, require_required_cues: true },
    },
  ],
  audio_lesson: [
    {
      content: { audio_asset_id: U(21), segments: [{ segment_id: 'part_1', title: { vi: 'Phần 1' }, start_ms: 0, end_ms: 30000 }], questions: [{ question_version_id: QV, at_ms: 30000 }] },
      interaction: { allow_speed_change: true, show_transcript: 'after_complete' },
      evaluation: { strategies: ['completion', 'auto'], max_score: 10 },
      feedback: { timing: 'immediate' },
      completion_rule: { mode: 'min_watched_ratio', min_watched_ratio: 0.9 },
    },
  ],
  simulation: [
    {
      content: { simulation_kind: 'physics', template_code: 'physics.pendulum', min_template_version: 1, parameters: { length: 1.5, damping: false, label: 'A' }, goals: [{ goal_id: 'period', description: { vi: 'Đo chu kỳ' }, check: { metric: 'period_s', operator: 'abs_diff_lte', value: 2.45, tolerance: 0.1 } }], steps: [{ step_id: 's1', instruction: { vi: 'Thả con lắc' } }], questions: [{ question_version_id: QV }], seed_policy: 'per_attempt' },
      interaction: { show_measurements: true },
      evaluation: { strategies: ['deterministic_check', 'auto'], max_score: 10 },
      feedback: { timing: 'immediate' },
      completion_rule: { mode: 'goals_met' },
    },
  ],
};

const SAMPLES: Record<string, Record<string, unknown[]>> = { 'question-validators.gen.js': questionSamples, 'activity-validators.gen.js': activitySamples };

const LONG = 'x'.repeat(5001);
const clone = <T,>(v: T): T => JSON.parse(JSON.stringify(v)) as T;

/** Invalid (or edge) variants of a value: at every node, delete / null / wrong types / over-long string / extra key / empty or grown array. */
function variants(root: unknown): unknown[] {
  const out: unknown[] = [undefined, null, 0, -1, '', LONG, true, [], {}, { zz_extra: 1 }];
  const walk = (node: unknown, setAt: (v: unknown) => unknown, del: (() => unknown) | null) => {
    for (const v of [null, -1, 1.5, LONG, true, [], {}]) out.push(setAt(v));
    if (del) out.push(del());
    if (Array.isArray(node)) {
      out.push(setAt([]));
      if (node.length) out.push(setAt([...node, ...node, ...node, ...node, ...node, ...node]));
      node.forEach((child, i) =>
        walk(
          child,
          (v) => setAt(node.map((c, j) => (j === i ? v : c))),
          () => setAt(node.filter((_, j) => j !== i)),
        ),
      );
    } else if (node && typeof node === 'object') {
      const o = node as Record<string, unknown>;
      out.push(setAt({ ...o, zz_extra: 1 }));
      for (const k of Object.keys(o)) {
        walk(
          o[k],
          (v) => setAt({ ...o, [k]: v }),
          () => {
            const { [k]: _drop, ...rest } = o;
            void _drop;
            return setAt(rest);
          },
        );
      }
    }
  };
  walk(root, (v) => clone(v), null);
  return out;
}

describe('precompiled validators (SECURITY_ARCHITECTURE §13.3)', () => {
  it('the committed modules equal the generator output (gen:validators --check) and never evaluate code', () => {
    for (const { name, content } of expected()) {
      const file = fs.readFileSync(path.resolve(__dirname, name), 'utf8').replace(/\r\n/g, '\n');
      expect(file, name).toBe(content);
      expect(file, name).not.toMatch(/new Function|\beval\(|\brequire\(/);
    }
  });

  for (const m of validatorModules()) {
    describe(m.file, () => {
      const ajv = new Ajv2020(m.options);
      for (const [name, f] of Object.entries(m.formats)) ajv.addFormat(name, f);
      for (const s of m.schemas) ajv.addSchema(s);
      const generated = GENERATED[m.file]!;

      it('exports exactly the validators of validator-specs.mjs', () => {
        expect(Object.keys(generated).sort()).toEqual(Object.keys(m.exports).sort());
      });

      it.each(Object.keys(m.exports))('%s: same result and errors as runtime-compiled ajv on valid and invalid fixtures', (name) => {
        const runtime: ValidateFunction = ajv.compile(m.exports[name]!);
        const gen = generated[name]!;
        const samples = SAMPLES[m.file]![name] ?? [];
        expect(samples.length, `${name}: no valid fixture`).toBeGreaterThan(0);
        let valid = 0;
        let invalid = 0;
        for (const sample of samples) {
          for (const value of [sample, ...variants(sample)]) {
            const a = runtime(value);
            const b = gen(value);
            expect(b, `${name} ${JSON.stringify(value)?.slice(0, 200)}`).toBe(a);
            expect(gen.errors ?? null, `${name} ${JSON.stringify(value)?.slice(0, 200)}`).toEqual(runtime.errors ?? null);
            if (a) valid++;
            else invalid++;
          }
        }
        // each validator is compared on both branches: at least one valid fixture, many invalid ones
        expect(runtime(samples[0]), `${name}: first fixture must be valid — ${JSON.stringify(runtime.errors)}`).toBe(true);
        expect(valid).toBeGreaterThan(0);
        expect(invalid).toBeGreaterThan(10);
      });
    });
  }
});
