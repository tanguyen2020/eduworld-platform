// IntegrityPage (F142 T044, F142-AC-28…AC-30, ADMIN_PORTAL §3.4 `menu.game_ops.integrity`): "Vi phạm thi đấu" of the Game
// Operations Console. Tab "Mục xem xét": the review queue (cursor pages "Tải thêm", filters status/mode, tenants of the
// topbar filter), a drawer with the server timeline and the signal summaries (never a raw answer, chat or a real name —
// the server returns none), "Đề xuất vô hiệu" and "Đóng không xử lý". Tab "Đề xuất vô hiệu": the voids, a drawer with the
// effects; approve/reject are hidden from the requester (four-eyes — the server refuses it anyway, 403). Every write is
// gated by `action.game_ops.integrity.void` and sends one Idempotency-Key per intent. Display only: module competition
// decides voidability, windows and four-eyes (AGENTS R1, R7, R20).
import { EmptyState, ListToolbar, PageHeader, SearchSelect } from '@eduworld/ops-ui';
import { Alert, App as AntApp, Button, Descriptions, Drawer, Flex, Form, Input, List, Modal, Space, Table, Tabs, Tag, Typography } from 'antd';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ActionGate } from '../../../permissions/ActionGate';
import { usePermissions } from '../../../permissions/usePermissions';
import { useTenantOptions } from '../../../shared/api/hooks/useTenantOptions';
import { useMe } from '../../../shared/api/hooks/useMe';
import { GameOpsError } from '../../../shared/errors/gameOpsErrors';
import { formatIct } from '../../../shared/release/ict';
import {
  NOTE_MAX,
  NOTE_MIN,
  useCreateVoid,
  useDecideVoid,
  useDismissReview,
  useReview,
  useReviewPages,
  useVoid,
  useVoidPages,
  type MatchMode,
  type MatchVoid,
  type ReviewStatus,
  type ReviewSummary,
  type VoidReason,
  type VoidStatus,
} from './api';

const REVIEW_STATUSES: ReviewStatus[] = ['open', 'void_requested', 'dismissed', 'voided'];
const VOID_STATUSES: VoidStatus[] = ['pending_approval', 'approved', 'rejected'];
const MODES: MatchMode[] = ['battle_1v1', 'team_battle', 'timed_quiz', 'coop_challenge', 'tournament'] as MatchMode[];
const REASONS: VoidReason[] = ['answer_timing', 'account_sharing', 'win_trading', 'tampered_client', 'other'];
const VOID_ACTION = 'action.game_ops.integrity.void';

const shortId = (id: string) => id.slice(-8);
const noteOk = (s: string) => s.trim().length >= NOTE_MIN && s.length <= NOTE_MAX;

/**
 * Names of the tenants (id → name) from listTenants — the list the topbar tenant filter already loads (every page,
 * cached): the Tenant column shows the name, never the id.
 */
function useTenantNames(): ReadonlyMap<string, string> {
  const { crossTenant } = usePermissions();
  const tenants = useTenantOptions('', crossTenant);
  return useMemo(() => new Map((tenants.data ?? []).map((x) => [x.tenant_id, x.name])), [tenants.data]);
}

/** Tenant cell: the tenant name, or a plain short label while the list loads or when the tenant is not in it. */
function TenantCell({ tenantId, names }: { tenantId: string; names: ReadonlyMap<string, string> }) {
  const { t } = useTranslation();
  return <Typography.Text style={{ whiteSpace: 'nowrap' }}>{names.get(tenantId) ?? t('gameOps.integrity.tenantShort', { id: shortId(tenantId) })}</Typography.Text>;
}

/** Note field with the 10–1000 counter of the contract (the server validates again). */
function NoteField({ label, value, onChange }: { label: string; value: string; onChange: (v: string) => void }) {
  const { t } = useTranslation();
  return (
    <Form.Item label={label} required help={t('gameOps.integrity.form.counter', { count: value.length, max: NOTE_MAX, min: NOTE_MIN })}>
      <Input.TextArea aria-label={label} rows={4} maxLength={NOTE_MAX} value={value} onChange={(e) => onChange(e.target.value)} />
    </Form.Item>
  );
}

function ReviewDrawer({ row, onClose }: { row: ReviewSummary; onClose: () => void }) {
  const { t } = useTranslation();
  const detail = useReview(row.tenant_id, row.review_id);
  const dismiss = useDismissReview();
  const propose = useCreateVoid();
  const [dialog, setDialog] = useState<'dismiss' | 'propose' | null>(null);
  const [note, setNote] = useState('');
  const [reason, setReason] = useState<VoidReason>('answer_timing');
  const d = detail.data;
  const open = d?.status === 'open' || d?.status === 'void_requested';
  const close = () => {
    setDialog(null);
    setNote('');
  };
  return (
    <Drawer open width={720} title={t('gameOps.integrity.detail.title')} onClose={onClose} data-testid="integrity-review-drawer">
      {detail.error ? <GameOpsError error={detail.error} /> : null}
      {d ? (
        <Flex vertical gap="middle">
          <Descriptions size="small" column={1} bordered>
            <Descriptions.Item label={t('gameOps.integrity.col.status')}>{t(`gameOps.integrity.reviewStatus.${d.status}`)}</Descriptions.Item>
            <Descriptions.Item label={t('gameOps.integrity.col.mode')}>{t(`gameOps.integrity.mode.${d.mode}`)}</Descriptions.Item>
            <Descriptions.Item label={t('gameOps.integrity.col.endedAt')}>{formatIct(d.match_ended_at)}</Descriptions.Item>
            <Descriptions.Item label={t('gameOps.integrity.col.voidableUntil')}>
              {d.voidable_until ? formatIct(d.voidable_until) : t('gameOps.integrity.expired')}
            </Descriptions.Item>
            <Descriptions.Item label={t('gameOps.integrity.col.score')}>{d.score_total}</Descriptions.Item>
          </Descriptions>
          <Typography.Title level={3}>{t('gameOps.integrity.detail.participants')}</Typography.Title>
          <Space wrap>
            {d.participants.map((p) => (
              <Tag key={p.student_id}>{p.nickname || t('gameOps.integrity.void.studentShort', { id: shortId(p.student_id) })}</Tag>
            ))}
          </Space>
          <Typography.Title level={3}>{t('gameOps.integrity.detail.timeline')}</Typography.Title>
          {d.timeline.length === 0 ? (
            <Typography.Text type="secondary">{t('gameOps.integrity.detail.noTimeline')}</Typography.Text>
          ) : (
            <List
              size="small"
              data-testid="integrity-timeline"
              dataSource={d.timeline}
              renderItem={(q) => (
                <List.Item>
                  <Flex vertical>
                    <Typography.Text strong>
                      {t('gameOps.integrity.detail.question', { no: q.question_no })} · {t('gameOps.integrity.detail.shownAt', { at: formatIct(q.shown_at ?? undefined) })}
                    </Typography.Text>
                    {q.answers.map((a) => {
                      const who = d.participants.find((p) => p.student_id === a.student_id);
                      return (
                        <Typography.Text key={a.student_id}>
                          {who?.nickname || t('gameOps.integrity.void.studentShort', { id: shortId(a.student_id) })}: {a.correct ? t('gameOps.integrity.detail.correct') : t('gameOps.integrity.detail.wrong')} ·{' '}
                          {t('gameOps.integrity.detail.latency', { ms: a.latency_ms })}
                        </Typography.Text>
                      );
                    })}
                  </Flex>
                </List.Item>
              )}
            />
          )}
          <Typography.Title level={3}>{t('gameOps.integrity.detail.signals')}</Typography.Title>
          <List
            size="small"
            dataSource={d.signals}
            renderItem={(s) => (
              <List.Item>
                <Typography.Text code>{s.signal_type}</Typography.Text> {s.evidence_summary ?? ''}
              </List.Item>
            )}
          />
          {d.resolution ? (
            <Alert type="info" showIcon message={t('gameOps.integrity.detail.resolution')} description={d.resolution.note} />
          ) : null}
          {open ? (
            <ActionGate actionKey={VOID_ACTION}>
              <Space>
                {d.status === 'open' ? (
                  <Button type="primary" danger onClick={() => setDialog('propose')}>
                    {t('gameOps.integrity.action.proposeVoid')}
                  </Button>
                ) : null}
                <Button onClick={() => setDialog('dismiss')}>{t('gameOps.integrity.action.dismiss')}</Button>
              </Space>
            </ActionGate>
          ) : null}
        </Flex>
      ) : null}
      <Modal
        open={dialog === 'propose'}
        title={t('gameOps.integrity.form.proposeTitle')}
        okText={t('gameOps.integrity.action.submit')}
        okButtonProps={{ disabled: !noteOk(note), loading: propose.isPending }}
        onCancel={close}
        onOk={() =>
          d &&
          propose.mutate(
            { tenantId: d.tenant_id, matchId: d.match_id, reviewId: d.review_id, reasonCode: reason, reasonNote: note },
            { onSuccess: () => { close(); onClose(); } },
          )
        }
      >
        <Form layout="vertical">
          <Form.Item label={t('gameOps.integrity.form.reasonCode')} required>
            <SearchSelect
              aria-label={t('gameOps.integrity.form.reasonCode')}
              value={reason}
              onChange={(v) => setReason(v)}
              options={REASONS.map((r) => ({ value: r, label: t(`gameOps.integrity.reason.${r}`) }))}
            />
          </Form.Item>
          <NoteField label={t('gameOps.integrity.form.reasonNote')} value={note} onChange={setNote} />
        </Form>
        {propose.error ? <GameOpsError error={propose.error} /> : null}
      </Modal>
      <Modal
        open={dialog === 'dismiss'}
        title={t('gameOps.integrity.form.dismissTitle')}
        okText={t('gameOps.integrity.action.submit')}
        okButtonProps={{ disabled: !noteOk(note), loading: dismiss.isPending }}
        onCancel={close}
        onOk={() => d && dismiss.mutate({ tenantId: d.tenant_id, reviewId: d.review_id, note }, { onSuccess: close })}
      >
        <Form layout="vertical">
          <NoteField label={t('gameOps.integrity.form.note')} value={note} onChange={setNote} />
        </Form>
        {dismiss.error ? <GameOpsError error={dismiss.error} /> : null}
      </Modal>
    </Drawer>
  );
}

function VoidDrawer({ row, onClose }: { row: MatchVoid; onClose: () => void }) {
  const { t } = useTranslation();
  const { modal } = AntApp.useApp();
  // requested_by is the EduWorld user_id (getMe), not the token sub: the four-eyes hint compares the same ids.
  const me = useMe();
  const detail = useVoid(row.tenant_id, row.void_id);
  const decide = useDecideVoid();
  const [rejecting, setRejecting] = useState(false);
  const [note, setNote] = useState('');
  const v = detail.data ?? row;
  const myId = me.data?.user_id ?? null;
  const own = myId !== null && v.requested_by === myId;
  // No approve/reject flash for the requester while getMe loads; a getMe failure still shows them (the backend refuses 403).
  const meKnown = me.data !== undefined || me.isError;
  const eff = v.effects ?? null;
  return (
    <Drawer open width={720} title={t('gameOps.integrity.void.title')} onClose={onClose} data-testid="integrity-void-drawer">
      {detail.error ? <GameOpsError error={detail.error} /> : null}
      <Flex vertical gap="middle">
        <Descriptions size="small" column={1} bordered>
          <Descriptions.Item label={t('gameOps.integrity.col.status')}>{t(`gameOps.integrity.voidStatus.${v.status}`)}</Descriptions.Item>
          <Descriptions.Item label={t('gameOps.integrity.col.reason')}>{t(`gameOps.integrity.reason.${v.reason_code}`)}</Descriptions.Item>
          <Descriptions.Item label={t('gameOps.integrity.form.reasonNote')}>{v.reason_note}</Descriptions.Item>
          <Descriptions.Item label={t('gameOps.integrity.col.requestedAt')}>{formatIct(v.requested_at)}</Descriptions.Item>
        </Descriptions>
        <Typography.Title level={3}>{t('gameOps.integrity.void.effects')}</Typography.Title>
        {eff ? (
          <Flex vertical gap="small" data-testid="integrity-void-effects">
            <Typography.Text>{t('gameOps.integrity.void.points', { count: eff.points_entries })}</Typography.Text>
            <Typography.Text>
              {t('gameOps.integrity.void.bracket')}: {eff.bracket_annotated ? t('gameOps.integrity.yes') : t('gameOps.integrity.no')}
            </Typography.Text>
            <Typography.Text>
              {t('gameOps.integrity.void.event')}: {eff.event_published ? t('gameOps.integrity.yes') : t('gameOps.integrity.no')}
            </Typography.Text>
            <Typography.Text>
              {t('gameOps.integrity.void.game')}:{' '}
              {eff.game_compensation ? t(`gameOps.integrity.void.gameStatus.${eff.game_compensation.status}`) : t('gameOps.integrity.void.gameStatus.pending')}
            </Typography.Text>
            <Table
              size="small"
              rowKey={(r) => `${r.student_id}:${r.mode}:${r.subject_id}`}
              pagination={false}
              dataSource={eff.rating_recomputes}
              columns={[
                {
                  key: 'student',
                  title: t('gameOps.integrity.void.recompute'),
                  // the in-game nickname of the server (never a real name, R16); a short label when the student has none
                  render: (_, r) => r.nickname || t('gameOps.integrity.void.studentShort', { id: shortId(r.student_id) }),
                },
                { key: 'status', title: t('gameOps.integrity.col.status'), render: (_, r) => t(`gameOps.integrity.void.recomputeStatus.${r.status}`) },
              ]}
            />
          </Flex>
        ) : (
          <Typography.Text type="secondary">{t('gameOps.integrity.void.none')}</Typography.Text>
        )}
        {v.status === 'pending_approval' && meKnown ? (
          own ? (
            <Alert type="info" showIcon message={t('gameOps.integrity.own')} data-testid="integrity-own-request" />
          ) : (
            <ActionGate actionKey={VOID_ACTION}>
              <Space>
                <Button
                  type="primary"
                  danger
                  loading={decide.isPending}
                  onClick={() =>
                    modal.confirm({
                      title: t('gameOps.integrity.action.approve'),
                      content: t('gameOps.integrity.form.approveConfirm'),
                      okText: t('gameOps.integrity.action.approve'),
                      onOk: () => decide.mutateAsync({ tenantId: v.tenant_id, voidId: v.void_id, decision: 'approve' }),
                    })
                  }
                >
                  {t('gameOps.integrity.action.approve')}
                </Button>
                <Button onClick={() => setRejecting(true)}>{t('gameOps.integrity.action.reject')}</Button>
              </Space>
            </ActionGate>
          )
        ) : null}
        {decide.error ? <GameOpsError error={decide.error} /> : null}
      </Flex>
      <Modal
        open={rejecting}
        title={t('gameOps.integrity.form.rejectTitle')}
        okText={t('gameOps.integrity.action.submit')}
        okButtonProps={{ disabled: !noteOk(note), loading: decide.isPending }}
        onCancel={() => setRejecting(false)}
        onOk={() =>
          decide.mutate({ tenantId: v.tenant_id, voidId: v.void_id, decision: 'reject', note }, { onSuccess: () => { setRejecting(false); setNote(''); } })
        }
      >
        <Form layout="vertical">
          <NoteField label={t('gameOps.integrity.form.note')} value={note} onChange={setNote} />
        </Form>
      </Modal>
    </Drawer>
  );
}

function ReviewsTab() {
  const { t } = useTranslation();
  const [status, setStatus] = useState<ReviewStatus | undefined>('open');
  const [mode, setMode] = useState<MatchMode | undefined>();
  const [selected, setSelected] = useState<ReviewSummary | null>(null);
  const q = useReviewPages({ status, mode });
  const names = useTenantNames();
  return (
    <Flex vertical gap="middle">
      <ListToolbar label={t('gameOps.integrity.toolbar')}>
        <SearchSelect
          allowClear
          aria-label={t('gameOps.integrity.filter.status')}
          placeholder={t('gameOps.integrity.filter.status')}
          style={{ minWidth: 200 }}
          value={status}
          onChange={(v) => setStatus(v)}
          options={REVIEW_STATUSES.map((s) => ({ value: s, label: t(`gameOps.integrity.reviewStatus.${s}`) }))}
        />
        <SearchSelect
          allowClear
          aria-label={t('gameOps.integrity.filter.mode')}
          placeholder={t('gameOps.integrity.filter.mode')}
          style={{ minWidth: 200 }}
          value={mode}
          onChange={(v) => setMode(v)}
          options={MODES.map((m) => ({ value: m, label: t(`gameOps.integrity.mode.${m}`) }))}
        />
      </ListToolbar>
      {q.error ? (
        <GameOpsError error={q.error} />
      ) : (
        <Table<ReviewSummary>
          rowKey="review_id"
          data-testid="integrity-reviews"
          locale={{ emptyText: <EmptyState compact title={t('gameOps.integrity.emptyReviews')} description={t('gameOps.integrity.emptyReviewsHint')} /> }}
          loading={q.isPending}
          pagination={false}
          dataSource={q.rows}
          scroll={{ x: true }}
          columns={[
            { key: 'ended', title: t('gameOps.integrity.col.endedAt'), render: (_, r) => formatIct(r.match_ended_at) },
            { key: 'tenant', title: t('gameOps.integrity.col.tenant'), render: (_, r) => <TenantCell tenantId={r.tenant_id} names={names} /> },
            { key: 'mode', title: t('gameOps.integrity.col.mode'), render: (_, r) => t(`gameOps.integrity.mode.${r.mode}`) },
            { key: 'status', title: t('gameOps.integrity.col.status'), render: (_, r) => t(`gameOps.integrity.reviewStatus.${r.status}`) },
            { key: 'signals', title: t('gameOps.integrity.col.signals'), render: (_, r) => r.signal_counts.reduce((n, c) => n + c.count, 0) },
            { key: 'score', title: t('gameOps.integrity.col.score'), render: (_, r) => r.score_total },
            {
              key: 'until',
              title: t('gameOps.integrity.col.voidableUntil'),
              render: (_, r) => (r.voidable_until ? formatIct(r.voidable_until) : t('gameOps.integrity.expired')),
            },
            {
              key: 'open',
              title: t('gameOps.common.actions'),
              render: (_, r) => (
                <Button size="small" onClick={() => setSelected(r)}>
                  {t('gameOps.integrity.col.open')}
                </Button>
              ),
            },
          ]}
          footer={
            q.hasNextPage
              ? () => (
                  <Button onClick={() => void q.fetchNextPage()} loading={q.isFetchingNextPage}>
                    {t('gameOps.common.loadMore')}
                  </Button>
                )
              : undefined
          }
        />
      )}
      {selected ? <ReviewDrawer row={selected} onClose={() => setSelected(null)} /> : null}
    </Flex>
  );
}

function VoidsTab() {
  const { t } = useTranslation();
  const [status, setStatus] = useState<VoidStatus | undefined>('pending_approval');
  const [selected, setSelected] = useState<MatchVoid | null>(null);
  const q = useVoidPages({ status });
  const names = useTenantNames();
  return (
    <Flex vertical gap="middle">
      <ListToolbar label={t('gameOps.integrity.toolbarVoids')}>
        <SearchSelect
          allowClear
          aria-label={t('gameOps.integrity.filter.status')}
          placeholder={t('gameOps.integrity.filter.status')}
          style={{ minWidth: 200, maxWidth: 320 }}
          value={status}
          onChange={(v) => setStatus(v)}
          options={VOID_STATUSES.map((s) => ({ value: s, label: t(`gameOps.integrity.voidStatus.${s}`) }))}
        />
      </ListToolbar>
      {q.error ? (
        <GameOpsError error={q.error} />
      ) : (
        <Table<MatchVoid>
          rowKey="void_id"
          data-testid="integrity-voids"
          locale={{ emptyText: <EmptyState compact title={t('gameOps.integrity.emptyVoids')} description={t('gameOps.integrity.emptyVoidsHint')} /> }}
          loading={q.isPending}
          pagination={false}
          dataSource={q.rows}
          scroll={{ x: true }}
          columns={[
            { key: 'requested', title: t('gameOps.integrity.col.requestedAt'), render: (_, v) => formatIct(v.requested_at), onHeaderCell: () => ({ style: { whiteSpace: 'nowrap' } }), onCell: () => ({ style: { whiteSpace: 'nowrap' } }) },
            { key: 'tenant', title: t('gameOps.integrity.col.tenant'), render: (_, v) => <TenantCell tenantId={v.tenant_id} names={names} /> },
            { key: 'mode', title: t('gameOps.integrity.col.mode'), render: (_, v) => t(`gameOps.integrity.mode.${v.mode}`), onHeaderCell: () => ({ style: { whiteSpace: 'nowrap' } }), onCell: () => ({ style: { whiteSpace: 'nowrap' } }) },
            { key: 'reason', title: t('gameOps.integrity.col.reason'), render: (_, v) => t(`gameOps.integrity.reason.${v.reason_code}`) },
            { key: 'status', title: t('gameOps.integrity.col.status'), render: (_, v) => t(`gameOps.integrity.voidStatus.${v.status}`), onHeaderCell: () => ({ style: { whiteSpace: 'nowrap' } }), onCell: () => ({ style: { whiteSpace: 'nowrap' } }) },
            {
              key: 'open',
              title: t('gameOps.common.actions'),
              render: (_, v) => (
                <Button size="small" onClick={() => setSelected(v)}>
                  {t('gameOps.integrity.col.open')}
                </Button>
              ),
            },
          ]}
          footer={
            q.hasNextPage
              ? () => (
                  <Button onClick={() => void q.fetchNextPage()} loading={q.isFetchingNextPage}>
                    {t('gameOps.common.loadMore')}
                  </Button>
                )
              : undefined
          }
        />
      )}
      {selected ? <VoidDrawer row={selected} onClose={() => setSelected(null)} /> : null}
    </Flex>
  );
}

export function IntegrityPage({ title, description }: { title: string; description?: string }) {
  const { t } = useTranslation();
  return (
    <Flex vertical gap="middle" data-testid="integrity-page">
      <PageHeader title={title} description={description} />
      <Tabs
        items={[
          { key: 'reviews', label: t('gameOps.integrity.tabs.reviews'), children: <ReviewsTab /> },
          { key: 'voids', label: t('gameOps.integrity.tabs.voids'), children: <VoidsTab /> },
        ]}
      />
    </Flex>
  );
}
