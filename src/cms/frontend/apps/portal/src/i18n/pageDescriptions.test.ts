// F144 T003 — F144-AC-02: every menu of workspaces A, B, D, E in the catalog (ADR-0090) has a one-sentence page
// description in vi and en (a new menu without one fails here). F144-AC-10: the Vietnamese labels renamed after the
// GLOSSARY carry no English word any more; the English bundle and the keys stay. F144-AC-11: vi/en have the same keys.
import { describe, expect, it } from 'vitest';
import { WORKSPACE_CATALOG } from '../generated/menu-catalog';
import { createI18n } from './index';
import en from './page-descriptions.en.json';
import vi from './page-descriptions.vi.json';

const ROLLOUT = ['game_ops', 'content_studio', 'platform_admin', 'live_ops'] as const;

function keys(obj: unknown, prefix = ''): string[] {
  if (!obj || typeof obj !== 'object') return [prefix];
  return Object.entries(obj as Record<string, unknown>).flatMap(([k, v]) => keys(v, prefix ? `${prefix}.${k}` : k));
}

describe('page descriptions (F144-AC-02, AC-11)', () => {
  it('vi and en have the same keys', () => {
    expect(keys(en).sort()).toEqual(keys(vi).sort());
  });

  it('cover exactly the menus of workspaces A, B, D, E of the catalog, one non-empty sentence each', async () => {
    const expected = WORKSPACE_CATALOG.filter((w) => (ROLLOUT as readonly string[]).includes(w.key))
      .flatMap((w) => w.menus.map((m) => `pageDescription.${m.key.replace(/^menu\./, '')}`))
      .sort();
    expect(keys(vi).sort()).toEqual(expected);
    for (const locale of ['vi-VN', 'en-US'] as const) {
      const i18n = await createI18n(locale);
      for (const k of expected) {
        expect(i18n.exists(k), `${locale} ${k}`).toBe(true);
        const text = i18n.t(k);
        expect(text.trim().length, `${locale} ${k}`).toBeGreaterThan(10);
        expect(text.length, `${locale} ${k} is one short sentence`).toBeLessThanOrEqual(160);
      }
    }
  });
});

describe('labels renamed after the GLOSSARY (F144-AC-10)', () => {
  const RENAMED: Record<string, { vi: string; en: string }> = {
    'portal.menu.game_ops.dashboard': { vi: 'Tổng quan game', en: 'Game Dashboard' },
    'portal.menu.game_ops.challenges': { vi: 'Thử thách', en: 'Challenge Builder' },
    'portal.menu.game_ops.achievements': { vi: 'Thành tựu', en: 'Achievements' },
    'portal.menu.live_ops.live_dashboard': { vi: 'Giám sát trực tiếp', en: 'Live dashboard' },
    'portal.menu.live_ops.game_analytics': { vi: 'Phân tích game', en: 'Game Analytics' },
    'portal.menu.live_ops.sanctions': { vi: 'Biện pháp xử lý', en: 'Sanctions' },
    'portal.menu.live_ops.oncall': { vi: 'Lịch trực vận hành', en: 'On-call schedule' },
    'chatSafety.publish.button': { vi: 'Xuất bản', en: 'Publish' },
    'chatSafety.publish.title': { vi: 'Xuất bản danh mục', en: 'Publish the catalogue' },
    'chatSafety.sanctions.create': { vi: 'Áp biện pháp', en: 'Apply a sanction' },
    'gameOps.event.createTitle': { vi: 'Tạo sự kiện mới', en: 'Event Builder — new event' },
    'liveOps.analytics.panel.challenges': { vi: 'Thử thách & boss', en: 'Challenges & bosses' },
  };

  it('vi is Vietnamese (no English word left), en unchanged', async () => {
    const vi18n = await createI18n('vi-VN');
    const en18n = await createI18n('en-US');
    for (const [k, v] of Object.entries(RENAMED)) {
      expect(vi18n.t(k), k).toBe(v.vi);
      expect(en18n.t(k), k).toBe(v.en);
    }
    expect(vi18n.t('gameOps.preview.frameTitle', { version: 3 })).toBe('Xem trước Godot Web v3');
  });
});
