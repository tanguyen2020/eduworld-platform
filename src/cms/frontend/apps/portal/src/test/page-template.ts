// MOCK-side helpers (test only, AGENTS R17) of the F144 page template assertions: one PageHeader with exactly one h1
// (the menu label) and the page description (F144-AC-01), an empty state with N actions (F144-AC-07/08), a labelled
// filter toolbar (F144-AC-05). Shared by the PageTemplates tests of workspaces A, B, D, E.
import { screen, within } from '@testing-library/react';
import { expect } from 'vitest';
import { WORKSPACE_CATALOG, type WorkspaceKey } from '../generated/menu-catalog';
import vi from '../i18n/page-descriptions.vi.json';
import type { MockPortalBackend, RecordedRequest } from './mock-backend';
import catalogVi from '../i18n/catalog.vi.json';

export interface MenuCase {
  key: string;
  path: string;
  label: string;
  description: string;
}

/** Menus of a workspace with their path, Vietnamese label and page description. */
export function menuCases(workspace: WorkspaceKey): MenuCase[] {
  const ws = WORKSPACE_CATALOG.find((w) => w.key === workspace)!;
  const labels = (catalogVi.menu as Record<string, Record<string, string>>)[workspace]!;
  const descriptions = (vi.pageDescription as Record<string, Record<string, string>>)[workspace]!;
  return ws.menus.map((m) => {
    const short = m.key.split('.').pop()!;
    return { key: m.key, path: m.path, label: labels[short]!, description: descriptions[short]! };
  });
}

/** The page has one PageHeader whose only h1 is `title`, and the description when given. */
export async function expectPageHeader(title: string, description?: string): Promise<HTMLElement> {
  const header = await screen.findByTestId('page-header');
  const h1 = within(header).getAllByRole('heading', { level: 1 });
  expect(h1).toHaveLength(1);
  expect(h1[0]).toHaveTextContent(title);
  expect(screen.getAllByTestId('page-header')).toHaveLength(1);
  expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
  if (description) expect(within(header).getByTestId('page-description')).toHaveTextContent(description);
  return header;
}

/** The empty state shown for the list, holding `buttons` buttons. */
export async function expectEmptyState(title: RegExp | string, buttons: number): Promise<HTMLElement> {
  const empty = await screen.findByTestId('empty-state');
  expect(empty).toHaveTextContent(title);
  expect(within(empty).queryAllByRole('button')).toHaveLength(buttons);
  return empty;
}

/** MOCK (test only): a GET no other MOCK handler answers gets an empty cursor page instead of the 404 (empty lists). */
export function withEmptyLists(backend: MockPortalBackend): void {
  const route = (backend as unknown as { route(r: RecordedRequest): Response }).route.bind(backend);
  backend.overrides.push((r) => {
    if (r.method !== 'GET') return undefined;
    const res = route(r);
    if (res.status !== 404) return res;
    return new Response(JSON.stringify({ items: [], data: [], page: { has_more: false, next_cursor: null, limit: 20 } }), { status: 200, headers: { 'Content-Type': 'application/json' } });
  });
}
