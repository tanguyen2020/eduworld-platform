// ADR-0111: formula placeholders of served content (preview of module learning) — split in reading order, tables
// gathered from any depth, speech text where only words fit; unknown placeholders leave.
import { describe, expect, it } from 'vitest';
import { formulaTable, hasPlaceholder, speakPlaceholders, splitPlaceholders } from './servedMath';

const A = 'a'.repeat(64);
const B = 'b'.repeat(64);

describe('servedMath', () => {
  it('splits a text at its placeholders', () => {
    expect(hasPlaceholder(`Tính [[math:${A}]] nhé`)).toBe(true);
    expect(hasPlaceholder('Tính [[math:abc]] nhé')).toBe(false);
    expect(splitPlaceholders(`Tính [[math:${A}]] của 8.[[math-block:${B}]]`)).toEqual([
      { kind: 'text', value: 'Tính ' },
      { kind: 'formula', id: A, block: false },
      { kind: 'text', value: ' của 8.' },
      { kind: 'formula', id: B, block: true },
    ]);
  });

  it('gathers every math_assets table and reads formulas as words', () => {
    const t = formulaTable({ stem: { blocks: [], math_assets: [{ math_id: A, speech_text: 'ba phần tư' }] }, options: [{ content: { math_assets: [{ sha256: B, speech_text: 'x bình phương' }] } }] });
    expect(Object.keys(t).sort()).toEqual([A, B]);
    expect(speakPlaceholders(`Lấy [[math:${A}]] rồi [[math:${'c'.repeat(64)}]] xong`, t)).toBe('Lấy ba phần tư rồi xong');
    expect(speakPlaceholders('Không có công thức', t)).toBe('Không có công thức');
  });
});
