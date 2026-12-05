#!/usr/bin/env node
// Sinh collection Postman cho các request của bài học video (F065 T039): startActivityAttempt → reportActivityProgress →
// getActivityAttempt → submitActivityResponse (kind cue_answer) → submitActivityAttempt (+ gửi lại cùng Idempotency-Key,
// nộp lại bằng key mới → 409). Method, path và JSON Schema response lấy từ specs/openapi/eduworld-api.v1.yaml theo
// operationId (spec là nguồn duy nhất); operation đổi tên hoặc biến mất → bộ sinh báo lỗi. Không chứa secret: token
// học sinh, tenant, activity lấy từ biến môi trường.
//
// Chạy:  npm ci --prefix scripts && node specs/postman/video-lesson/generate.mjs [--check]
//   --check: không ghi file, exit 1 nếu collection đang commit khác bản sinh ra (CI).
import { createRequire } from 'node:module';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(here, '..', '..', '..');
const require = createRequire(path.join(repo, 'scripts', 'package.json'));
const yaml = require('js-yaml');

const SPEC = path.join(repo, 'specs/openapi/eduworld-api.v1.yaml');
const OUT = path.join(here, 'video-lesson.postman_collection.json');
const spec = yaml.load(fs.readFileSync(SPEC, 'utf8'));
const schemas = spec.components.schemas;

// Dereference a schema (a cycle becomes {}); drop annotations, `format`, `default`, `discriminator` and x-* (the
// Postman validator does not know every format/keyword).
const dropped = new Set(['description', 'examples', 'example', 'format', 'summary', 'discriminator', 'default']);
function deref(node, seen = new Set()) {
  if (Array.isArray(node)) return node.map((n) => deref(n, seen));
  if (!node || typeof node !== 'object') return node;
  if (node.$ref) {
    const name = node.$ref.split('/').pop();
    if (seen.has(name)) return {};
    return deref(schemas[name], new Set(seen).add(name));
  }
  const out = {};
  for (const [k, v] of Object.entries(node)) {
    if (dropped.has(k) || k.startsWith('x-')) continue;
    out[k] = deref(v, seen);
  }
  return out;
}

// operation returns method, path, 2xx status and JSON schema of an operationId of the bundle.
function operation(id) {
  for (const [p, item] of Object.entries(spec.paths)) {
    for (const [method, op] of Object.entries(item)) {
      if (op && op.operationId === id) {
        const [status, res] = Object.entries(op.responses).find(([s]) => s.startsWith('2'));
        const schema = res.content?.['application/json']?.schema;
        return { method: method.toUpperCase(), path: p, status: Number(status), schema: schema ? deref(schema) : {} };
      }
    }
  }
  throw new Error(`operationId ${id} not in ${path.relative(repo, SPEC)}`);
}

const problemSchema = deref(schemas.Problem);
const answerKeys = ['answer_key', 'scoring_rule', 'accepted_answers', 'correct_option_id', 'correct_option_ids', 'explanation',
  'option_feedback', 'hints', 'misconception_tag', 'min_response_ms', 'question_source', 'pass_threshold', 'target_segment_id'];

const js = (lines) => lines.join('\n').split('\n');
const lib = `
const ew = {
  json: function () { try { return pm.response.json(); } catch (e) { return null; } },
  uuid7: function () {
    const h = Date.now().toString(16).padStart(12, '0');
    const r = function (n) { let s = ''; for (let i = 0; i < n; i++) { s += Math.floor(Math.random() * 16).toString(16); } return s; };
    return h.slice(0, 8) + '-' + h.slice(8, 12) + '-7' + r(3) + '-' + '89ab'[Math.floor(Math.random() * 4)] + r(3) + '-' + r(12);
  },
  ok: function (status, schema) {
    pm.test('HTTP ' + status + ' + JSON Schema của OpenAPI', function () {
      pm.response.to.have.status(status);
      pm.response.to.have.jsonSchema(schema);
    });
    return ew.json() || {};
  },
  problem: function (status, code) {
    pm.test('HTTP ' + status + ' application/problem+json ' + code, function () {
      pm.response.to.have.status(status);
      pm.expect(pm.response.headers.get('Content-Type') || '').to.include('application/problem+json');
      pm.response.to.have.jsonSchema(${JSON.stringify(problemSchema)});
      pm.expect((ew.json() || {}).code).to.equal(code);
    });
  },
  noAnswerKeys: function () {
    pm.test('Không lộ đáp án hay nhánh đích xuống client (R6, ADR-0016)', function () {
      const found = [];
      const banned = ${JSON.stringify(answerKeys)};
      (function walk(x) {
        if (Array.isArray(x)) { x.forEach(walk); return; }
        if (x && typeof x === 'object') { Object.keys(x).forEach(function (k) { if (banned.indexOf(k) >= 0) { found.push(k); } walk(x[k]); }); }
      })(ew.json());
      pm.expect(found).to.eql([]);
    });
  }
};`;

// Every request: Bearer token of a student (game client), tenant of the session, Accept-Language.
const headers = (idem) => [
  { key: 'Authorization', value: 'Bearer {{access_token}}', type: 'text' },
  { key: 'X-Tenant-Id', value: '{{tenant_id}}', type: 'text' },
  { key: 'Accept-Language', value: '{{accept_language}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
  ...(idem ? [{ key: 'Idempotency-Key', value: '{{idempotency_key}}', type: 'text' }] : []),
];

// A fresh UUIDv7 Idempotency-Key per request, unless the request reuses one (replay).
const newKey = "pm.collectionVariables.set('idempotency_key', ew.uuid7());";

function request(name, op, vars, body, tests, { idem = false, pre = null } = {}) {
  let raw = op.path;
  for (const [param, v] of Object.entries(vars)) raw = raw.replace(`{${param}}`, v);
  const prerequest = [...js([lib]), ...(pre ?? (idem ? [newKey] : []))];
  return {
    name,
    event: [
      { listen: 'prerequest', script: { type: 'text/javascript', exec: prerequest } },
      { listen: 'test', script: { type: 'text/javascript', exec: [...js([lib]), ...tests] } },
    ],
    request: {
      method: op.method,
      header: headers(idem),
      ...(body === undefined ? {} : { body: { mode: 'raw', raw: body, options: { raw: { language: 'json' } } } }),
      url: { raw: `{{base_url}}${raw}`, host: ['{{base_url}}'], path: raw.split('/').filter(Boolean) },
    },
  };
}

const start = operation('startActivityAttempt');
const get = operation('getActivityAttempt');
const progress = operation('reportActivityProgress');
const respond = operation('submitActivityResponse');
const submit = operation('submitActivityAttempt');
const A = { attempt_id: '{{attempt_id}}' };
const S = (o) => JSON.stringify(o.schema);

const items = [
  request('startActivityAttempt — ghim version, render video_lesson', start, { activity_id: '{{activity_id}}' }, '{\n  "mode": "practice"\n}', [
    `const b = ew.ok(${start.status}, ${S(start)});`,
    `pm.test('activity_type = video_lesson, có attempt_id', function () {`,
    `  pm.expect(b.render && b.render.activity_type).to.equal('video_lesson');`,
    `  pm.expect(b.attempt_id).to.be.a('string');`,
    `});`,
    `ew.noAnswerKeys();`,
    `pm.collectionVariables.set('attempt_id', b.attempt_id || '');`,
    `pm.collectionVariables.set('client_seq', '0');`,
    `const cues = (b.render && b.render.render_payload && b.render.render_payload.cues) || [];`,
    `const cue = cues.find(function (c) { return c.required; }) || cues[0];`,
    `if (cue) {`,
    `  pm.collectionVariables.set('cue_id', cue.cue_id);`,
    `  const item = (b.items || []).find(function (i) { return i.position === cue.position; });`,
    `  const opts = (item && item.render_payload && item.render_payload.options) || [];`,
    `  // cue_option_id of the environment (empty in the template) would shadow a collection variable of the same name:`,
    `  // the body reads cue_answer_option = the env value when filled, else the first option of the cue question.`,
    `  pm.collectionVariables.set('cue_answer_option', pm.environment.get('cue_option_id') || (opts.length ? opts[0].id : ''));`,
    `}`,
  ], { idem: true }),
  request('reportActivityProgress — heartbeat (client_seq, watched_ranges)', progress, A,
    '{\n  "client_seq": {{client_seq}},\n  "position_ms": {{progress_position_ms}},\n  "watched_ranges": [{ "start_ms": 0, "end_ms": {{progress_position_ms}} }],\n  "playback_rate": 1\n}', [
      `const b = ew.ok(${progress.status}, ${S(progress)});`,
      `pm.test('watched_ratio trong [0, 1] (server tính, không tin client)', function () {`,
      `  pm.expect(b.watched_ratio).to.be.within(0, 1);`,
      `});`,
    ], { pre: [`pm.collectionVariables.set('client_seq', String(Number(pm.collectionVariables.get('client_seq') || '0') + 1));`] }),
  request('getActivityAttempt — resume (tiến độ đã ghi)', get, A, undefined, [
    `const b = ew.ok(${get.status}, ${S(get)});`,
    `pm.test('cùng attempt', function () { pm.expect(b.attempt_id).to.equal(pm.collectionVariables.get('attempt_id')); });`,
    `ew.noAnswerKeys();`,
  ]),
  request('submitActivityResponse — trả lời câu chèn (cue_answer, server chấm)', respond, A,
    '{\n  "kind": "cue_answer",\n  "cue_id": "{{cue_id}}",\n  "response": { "option_id": "{{cue_answer_option}}" }\n}', [
      `const b = ew.ok(${respond.status}, ${S(respond)});`,
      `pm.test('is_correct do server chấm', function () { pm.expect(b.is_correct).to.be.a('boolean'); });`,
    ], { idem: true }),
  request('submitActivityAttempt — nộp (server chấm)', submit, A, undefined, [
    `const b = ew.ok(${submit.status}, ${S(submit)});`,
    `pm.test('attempt đã nộp/chấm', function () { pm.expect(['submitted', 'graded']).to.include(b.status); });`,
    `pm.collectionVariables.set('submit_key', pm.collectionVariables.get('idempotency_key'));`,
  ], { idem: true }),
  request('submitActivityAttempt — gửi lại cùng Idempotency-Key → Idempotent-Replayed', submit, A, undefined, [
    `ew.ok(${submit.status}, ${S(submit)});`,
    `pm.test('Idempotent-Replayed: true', function () { pm.expect(pm.response.headers.get('Idempotent-Replayed')).to.equal('true'); });`,
  ], { idem: true, pre: [`pm.collectionVariables.set('idempotency_key', pm.collectionVariables.get('submit_key'));`] }),
  request('submitActivityAttempt — nộp lại bằng key mới → 409 ATTEMPT_ALREADY_SUBMITTED', submit, A, undefined, [
    `ew.problem(409, 'ATTEMPT_ALREADY_SUBMITTED');`,
  ], { idem: true }),
];

const collection = {
  info: {
    name: 'EduWorld — bài học video (F065)',
    _postman_id: '2c6a0f65-0f65-4d1e-9a65-00000000f065',
    description: 'Request start/progress/responses/submit của bài học video (video_lesson), sinh từ specs/openapi/eduworld-api.v1.yaml. KHÔNG SỬA TAY: chạy node specs/postman/video-lesson/generate.mjs. Hướng dẫn: README.md cùng thư mục.',
    schema: 'https://schema.getpostman.com/json/collection/v2.1.0/collection.json',
  },
  variable: [
    { key: 'attempt_id', value: '' }, { key: 'cue_id', value: '' }, { key: 'cue_answer_option', value: '' },
    { key: 'client_seq', value: '0' }, { key: 'idempotency_key', value: '' }, { key: 'submit_key', value: '' },
  ],
  item: items,
};

const text = JSON.stringify(collection, null, 2) + '\n';
if (process.argv.includes('--check')) {
  const cur = fs.existsSync(OUT) ? fs.readFileSync(OUT, 'utf8').replace(/\r\n/g, '\n') : '';
  if (cur !== text) { console.error('video-lesson: collection lỗi thời — chạy node specs/postman/video-lesson/generate.mjs'); process.exit(1); }
  console.log('video-lesson: collection khớp OpenAPI');
} else {
  fs.writeFileSync(OUT, text);
  console.log(`video-lesson: ${items.length} request → ${path.relative(repo, OUT)}`);
}
