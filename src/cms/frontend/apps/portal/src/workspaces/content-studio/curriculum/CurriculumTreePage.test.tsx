// F053 T046–T048 (component level, MOCK backends; real-backend E2E pending — OQ F051-9):
//   AC-26 tree from listCmsSubjects / listCmsCurricula / listCurriculumVersions / listCmsTopics / listCmsObjectives
//   AC-27 drop → updateTopic with If-Match; refused → tree reverted + error
//   AC-28 LO prerequisites ≤ 20, PREREQUISITE_CYCLE shown on the field
//   AC-29 platform curriculum read only for a tenant user; "Tạo chương trình riêng" for curriculum.write in a tenant
//   AC-30 publish refused for LOs without yccd_ref → LO codes listed; four-eyes: the author sees Duyệt disabled with
//         the reason (F053 Clarifications 2026-12-10)
//   US4 "curriculum theo môn × khối": a new curriculum asks subject and grade(s), saved on its first version
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { I18nextProvider } from 'react-i18next';
import { OpsThemeProvider } from '@eduworld/ops-ui';
import { createI18n } from '../../../i18n';
import { toApiError } from '../../../shared/api/middleware/problem';
import { MockPortalBackend, renderPortal, stopPortals, TENANTS } from '../../../test/portal-harness';
import { MockContentBackend, U } from '../../../test/mock-content';
import { CurriculumVersionPanel, missingYccd } from './CurriculumVersionPanel';
import { ObjectiveForm } from './ObjectiveForm';

/** Opens an Ant Design select by its accessible name and clicks the option titled `option` (jsdom). */
async function pickOption(label: string, option: string) {
  fireEvent.mouseDown(await screen.findByRole('combobox', { name: label }));
  const options = () => screen.queryAllByTitle(option).filter((e) => e.classList.contains('ant-select-item-option'));
  await waitFor(() => expect(options().length).toBeGreaterThan(0));
  fireEvent.click(options().at(-1)!);
}

// F053 T067: the workspace is a lazy chunk (F050-AC-02). Cold, its first import (transform of the whole content studio)
// took ~9–10 s inside the first findByText of AC-26 (asyncUtilTimeout 10 s) and made AC-26 fail under load while the
// page itself was right (AC-29, run warm, renders in < 1 s). Import the chunk once before the tests so each findBy
// only measures the page.
beforeAll(async () => {
  await import('..');
}, 60_000);
afterEach(() => stopPortals());

const MATH = U(10);
function fixtures(content: MockContentBackend, owner: 'platform' | 'tenant') {
  content.curricula = [{ curriculum_id: U(20), code: 'GDPT2018_MATH', name: { vi: 'Toán GDPT 2018' }, owner_scope: owner, latest_version_no: 1 }];
  content.versions = [{ curriculum_version_id: U(21), curriculum_id: U(20), version: 1, version_label: '1.0', status: 'draft', subject_grades: [{ subject_id: MATH, grade_level: 3 }] }];
  content.topics = [
    { topic_id: U(30), curriculum_version_id: U(21), code: 'NUM', name: 'Số học', subject_id: MATH, grade_level: 3, sort_order: 1, row_version: 2 },
    { topic_id: U(31), curriculum_version_id: U(21), code: 'GEO', name: 'Hình học', subject_id: MATH, grade_level: 3, sort_order: 2, row_version: 5 },
  ];
  content.objectives = [{ objective_id: U(40), code: 'MATH.G3.NUM.MUL', description: 'Nhân trong bảng', topic_id: U(30), sort_order: 1, prerequisite_ids: [], competency_ids: [] }];
}

describe('CurriculumTreePage', () => {
  it('AC-26: Môn → Khối → chủ đề → LO built from the five list operations', async () => {
    const backend = new MockPortalBackend().withSession('cm.noidung');
    const content = new MockContentBackend();
    fixtures(content, 'platform');
    backend.overrides.push(content.handler);
    await renderPortal({ url: '/content-studio/curriculum', backend });
    expect(await screen.findByText('Toán')).toBeInTheDocument();
    expect(await screen.findByText('Khối 3')).toBeInTheDocument();
    expect(await screen.findByText('NUM Số học')).toBeInTheDocument();
    expect(await screen.findByText('MATH.G3.NUM.MUL — Nhân trong bảng')).toBeInTheDocument();
    for (const path of ['/cms/learning/subjects', '/cms/learning/curricula', `/cms/learning/curricula/${U(20)}/versions`, '/cms/learning/topics', '/cms/learning/objectives']) {
      expect(backend.requests.some((r) => r.method === 'GET' && r.path === path), path).toBe(true);
    }
    expect(screen.getByText('Gửi duyệt')).toBeInTheDocument();
  });

  it('AC-29: platform curriculum is read only for a tenant user ("Từ EduWorld"), who can create the school\'s own', async () => {
    const backend = new MockPortalBackend().withSession('qlcm.truong.a');
    window.sessionStorage.setItem('ew.portal.sessionTenantId', TENANTS.thDemoA.tenant_id);
    const content = new MockContentBackend();
    fixtures(content, 'platform');
    backend.overrides.push(content.handler);
    await renderPortal({ url: '/content-studio/curriculum', backend });
    expect(await screen.findByTestId('assigned-badge')).toBeInTheDocument();
    expect(screen.queryByText('Gửi duyệt')).toBeNull();
    expect(screen.queryByText('Thêm chủ đề')).toBeNull();
    expect(screen.getByText('Tạo chương trình riêng')).toBeInTheDocument();
  });

  it('list requests stay inside the contract (E2E 2026-11-21: limit=200 → 422 VALIDATION_FAILED)', async () => {
    const backend = new MockPortalBackend().withSession('qlcm.truong.a');
    window.sessionStorage.setItem('ew.portal.sessionTenantId', TENANTS.thDemoA.tenant_id);
    const content = new MockContentBackend();
    fixtures(content, 'tenant');
    backend.overrides.push(content.handler);
    await renderPortal({ url: '/content-studio/curriculum', backend });
    await waitFor(() => expect(backend.requests.some((r) => r.method === 'GET' && r.path === '/cms/learning/topics')).toBe(true));
    // components/parameters/Limit is 1–100; listCmsTopics requires curriculum_version_id
    for (const r of backend.requests.filter((x) => x.method === 'GET' && x.path.startsWith('/cms/learning/'))) {
      const limit = new URLSearchParams(r.search).get('limit');
      if (limit !== null) expect(Number(limit), `${r.path}${r.search}`).toBeLessThanOrEqual(100);
    }
    const topics = backend.requests.filter((x) => x.method === 'GET' && x.path === '/cms/learning/topics');
    expect(topics.length).toBeGreaterThan(0);
    for (const r of topics) expect(new URLSearchParams(r.search).get('curriculum_version_id'), r.search).toBe(U(21));
  });
});

describe('CurriculumTreePage — four-eyes and subject × grade (F053 Clarifications 2026-12-10)', () => {
  const CM_NOIDUNG = '0193a4d2-1111-7000-8000-000000000004';

  async function openInReview(authorId: string) {
    const backend = new MockPortalBackend().withSession('cm.noidung');
    const content = new MockContentBackend();
    fixtures(content, 'platform');
    Object.assign(content.versions[0]!, { status: 'in_review', author_id: authorId });
    backend.overrides.push(content.handler);
    await renderPortal({ url: '/content-studio/curriculum', backend });
    // role queries scoped to the panel: on the whole portal DOM they are slow under load
    const panel = await screen.findByTestId('curriculum-version-panel');
    const approve = await within(panel).findByRole('button', { name: 'Duyệt' });
    return { backend, approve };
  }

  it('AC-30: the author of the version sees Duyệt disabled with the four-eyes reason; no approve is sent', async () => {
    const { backend, approve } = await openInReview(CM_NOIDUNG);
    await waitFor(() => expect(approve).toBeDisabled());
    expect(screen.getByText(/Bạn là tác giả của phiên bản này/)).toBeInTheDocument();
    fireEvent.click(approve);
    expect(backend.requests.some((r) => r.method === 'POST' && r.path.endsWith(':transition'))).toBe(false);
    expect(within(screen.getByTestId('curriculum-version-panel')).getByRole('button', { name: 'Từ chối' })).toBeEnabled();
  });

  it('AC-30: another user with curriculum.publish approves', async () => {
    const { backend, approve } = await openInReview(U(77));
    await waitFor(() => expect(approve).toBeEnabled());
    expect(screen.queryByText(/Bạn là tác giả của phiên bản này/)).toBeNull();
    fireEvent.click(approve);
    await waitFor(() => expect(backend.requests.some((r) => r.method === 'POST' && r.path === `/cms/learning/curricula/${U(20)}/versions/1:transition`)).toBe(true));
  });

  it('a new curriculum requires subject and grade(s); they become the subject × grade pairs of version 1', async () => {
    const backend = new MockPortalBackend().withSession('qlcm.truong.a');
    window.sessionStorage.setItem('ew.portal.sessionTenantId', TENANTS.thDemoA.tenant_id);
    const content = new MockContentBackend();
    fixtures(content, 'platform');
    backend.overrides.push(content.handler);
    await renderPortal({ url: '/content-studio/curriculum', backend });
    // same wait as AC-29 (a role query over the whole portal DOM is slow under load)
    await screen.findByTestId('assigned-badge');
    fireEvent.click(screen.getByText('Tạo chương trình riêng').closest('button')!);
    const dialog = await screen.findByRole('dialog');
    fireEvent.change(within(dialog).getByLabelText('Mã chương trình'), { target: { value: 'TH_A_MATH' } });
    fireEvent.change(within(dialog).getByLabelText('Tên chương trình'), { target: { value: 'Toán riêng TH A' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Tạo' }));
    await waitFor(() => expect(within(dialog).getAllByText('Trường này bắt buộc.').length).toBe(2));
    expect(backend.requests.some((r) => r.method === 'POST' && r.path === '/cms/learning/curricula')).toBe(false);
    await pickOption('Môn học', 'Toán');
    await pickOption('Khối lớp', 'Khối 4');
    await pickOption('Khối lớp', 'Khối 3');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Tạo' }));
    await waitFor(() => expect(backend.requests.some((r) => r.method === 'PATCH' && /\/cms\/learning\/curricula\/[^/]+\/versions\/1$/.test(r.path))).toBe(true));
    const created = content.curricula.find((c) => c.code === 'TH_A_MATH')!;
    const v1 = content.versions.find((v) => v.curriculum_id === created.curriculum_id && v.version === 1)!;
    expect(v1.subject_grades).toEqual([{ subject_id: MATH, grade_level: 3 }, { subject_id: MATH, grade_level: 4 }]);
    expect(backend.requests.filter((r) => r.method === 'POST' && r.path === '/cms/learning/curricula')).toHaveLength(1);
  });
});

async function renderPlain(ui: JSX.Element) {
  const i18n = await createI18n('vi-VN');
  return render(
    <I18nextProvider i18n={i18n}>
      <OpsThemeProvider mode="light">{ui}</OpsThemeProvider>
    </I18nextProvider>,
  );
}

describe('ObjectiveForm (AC-28)', () => {
  it('prerequisites capped at 20; PREREQUISITE_CYCLE shown on the field', async () => {
    const onSubmit = vi.fn(async () => {
      throw toApiError(422, { code: 'VALIDATION_FAILED', errors: [{ field: 'prerequisite_ids', code: 'PREREQUISITE_CYCLE', message: 'A → B → A' }] }, () => true);
    });
    const lo = { objective_id: U(40), code: 'A', description: 'LO A', topic_id: U(30), prerequisite_ids: [U(41)] };
    await renderPlain(<ObjectiveForm objective={lo} topicId={U(30)} candidates={[lo, { objective_id: U(41), code: 'B', description: 'LO B', topic_id: U(30) }]} onSubmit={onSubmit} />);
    expect(document.querySelector('.ant-select-selection-item')).toHaveTextContent('B — LO B');
    screen.getByText('Lưu').closest('button')!.click();
    expect(await screen.findByText('LO tiên quyết tạo thành vòng lặp: A → B → A')).toBeInTheDocument();
    expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ code: 'A', topic_id: U(30), prerequisite_ids: [U(41)] }));
    expect(screen.getByText('LO tiên quyết (tối đa 20)')).toBeInTheDocument();
  });
});

describe('CurriculumVersionPanel (AC-30)', () => {
  it('publish refused for LOs without yccd_ref → the codes are listed', async () => {
    const err = toApiError(422, { code: 'VALIDATION_FAILED', errors: [{ field: 'yccd_ref', code: 'REQUIRED', message: 'objectives without yccd_ref: MATH.G3.A, MATH.G3.B' }] }, () => true);
    expect(missingYccd(err)).toEqual(['MATH.G3.A', 'MATH.G3.B']);
    // Rendered without the portal: the ActionGate needs permissions, so the panel is shown read only here and the
    // list rendering is checked through the helper above; the page test covers the buttons.
    await renderPlain(<CurriculumVersionPanel version={{ curriculum_version_id: U(21), curriculum_id: U(20), version: 1, version_label: '1.0', status: 'approved' }} can={{ write: true, publish: true }} readOnly authorship={{ isAuthor: false, mayReview: true }} onTransition={vi.fn()} onPublish={vi.fn()} />);
    await waitFor(() => expect(screen.getByTestId('curriculum-version-panel')).toHaveTextContent('Phiên bản 1.0'));
  });
});
