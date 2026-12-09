// @vitest-environment node
// F057 T043 (F057-AC-21, ADR-0041, AGENTS R33) + T003: every input limit of workspace D equals the schema field it
// names in specs/openapi/eduworld-api.v1.yaml; the low-days warning equals CONFIG_DEFAULTS; translations vi/en of the
// workspace have the same keys and none is empty; clone types never include student data (AGENTS R22). F059 adds its
// limits (F059-AC-27) and the display values principal_cache_ttl / audit_query_max_range_days of CONFIG_DEFAULTS.
import fs from 'node:fs';
import path from 'node:path';
import yaml from 'js-yaml';
import { describe, expect, it } from 'vitest';
import { CLONABLE_TYPES } from './api/clones';
import { ASSIGNABLE_TYPES } from './api/assignments';
import { TRASH_TYPES } from './api/trash';
import en from '../../i18n/platform/en.json';
import vi from '../../i18n/platform/vi.json';
import { AUDIT_MAX_RANGE_DAYS, CLEANUP_LOW_DAYS_WARNING, LIMITS, PAGE_SIZE, PRINCIPAL_CACHE_TTL_SECONDS } from './limits';

const REPO = path.resolve(__dirname, '../../../../../../../..');
type Node = Record<string, unknown>;
const spec = yaml.load(fs.readFileSync(path.join(REPO, 'specs/openapi/eduworld-api.v1.yaml'), 'utf8')) as Node;

const deref = (n: Node): Node => {
  if (typeof n.$ref !== 'string') return n;
  return deref(n.$ref.slice(2).split('/').reduce<Node>((o, k) => o[k] as Node, spec));
};

/** Resolves a `source` pointer of limits.ts to its schema. */
function schemaAt(source: string): Node {
  if (source.startsWith('components.parameters.')) {
    const param = deref(((spec.components as Node).parameters as Node)[source.split('.')[2]!] as Node);
    return deref(param.schema as Node);
  }
  if (source.startsWith('components.schemas.')) {
    const [, , schema, , field] = source.split('.');
    return deref(((deref(((spec.components as Node).schemas as Node)[schema!] as Node).properties as Node)[field!]) as Node);
  }
  const m = /^paths\.(.+)\.(get|post|put|patch|delete)\.(parameters|requestBody)\.(.+)$/.exec(source)!;
  const op = ((spec.paths as Node)[m[1]!] as Node)[m[2]!] as Node;
  if (m[3] === 'parameters') {
    const p = (op.parameters as Node[]).map(deref).find((x) => x.name === m[4])!;
    return deref(p.schema as Node);
  }
  const body = deref((((op.requestBody as Node).content as Node)['application/json'] as Node).schema as Node);
  return deref((body.properties as Node)[m[4]!] as Node);
}

describe('limits of workspace D = OpenAPI (F057-AC-21)', () => {
  it.each(Object.entries(LIMITS))('%s', (_name, limit) => {
    const s = schemaAt(limit.source);
    const variants = Array.isArray(s.oneOf) ? (s.oneOf as Node[]).map(deref) : [s];
    const schema = variants.find((v) => v.type !== 'null') ?? s;
    for (const k of ['minLength', 'maxLength', 'pattern', 'minimum', 'maximum', 'maxItems'] as const) {
      if (k in limit) expect(schema[k], `${limit.source} ${k}`).toEqual((limit as Record<string, unknown>)[k]);
    }
  });

  it('page size within the Limit parameter', () => {
    expect(PAGE_SIZE).toBeLessThanOrEqual(LIMITS.pageSize.maximum);
  });

  it('CONFIG_DEFAULTS inactive_student_cleanup_low_days_warning', () => {
    const doc = fs.readFileSync(path.join(REPO, 'docs/00-overview/CONFIG_DEFAULTS.md'), 'utf8');
    const row = doc.split('\n').find((l) => l.startsWith('| `inactive_student_cleanup_low_days_warning`'))!;
    expect(row).toContain(`< ${CLEANUP_LOW_DAYS_WARNING}`);
  });

  it('F059: CONFIG_DEFAULTS principal_cache_ttl and audit_query_max_range_days', () => {
    const doc = fs.readFileSync(path.join(REPO, 'docs/00-overview/CONFIG_DEFAULTS.md'), 'utf8');
    const row = (key: string) => doc.split('\n').find((l) => l.startsWith(`| \`${key}\``))!;
    expect(row('principal_cache_ttl')).toContain(`| ${PRINCIPAL_CACHE_TTL_SECONDS} giây`);
    expect(row('audit_query_max_range_days')).toContain(`| ${AUDIT_MAX_RANGE_DAYS} mỗi lần`);
  });
});

describe('resource types (F057-AC-08, AGENTS R22)', () => {
  const enumOf = ((spec.components as Node).schemas as Node).ResourceType as { enum: string[] };

  it('every listed type is a ResourceType; the trash lists them all', () => {
    for (const x of [...CLONABLE_TYPES, ...ASSIGNABLE_TYPES, ...TRASH_TYPES]) expect(enumOf.enum).toContain(x);
    // F145 Clarifications 2026-12-06: boss joined the enum for the assignments only; the trash type list is unchanged.
    expect([...TRASH_TYPES].sort()).toEqual(enumOf.enum.filter((x) => x !== 'boss').sort());
  });

  // F147-AC-07 (replaces the set of F146-AC-01; AGENTS R33): the "Gán cho tenant" picker is derived from the contract
  // enum like platformadmin.Assignable of module identity (TestAssignableMatchesResourceTypeEnum) — every ResourceType
  // except the four owned by module identity (not platform data) and `assignment` (a school assignment is tenant data,
  // ADR-0029 §1, F147), in enum order, no duplicate. Fails as soon as the enum gains a type the portal does not offer.
  const NOT_ASSIGNABLE = ['school_settings', 'tenant_settings', 'user', 'student', 'assignment'];
  it('F147-AC-07: ASSIGNABLE_TYPES = ResourceType minus the identity types and assignment, in enum order', () => {
    expect([...ASSIGNABLE_TYPES]).toEqual(enumOf.enum.filter((x) => !NOT_ASSIGNABLE.includes(x)));
    expect(ASSIGNABLE_TYPES as readonly string[]).not.toContain('assignment');
    expect(new Set(ASSIGNABLE_TYPES).size).toBe(ASSIGNABLE_TYPES.length);
    for (const x of ['learning_material', 'activity', 'shop_item', 'event_template', 'sticker_pack']) expect(ASSIGNABLE_TYPES as readonly string[]).toContain(x);
  });

  // F147-AC-09 (AGENTS R34): the trash filter and the clone picker keep `assignment` (only "gán" changes).
  it('F147-AC-09: assignment stays in the trash and clone types', () => {
    expect(TRASH_TYPES as readonly string[]).toContain('assignment');
    expect(CLONABLE_TYPES as readonly string[]).toContain('assignment');
    expect(enumOf.enum).toContain('assignment');
  });

  it('F146-AC-01: every assignable type has a vi and en label', () => {
    for (const x of ASSIGNABLE_TYPES) {
      expect((vi.resourceType as Record<string, string>)[x], `vi ${x}`).toBeTruthy();
      expect((en.resourceType as Record<string, string>)[x], `en ${x}`).toBeTruthy();
    }
  });

  // F146-AC-07 (AGENTS R34): F146 changed neither the trash filter (enum minus boss, asserted above) nor the clone list;
  // F045 T067 (activity) + learning_material: the wizard offers exactly the backend allowlist, in its order.
  it('clone types = cloneAllowlist of module identity (platformadmin/routing.go)', () => {
    const go = fs.readFileSync(path.join(REPO, 'src/backend/modules/identity/internal/domain/platformadmin/routing.go'), 'utf8');
    const block = /var cloneAllowlist = \[\]string\{([\s\S]*?)\}\r?\n/.exec(go)![1]!;
    const allow = [...block.replace(/\/\/.*$/gm, '').matchAll(/"([a-z_]+)"/g)].map((m) => m[1]);
    expect([...CLONABLE_TYPES]).toEqual(allow);
    expect(CLONABLE_TYPES).toEqual(expect.arrayContaining(['activity', 'learning_material']));
  });

  it('every clone type has a vi and en label; challenge_template stays assignable but is not offered (F045 T065)', () => {
    expect(CLONABLE_TYPES as readonly string[]).not.toContain('challenge_template');
    expect(ASSIGNABLE_TYPES as readonly string[]).toContain('challenge_template');
    for (const x of CLONABLE_TYPES) {
      expect((vi.resourceType as Record<string, string>)[x], `vi ${x}`).toBeTruthy();
      expect((en.resourceType as Record<string, string>)[x], `en ${x}`).toBeTruthy();
    }
  });

  it('the clone wizard offers no student data type', () => {
    for (const x of ['user', 'student', 'enrollment', 'attempt', 'result', 'chat', 'mastery', 'xp']) expect(CLONABLE_TYPES as readonly string[]).not.toContain(x);
  });
});

describe('translations of workspace D (T003)', () => {
  const keys = (o: unknown, p = ''): string[] =>
    o && typeof o === 'object' ? Object.entries(o as Node).flatMap(([k, v]) => keys(v, p ? `${p}.${k}` : k)) : [p];
  const value = (o: unknown, k: string) => k.split('.').reduce<unknown>((n, s) => (n as Node)?.[s], o);

  it('vi and en have the same keys, none empty', () => {
    expect(keys(en).sort()).toEqual(keys(vi).sort());
    for (const k of keys(vi)) {
      expect(String(value(vi, k)).trim(), `vi ${k}`).not.toBe('');
      expect(String(value(en, k)).trim(), `en ${k}`).not.toBe('');
    }
  });

  it('keys sit directly under `platform.*` (no nested `platform` root)', () => {
    expect('platform' in vi).toBe(false);
    expect('platform' in en).toBe(false);
  });

  it('every resource type has a label', () => {
    for (const x of TRASH_TYPES) expect(value(vi, `resourceType.${x}`), x).toBeTruthy();
  });
});
