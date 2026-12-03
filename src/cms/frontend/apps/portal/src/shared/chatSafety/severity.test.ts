// F122-AC-07, AC-16, AC-17 (T050 live run 2026-12-03): every category severity of the contract (`SensitiveSeverity`,
// `watch` included — seed category `context_watch`) has a label in both languages and is offered by the category form;
// the live run showed the raw key `chatSafety.termSeverity.watch` in the catalogue table.
import { describe, expect, it } from 'vitest';
import vi from '../../i18n/chat-safety.vi.json';
import en from '../../i18n/chat-safety.en.json';
import { locate } from '../../test/openapiLocate';
import { SENSITIVE_SEVERITIES } from './ui';

describe('sensitive category severities (SensitiveSeverity)', () => {
  const contract = locate('schemas/SensitiveSeverity').enum as string[];

  it('the portal offers exactly the severities of the contract', () => {
    expect([...SENSITIVE_SEVERITIES]).toEqual(contract);
  });

  for (const [lang, file] of [['vi', vi], ['en', en]] as const) {
    it(`every severity has a ${lang} label`, () => {
      const labels = (file as { chatSafety: { termSeverity: Record<string, string> } }).chatSafety.termSeverity;
      for (const s of contract) expect(labels[s], `${lang} chatSafety.termSeverity.${s}`).toBeTruthy();
    });
  }
});
