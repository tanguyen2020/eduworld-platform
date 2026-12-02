// The JSON Schema validators of the content editors (SECURITY_ARCHITECTURE §13.3: no runtime code generation, so the
// portal CSP has no script-src 'unsafe-eval'). Single definition used twice:
//   - gen-validators.mjs compiles them with ajv standalone code generation into src/shared/api/validators/*.gen.js
//     (committed, checked by `pnpm gen:check`) — the bundle ships plain functions, never `new Function`;
//   - validators.gen.test.ts compiles the same definitions with ajv at runtime and checks that the generated functions
//     give the same result and the same errors on valid and invalid fixtures.
// Ajv options and formats are the ones the editors used at runtime before (schemaValidator.ts — F053-AC-14,
// activityModel.ts — F058-AC-02). The schemas are the generated copies of specs/schemas (gen-schemas.mjs).
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = path.dirname(fileURLToPath(import.meta.url));
export const PORTAL_DIR = path.resolve(HERE, '..');
export const SCHEMA_DIR = path.join(PORTAL_DIR, 'src/shared/api/schemas');
export const OUT_DIR = path.join(PORTAL_DIR, 'src/shared/api/validators');

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const read = (name) => JSON.parse(fs.readFileSync(path.join(SCHEMA_DIR, name), 'utf8'));

/** question.schema.json `$defs` name of each question type (the export names use them). */
export const QUESTION_DEFS = ['singleChoice', 'multipleChoice', 'trueFalse', 'fillBlank', 'shortAnswer', 'numeric', 'matching', 'ordering', 'dragDrop', 'imageBased', 'interactive'];

/** Activity type → its config schema (the activity types with a client-side config check). */
export const ACTIVITY_SCHEMAS = {
  quiz: 'activities/quiz.schema.json',
  interactive_exercise: 'activities/interactive-exercise.schema.json',
  video_lesson: 'activities/video-lesson.schema.json',
  audio_lesson: 'activities/audio-lesson.schema.json',
  simulation: 'activities/simulation.schema.json',
};

/**
 * @typedef {{ file: string, options: object, formats: Record<string, RegExp | true>, schemas: object[], exports: Record<string, object> }} ValidatorModule
 * file: output module in OUT_DIR; options/formats: the Ajv2020 setup; schemas: added with addSchema; exports: export name → root schema.
 * @returns {ValidatorModule[]}
 */
export function validatorModules() {
  const question = read('question.schema.json');
  const qid = question.$id;
  const qExports = { richContent: { $ref: `${qid}#/$defs/richContent` }, scoringRule: { $ref: `${qid}#/$defs/scoringRule` } };
  for (const def of QUESTION_DEFS) {
    qExports[`${def}RenderPayload`] = { $ref: `${qid}#/$defs/${def}/properties/render_payload` };
    qExports[`${def}AnswerKey`] = { $ref: `${qid}#/$defs/${def}/properties/answer_key` };
  }

  const base = read('activities/activity-base.schema.json');
  const typeSchemas = Object.fromEntries(Object.entries(ACTIVITY_SCHEMAS).map(([type, file]) => [type, read(file)]));
  const aExports = {};
  for (const [type, schema] of Object.entries(typeSchemas)) {
    // The config of ActivityDefinitionInput, checked with the definitions of the type schema (same wrapper as the server).
    aExports[type] = {
      type: 'object',
      required: ['content', 'evaluation', 'feedback', 'completion_rule'],
      properties: {
        content: { $ref: `${schema.$id}#/properties/content` },
        interaction: { $ref: `${schema.$id}#/properties/interaction` },
        evaluation: { $ref: `${base.$id}#/$defs/evaluation` },
        feedback: { $ref: `${base.$id}#/$defs/feedback` },
        completion_rule: { $ref: `${base.$id}#/$defs/completionRule` },
      },
      additionalProperties: false,
    };
  }

  return [
    {
      file: 'question-validators.gen.js',
      options: { strict: false, allErrors: true },
      formats: { uuid: UUID, 'date-time': true },
      schemas: [read('enums.schema.json'), question],
      exports: qExports,
    },
    {
      file: 'activity-validators.gen.js',
      options: { strict: false, allErrors: true },
      formats: { uuid: UUID, 'date-time': true, uri: true },
      schemas: [read('enums.schema.json'), base, ...Object.values(typeSchemas)],
      exports: aExports,
    },
  ];
}
