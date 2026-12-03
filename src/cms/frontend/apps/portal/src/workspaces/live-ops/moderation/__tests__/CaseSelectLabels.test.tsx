// The pickers of a moderation case (target student, message to hide, nickname reset target, school to notify) show the
// student NICKNAME (R16: never real name, school or grade), the message by sender nickname + time + excerpt, the school by
// a readable name — never a raw id. The names come from EVERY page of listModerationCaseMessages (owner rule
// 2026-11-22, ADMIN_PORTAL §1.6): the MOCK answers one message per cursor page (onePerPage), so a name on the 2nd page
// proves the walk. Backend = MOCK (test/chat-safety-mock.ts, test only, AGENTS R17).
import { configure, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { chatSafetyState, CS, renderSafety } from '../../../../test/chat-safety-mock';
import { onePerPage, stopPortals } from '../../../../test/portal-harness';

vi.setConfig({ testTimeout: 900_000 }); // whole-portal screens on a shared, throttled CPU
configure({ asyncUtilTimeout: 90_000 });

afterEach(() => stopPortals());

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const messagesPath = `/admin/moderation/cases/${CS.caseA}/messages`;

/** Titles of the open select popup (antd puts the option label in `title`). */
function optionTitles(): string[] {
  return [...document.querySelectorAll('.ant-select-dropdown:not(.ant-select-dropdown-hidden) .ant-select-item-option')].map((o) => o.getAttribute('title') ?? '');
}

async function open(user: { click: (e: Element) => Promise<void> }, scope: HTMLElement, label: string) {
  await user.click(within(scope).getByRole('combobox', { name: label }));
}

describe('Tên trong các ô chọn của case kiểm duyệt (R16, ADMIN_PORTAL §1.6)', () => {
  it('target student, message and nickname target: nicknames from every message page, no raw id', async () => {
    const state = chatSafetyState();
    state.cases[0]!.evidence_message_ids = [CS.msg1, CS.msg2];
    const { backend, user } = await renderSafety(`/live-ops/moderation-cases/${CS.caseA}`, { account: 'sm.antoan', state });
    backend.overrides.unshift(onePerPage(messagesPath, state.messages, 'data'));
    await screen.findByTestId(`evidence-${CS.msg1}`);
    const body = document.body;

    await open(user, body, 'Học sinh liên quan');
    await waitFor(() => expect(optionTitles()).toEqual(expect.arrayContaining(['MeoCon', 'CaVang'])));
    expect(optionTitles().some((x) => UUID.test(x) || x.includes(CS.studentA))).toBe(false);
    // CaVang only sent the 2nd message → on the 2nd cursor page
    expect(backend.calls('GET', messagesPath).some((r) => new URLSearchParams(r.search).get('cursor') === 'row1')).toBe(true);
    await user.click((await screen.findAllByTitle('MeoCon')).at(-1)!);

    await user.click(screen.getByRole('combobox', { name: 'Thao tác' }));
    await user.click((await screen.findAllByTitle('Ẩn tin')).at(-1)!);
    await open(user, body, 'Tin nhắn');
    await waitFor(() => expect(optionTitles().some((x) => x.startsWith('MeoCon · ') && x.endsWith('zqgoc ban dau'))).toBe(true));
    expect(optionTitles().some((x) => x.startsWith('CaVang · '))).toBe(true);
    expect(optionTitles().some((x) => x.includes(CS.msg1) || x.includes(CS.msg2))).toBe(false);

    const card = screen.getByTestId('case-nickname-action');
    await open(user, card, 'Học sinh cần đặt lại nickname');
    await waitFor(() => expect(optionTitles()).toEqual(expect.arrayContaining(['MeoCon', 'CaVang'])));
    expect(optionTitles().some((x) => UUID.test(x))).toBe(false);
  });

  it('school to notify: named by the nicknames of its students (every message page), never by id', async () => {
    const state = chatSafetyState();
    const { backend, user } = await renderSafety(`/live-ops/moderation-cases/${CS.caseA}`, { account: 'sm.antoan', state });
    backend.overrides.unshift(onePerPage(messagesPath, state.messages, 'data'));
    await screen.findByTestId(`evidence-${CS.msg1}`);
    await user.click(screen.getByRole('button', { name: 'Gửi thông báo trường' }));
    const drawer = await screen.findByRole('dialog', { name: 'Gửi thông báo nhà trường' });
    await open(user, drawer, 'Trường nhận thông báo');
    await waitFor(() => expect(optionTitles()).toEqual(['Trường 1 · học sinh CaVang', 'Trường 2 · học sinh MeoCon']));
    await user.click((await screen.findAllByTitle('Trường 1 · học sinh CaVang')).at(-1)!);
    expect(await within(drawer).findByRole('checkbox', { name: 'CaVang' })).toBeInTheDocument();
  });

  it('a nickname case without messages: the student is named by the reported nickname, the school by its tenant', async () => {
    const state = chatSafetyState();
    state.messages = [];
    Object.assign(state.cases[0]!, {
      school_ids: [CS.schoolA],
      subject_user_ids: [CS.studentA],
      target_type: 'user',
      evidence_message_ids: [],
      evidence: [{ evidence_id: '0193a4d2-d100-7000-8000-000000000001', reported_nickname: 'GauNau', created_at: new Date().toISOString() }],
    });
    const { user } = await renderSafety(`/live-ops/moderation-cases/${CS.caseA}`, { account: 'sm.antoan', state });
    await user.click(await screen.findByRole('button', { name: 'Gửi thông báo trường' }));
    const drawer = await screen.findByRole('dialog', { name: 'Gửi thông báo nhà trường' });
    await open(user, drawer, 'Trường nhận thông báo');
    await waitFor(() => expect(optionTitles()).toEqual(['TH Demo A']));
    await user.click((await screen.findAllByTitle('TH Demo A')).at(-1)!);
    expect(await within(drawer).findByRole('checkbox', { name: 'GauNau' })).toBeInTheDocument();
    expect(within(drawer).queryByRole('checkbox', { name: CS.studentA })).toBeNull();
  });
});
