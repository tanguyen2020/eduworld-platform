// F143 T015 — F143-AC-08, F143-AC-10: `/content-studio` shows the workspace home with "Bắt đầu" steps from `limit=1`
// reads of the MOCK backend (AGENTS R17): a curriculum, a first question, a lesson, a first published question.
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MockPortalBackend, renderPortal, stopPortals } from '../../../test/portal-harness';

// whole-portal screens on a shared, throttled CPU (other agents run tests too), like liveops-mock.ts
configure({ asyncUtilTimeout: 60_000 });
vi.setConfig({ testTimeout: 600_000 });

afterEach(() => stopPortals());

const page = (rows: unknown[]) => new Response(JSON.stringify({ data: rows, page: { has_more: false, next_cursor: null, limit: 1 } }), { status: 200, headers: { 'Content-Type': 'application/json' } });

describe('workspace B home (F143-AC-08, F143-AC-10)', () => {
  it('steps: curriculum and question done, lesson and published question still to do', async () => {
    const backend = new MockPortalBackend().withSession('cm.noidung');
    backend.overrides.push((r) => {
      if (r.method !== 'GET') return undefined;
      const q = new URLSearchParams(r.search);
      if (r.path === '/cms/learning/curricula') return page([{ curriculum_id: 'c1' }]);
      if (r.path === '/cms/learning/questions') return page(q.get('status') === 'published' ? [] : [{ question_id: 'q1' }]);
      if (r.path === '/cms/learning/lessons') return page([]);
      return undefined;
    });
    const { router } = await renderPortal({ url: '/content-studio', backend });
    await screen.findByTestId('workspace-home');
    expect(router.state.location.pathname).toBe('/content-studio');
    const list = await screen.findByTestId('onboarding');
    await waitFor(() => expect(within(list).getByTestId('onboarding-progress')).toHaveTextContent('2/4 bước'));
    expect(within(list).getByTestId('onboarding-step-curriculum')).toHaveAttribute('data-status', 'done');
    expect(within(list).getByTestId('onboarding-step-question')).toHaveAttribute('data-status', 'done');
    expect(within(list).getByTestId('onboarding-step-lesson')).toHaveAttribute('data-status', 'todo');
    expect(within(list).getByTestId('onboarding-step-publish')).toHaveAttribute('data-status', 'todo');
    expect(backend.calls('GET', '/cms/learning/questions').map((c) => new URLSearchParams(c.search).get('limit'))).toEqual(['1', '1']);
  });
});
