// F144 (review fix 2026-12-06) — F144-AC-07, F144-AC-10: an entity name put inside a sentence ("Chưa có {{type}} nào",
// "Tạo {{type}}", "Duyệt {{type}} v2") uses its in-sentence form: Vietnamese/English sentence case — lower-case first
// letter unless the name starts with an acronym (NPC, XP, GIF) — and, in English, the singular. Tab and column labels
// keep the capitalised form. Every entity of a label map has its in-sentence form in vi and en.
import { describe, expect, it } from 'vitest';
import csEn from './content-studio.en.json';
import csVi from './content-studio.vi.json';
import goEn from './game-ops.en.json';
import goVi from './game-ops.vi.json';
import { createI18n } from './index';

type Labels = Record<string, string>;

const MAPS: { name: string; vi: [Labels, Labels]; en: [Labels, Labels] }[] = [
  { name: 'gameOps.type', vi: [goVi.gameOps.type, goVi.gameOps.typeInline], en: [goEn.gameOps.type, goEn.gameOps.typeInline] },
  {
    name: 'content_studio.activity.types',
    vi: [csVi.content_studio.activity.types, csVi.content_studio.activity.typesInline],
    en: [csEn.content_studio.activity.types, csEn.content_studio.activity.typesInline],
  },
  {
    name: 'content_studio.contentType',
    vi: [csVi.content_studio.contentType, csVi.content_studio.contentTypeInline],
    en: [csEn.content_studio.contentType, csEn.content_studio.contentTypeInline],
  },
];

/** Sentence case inside a sentence: lower-case first letter, unless the first word is an acronym. */
const sentenceCase = (s: string) => {
  const first = s.split(/[\s-]/)[0]!;
  return /^[A-Z0-9]{2,}$/.test(first) || s[0] === s[0]!.toLowerCase();
};

describe('in-sentence entity names (F144-AC-07, AC-10)', () => {
  it.each(MAPS)('$name: every entity has an in-sentence form in vi and en, in sentence case', ({ vi, en }) => {
    for (const [labels, inline] of [vi, en]) {
      expect(Object.keys(inline).sort()).toEqual(Object.keys(labels).sort());
      for (const v of Object.values(inline)) expect(sentenceCase(v), v).toBe(true);
    }
  });

  it('game config lists: "Chưa có chương truyện nào", "Tạo chương truyện"; English singular', async () => {
    const i18n = await createI18n('vi-VN');
    const type = i18n.t('gameOps.typeInline.story-chapters');
    expect(i18n.t('gameOps.list.emptyTitle', { type })).toBe('Chưa có chương truyện nào');
    expect(i18n.t('gameOps.list.create', { type })).toBe('Tạo chương truyện');
    expect(i18n.t('gameOps.list.create', { type: i18n.t('gameOps.typeInline.npc-dialogues') })).toBe('Tạo hội thoại NPC');
    await i18n.changeLanguage('en-US');
    expect(i18n.t('gameOps.list.emptyTitle', { type: i18n.t('gameOps.typeInline.story-chapters') })).toBe('No story chapter yet');
    expect(i18n.t('gameOps.list.create', { type: i18n.t('gameOps.typeInline.quests') })).toBe('New quest');
  });
});
