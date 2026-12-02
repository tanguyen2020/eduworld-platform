// Types of the precompiled-validator scripts used by tests (scripts/validator-specs.mjs, scripts/gen-validators.mjs;
// SECURITY_ARCHITECTURE §13.3).
declare module '*/validator-specs.mjs' {
  export const QUESTION_DEFS: string[];
  export const ACTIVITY_SCHEMAS: Record<string, string>;
  export function validatorModules(): { file: string; options: Record<string, unknown>; formats: Record<string, RegExp | true>; schemas: object[]; exports: Record<string, object> }[];
}
declare module '*/gen-validators.mjs' {
  export function expected(): { name: string; content: string }[];
  export function esmRuntimeImports(code: string): string;
}
