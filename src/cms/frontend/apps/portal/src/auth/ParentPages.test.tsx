// F135 T020, T026 — F135-AC-13, AC-20 (TC-AUTH-104, TC-AUTH-105): public parent pages of the parent email links. The token
// is removed from the URL at once and kept in memory only; the confirmation is called once; a wrong/expired/used link
// shows one generic sentence; the reset page sends an Idempotency-Key and shows the new recovery code once.
// Backend = MOCK harness (TEST DOUBLE).
import { fireEvent, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { MockPortalBackend, problem, renderPortal, stopPortals } from '../test/portal-harness';
import { parentTokenStore, takeParentTokenFromUrl } from './ParentPages';

const TOKEN = 'parent-token-0123456789abcdef0123456789abcdef';

afterEach(() => {
  stopPortals();
  parentTokenStore.clear();
});

const reply = (status: number, body?: unknown) =>
  new Response(body === undefined ? null : JSON.stringify(body), { status, headers: body === undefined ? {} : { 'Content-Type': 'application/json' } });

describe('parent email confirmation /phu-huynh/xac-nhan (F135-AC-13)', () => {
  it('reads the token then removes it from the URL at once, memory only', () => {
    window.history.replaceState(null, '', `/phu-huynh/xac-nhan?token=${TOKEN}`);
    expect(takeParentTokenFromUrl()).toBe(TOKEN);
    expect(window.location.search).toBe('');
    expect(JSON.stringify({ ...window.localStorage, ...window.sessionStorage })).not.toContain(TOKEN);
    window.history.replaceState(null, '', '/');
  });

  it('valid link → confirmEmail once → "Cảm ơn phụ huynh đã xác nhận"', async () => {
    const backend = new MockPortalBackend();
    backend.overrides.push((r) => (r.path === '/auth/parent/email:confirm' ? reply(204) : undefined));
    parentTokenStore.set(TOKEN);
    await renderPortal({ url: '/phu-huynh/xac-nhan', backend });
    expect(await screen.findByText('Cảm ơn phụ huynh đã xác nhận')).toBeInTheDocument();
    const calls = backend.calls('POST', '/auth/parent/email:confirm');
    expect(calls).toHaveLength(1);
    expect(calls[0]!.body).toEqual({ token: TOKEN });
    expect(calls[0]!.headers.authorization).toBeUndefined();
    expect(calls[0]!.headers['x-tenant-id']).toBeUndefined();
    expect(parentTokenStore.get()).toBeNull();
  });

  it('while confirming: a named status (LoadingStatus), no aria-label on the Spin div', async () => {
    const backend = new MockPortalBackend();
    backend.overrides.push((r) => (r.path === '/auth/parent/email:confirm' ? new Promise<Response>(() => {}) : undefined));
    parentTokenStore.set(TOKEN);
    await renderPortal({ url: '/phu-huynh/xac-nhan', backend });
    const status = await screen.findByRole('status', { name: 'Đang xác nhận…' });
    expect(status).toHaveAttribute('aria-busy', 'true');
    expect(document.querySelector('.ant-spin[aria-label]')).toBeNull();
  });

  it('410 LINK_EXPIRED → one generic sentence', async () => {
    const backend = new MockPortalBackend();
    backend.overrides.push((r) => (r.path === '/auth/parent/email:confirm' ? problem(410, 'LINK_EXPIRED') : undefined));
    parentTokenStore.set(TOKEN);
    await renderPortal({ url: '/phu-huynh/xac-nhan', backend });
    expect(await screen.findByText('Link đã hết hạn hoặc đã được dùng')).toBeInTheDocument();
  });

  it('no token → the same generic sentence, no call', async () => {
    const { backend } = await renderPortal({ url: '/phu-huynh/xac-nhan' });
    expect(await screen.findByText('Link đã hết hạn hoặc đã được dùng')).toBeInTheDocument();
    expect(backend.calls('POST', '/auth/parent/email:confirm')).toHaveLength(0);
  });
});

describe('parent password reset /phu-huynh/dat-lai-mat-khau (F135-AC-20)', () => {
  const fill = (pw: string, confirm = pw) => {
    fireEvent.change(screen.getByLabelText('Mật khẩu mới'), { target: { value: pw } });
    fireEvent.change(screen.getByLabelText('Nhập lại mật khẩu mới'), { target: { value: confirm } });
  };

  it('new password → Idempotency-Key, new recovery code shown once', async () => {
    const backend = new MockPortalBackend();
    backend.overrides.push((r) =>
      r.path === '/auth/parent/password:reset' ? reply(200, { username: 'lan.choi', recovery_code: 'PQRS-TVWX-YZ23', recovery_code_redacted: false }) : undefined,
    );
    parentTokenStore.set(TOKEN);
    const { user } = await renderPortal({ url: '/phu-huynh/dat-lai-mat-khau', backend });
    await screen.findByLabelText('Mật khẩu mới');
    fill('Mat-khau-moi-2027');
    await user.click(screen.getByRole('button', { name: 'Đặt mật khẩu mới' }));
    expect(await screen.findByText('Đã đặt mật khẩu mới')).toBeInTheDocument();
    expect(screen.getByText('PQRS-TVWX-YZ23')).toBeInTheDocument();
    const call = backend.calls('POST', '/auth/parent/password:reset')[0]!;
    expect(call.body).toMatchObject({ token: TOKEN, new_password: 'Mat-khau-moi-2027' });
    expect(call.headers['idempotency-key']).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-7/);
    expect(JSON.stringify({ ...window.localStorage, ...window.sessionStorage })).not.toContain('PQRS-TVWX-YZ23');
    expect(parentTokenStore.get()).toBeNull();
  });

  it('mismatching confirmation is caught before calling the API', async () => {
    parentTokenStore.set(TOKEN);
    const { user, backend } = await renderPortal({ url: '/phu-huynh/dat-lai-mat-khau' });
    await screen.findByLabelText('Mật khẩu mới');
    fill('Mat-khau-moi-2027', 'Khac-2027');
    await user.click(screen.getByRole('button', { name: 'Đặt mật khẩu mới' }));
    expect(await screen.findByText('Hai mật khẩu chưa khớp.')).toBeInTheDocument();
    expect(backend.calls('POST', '/auth/parent/password:reset')).toHaveLength(0);
  });

  it('410 LINK_EXPIRED → generic sentence', async () => {
    const backend = new MockPortalBackend();
    backend.overrides.push((r) => (r.path === '/auth/parent/password:reset' ? problem(410, 'LINK_EXPIRED') : undefined));
    parentTokenStore.set(TOKEN);
    const { user } = await renderPortal({ url: '/phu-huynh/dat-lai-mat-khau', backend });
    await screen.findByLabelText('Mật khẩu mới');
    fill('Mat-khau-moi-2027');
    await user.click(screen.getByRole('button', { name: 'Đặt mật khẩu mới' }));
    await waitFor(() => expect(screen.getByText('Link đã hết hạn hoặc đã được dùng')).toBeInTheDocument());
  });
});
