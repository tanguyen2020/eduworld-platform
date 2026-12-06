// Formulas as module learning delivers them (ADR-0111, CONTENT_MODEL §9.1) — a student response or a server preview
// never carries LaTeX: a formula written in a text is a placeholder `[[math:<sha256>]]` (inline) /
// `[[math-block:<sha256>]]` (own line) at its place, and its MathAssetRef (`svg_url` + `speech_text`) comes in a
// `math_assets` table of the same response (the nearest rich content, the render payload, or the list next to a
// plain text). A math block carries `svg_url` + `speech_text` instead of `latex`. Pure.

/** MathAssetRef of a formula table (only the display keys). */
export interface ServedFormula {
  math_id?: string;
  sha256?: string;
  svg_url?: string;
  speech_text?: string;
}

/** math_id (= sha256 of the SVG) → formula. */
export type FormulaTable = Record<string, ServedFormula>;

export type PlaceholderSegment = { kind: 'text'; value: string } | { kind: 'formula'; id: string; block: boolean };

const PLACEHOLDER = /\[\[math(-block)?:([0-9a-f]{64})\]\]/g;

export function hasPlaceholder(text: string | null | undefined): boolean {
  return !!text && text.includes('[[math') && new RegExp(PLACEHOLDER.source).test(text);
}

/** Splits a text at its formula placeholders, in reading order. */
export function splitPlaceholders(text: string): PlaceholderSegment[] {
  const out: PlaceholderSegment[] = [];
  let last = 0;
  for (const m of text.matchAll(PLACEHOLDER)) {
    const start = m.index ?? 0;
    if (start > last) out.push({ kind: 'text', value: text.slice(last, start) });
    out.push({ kind: 'formula', id: m[2]!, block: m[1] !== undefined });
    last = start + m[0].length;
  }
  if (last < text.length) out.push({ kind: 'text', value: text.slice(last) });
  return out;
}

/** Adds every `math_assets` table found in value (a response, rich content, render payload…) to into. */
export function formulaTable(value: unknown, into: FormulaTable = {}): FormulaTable {
  if (Array.isArray(value)) {
    for (const v of value) if (v && typeof v === 'object') formulaTable(v, into);
    return into;
  }
  if (!value || typeof value !== 'object') return into;
  const o = value as Record<string, unknown>;
  if (Array.isArray(o.math_assets)) {
    for (const f of o.math_assets as ServedFormula[]) {
      const id = f?.math_id || f?.sha256;
      if (id) into[id] = f;
    }
  }
  for (const [k, v] of Object.entries(o)) if (k !== 'math_assets' && v && typeof v === 'object') formulaTable(v, into);
  return into;
}

/** The text with each formula read as its speech text (titles, labels); unknown formulas leave. */
export function speakPlaceholders(text: string, formulas: FormulaTable): string {
  if (!hasPlaceholder(text)) return text;
  return splitPlaceholders(text)
    .map((s) => (s.kind === 'text' ? s.value : ` ${formulas[s.id]?.speech_text ?? ''} `))
    .join('')
    .replace(/\s{2,}/g, ' ')
    .trim();
}
