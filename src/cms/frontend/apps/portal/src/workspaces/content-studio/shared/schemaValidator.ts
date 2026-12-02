// schemaValidator (F053 T017, F053-AC-14, research R2, AGENTS R33): validates the authoring parts of a question with
// the generated copy of specs/schemas/question.schema.json (ajv 2020-12) before saving — stem, explanation, hints
// (richContent), the type's render_payload / answer_key and the scoring rule — and maps each error to the dotted
// field path used by the editor (`stem.blocks.0.text`, `render_payload.options.1.feedback`), like a server
// `422 VALIDATION_FAILED` (`errors[].field`). The server validates again (F022/F023). The validators are precompiled
// at build time (ajv standalone, scripts/gen-validators.mjs — SECURITY_ARCHITECTURE §13.3: no runtime compilation, so
// the portal CSP has no 'unsafe-eval').
import type { ErrorObject } from 'ajv';
import type { QuestionDraft, QuestionType } from '@eduworld/ops-ui/content';
import * as validators from '../../../shared/api/validators/question-validators.gen.js';
import type { GeneratedValidator } from '../../../shared/api/validators/question-validators.gen.js';

/** question.schema.json `$defs` name of each type. */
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

export interface SchemaFieldError {
  /** Dotted field path of the editor. */
  field: string;
  /** ajv keyword: maxLength, minItems, required, pattern… */
  keyword: string;
  params: Record<string, unknown>;
}

/** Precompiled validator by name: richContent, scoringRule, <typeDef>RenderPayload, <typeDef>AnswerKey (validator-specs.mjs). */
const VALIDATORS = validators as unknown as Record<string, GeneratedValidator>;

/** `/blocks/0/text` under `stem` → `stem.blocks.0.text`; a missing property is reported on the property itself. */
export function toFieldPath(prefix: string, e: ErrorObject): string {
  const parts = e.instancePath.split('/').filter(Boolean).map((p) => p.replace(/~1/g, '/').replace(/~0/g, '~'));
  if (e.keyword === 'required' && typeof e.params.missingProperty === 'string') parts.push(e.params.missingProperty);
  return [prefix, ...parts].filter(Boolean).join('.');
}

// oneOf / if-then wrappers repeat the leaf errors: keep only the leaves
const NOISE = new Set(['oneOf', 'anyOf', 'if', 'not', 'propertyNames']);

function run(prefix: string, name: string, value: unknown): SchemaFieldError[] {
  if (value === undefined) return [];
  const v = VALIDATORS[name];
  if (!v) throw new Error(`schemaValidator: no precompiled validator ${name}`);
  if (v(value)) return [];
  return (v.errors ?? []).filter((e) => !NOISE.has(e.keyword)).map((e) => ({ field: toFieldPath(prefix, e), keyword: e.keyword, params: e.params as Record<string, unknown> }));
}

/** Schema errors of the authoring parts of a question draft (empty = valid). */
export function validateQuestionDraft(d: QuestionDraft): SchemaFieldError[] {
  const def = TYPE_DEF[d.type];
  const out = [
    ...run('stem', 'richContent', d.stem),
    ...run('explanation', 'richContent', d.explanation),
    ...(d.hints ?? []).flatMap((h, i) => run(`hints.${i}`, 'richContent', h)),
    ...run('render_payload', `${def}RenderPayload`, d.render_payload),
    ...run('answer_key', `${def}AnswerKey`, d.answer_key),
    ...run('scoring_rule', 'scoringRule', d.scoring_rule),
  ];
  if ((d.hints?.length ?? 0) > 5) out.push({ field: 'hints', keyword: 'maxItems', params: { limit: 5 } });
  // one message per field
  const seen = new Set<string>();
  return out.filter((e) => (seen.has(e.field) ? false : (seen.add(e.field), true)));
}

/** i18n key + options of a schema error (`content_studio.validation.<keyword>`). */
export function schemaErrorMessage(e: SchemaFieldError, t: (k: string, o?: Record<string, unknown>) => string): string {
  const known = ['maxLength', 'minLength', 'maxItems', 'minItems', 'required', 'pattern', 'enum', 'type'];
  return t(`content_studio.validation.${known.includes(e.keyword) ? e.keyword : 'invalid'}`, { limit: e.params.limit ?? '' });
}
