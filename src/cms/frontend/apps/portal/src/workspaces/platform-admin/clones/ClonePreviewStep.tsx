// Wizard step 3 "Xem trước" (F057 T053, OQ F057-1, ADMIN_PORTAL §3.7, MULTITENANCY §10): previewTenantClone for the
// request of steps 1–2, shown as the list of conflicts to fix (with what to do) and the dependency tree (type, id, what
// the clone does with it). "Tiếp" is refused while the backend reports conflicts or a cut graph; `503 UNAVAILABLE` (the
// owning module has no preview yet) is said on screen and the clone may go on; any other error stops here.
// ClonePreviewView is presentational (Storybook); ClonePreviewStep wires the query.
import { LoadingStatus } from '@eduworld/ops-ui';
import { Alert, Button, Space, Table, Tag, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { ProblemMessage } from '../../../shell/ProblemMessage';
import { useClonePreview, type TenantCloneRequest } from '../api/clones';
import { LIMITS, PAGE_SIZE } from '../limits';
import { isPreviewUnavailable, summarizePreview, type PreviewAction, type PreviewRow, type PreviewSummary } from './clonePreview';

export type ClonePreviewState =
  | { kind: 'loading' }
  | { kind: 'unavailable' }
  | { kind: 'error'; error: unknown }
  | { kind: 'ready'; summary: PreviewSummary };

export interface ClonePreviewViewProps {
  state: ClonePreviewState;
  refreshing?: boolean;
  onBack: () => void;
  onNext: () => void;
  onRetry: () => void;
}

const ACTION_TAG: Record<PreviewAction, string> = { clone: 'processing', keep_reference: 'default', conflict: 'error' };

export function ClonePreviewView({ state, refreshing = false, onBack, onNext, onRetry }: ClonePreviewViewProps) {
  const { t } = useTranslation();
  const canGoOn = state.kind === 'unavailable' || (state.kind === 'ready' && !state.summary.blocked);
  const typeLabel = (type: string) => t(`platform.resourceType.${type}`);
  const idText = (id: string) => (
    <Typography.Text code copyable>
      {id}
    </Typography.Text>
  );
  const reasonOf = (r: PreviewRow) =>
    r.action === 'conflict' ? (r.reason_code ? t(`platform.clone.preview.reason.${r.reason_code}`) : t('platform.clone.preview.reasonUnknown')) : r.action === 'keep_reference' ? t('platform.clone.preview.keepReferenceNote') : r.root ? t('platform.clone.preview.rootNote') : t('platform.clone.preview.cloneNote');

  const graphColumns: ColumnsType<PreviewRow> = [
    { key: 'type', title: t('platform.clone.preview.colType'), render: (_, r) => typeLabel(r.resource_type) },
    { key: 'id', title: t('platform.clone.preview.colId'), render: (_, r) => idText(r.resource_id) },
    { key: 'action', title: t('platform.clone.preview.colAction'), render: (_, r) => <Tag color={ACTION_TAG[r.action]}>{t(`platform.clone.preview.action.${r.action}`)}</Tag> },
    { key: 'note', title: t('platform.clone.preview.colNote'), render: (_, r) => reasonOf(r) },
  ];
  const rootOf = (key: string) => {
    const [type, id] = [key.slice(0, key.indexOf(':')), key.slice(key.indexOf(':') + 1)];
    return (
      <Space direction="vertical" size="small">
        <span>{typeLabel(type)}</span>
        {idText(id)}
      </Space>
    );
  };
  const conflictColumns: ColumnsType<PreviewRow> = [
    {
      key: 'record',
      title: t('platform.clone.preview.colRecord'),
      render: (_, r) => (
        <Space direction="vertical" size="small">
          <span>{typeLabel(r.resource_type)}</span>
          {idText(r.resource_id)}
        </Space>
      ),
    },
    { key: 'root', title: t('platform.clone.preview.colRoot'), render: (_, r) => (r.root ? t('platform.clone.preview.isRoot') : rootOf(r.rootKey)) },
    {
      key: 'fix',
      title: t('platform.clone.preview.colFix'),
      render: (_, r) => (
        <Space direction="vertical" size="small">
          <Typography.Text strong>{reasonOf(r)}</Typography.Text>
          <Typography.Text>{t(`platform.clone.preview.fix.${r.reason_code ?? 'unknown'}`)}</Typography.Text>
        </Space>
      ),
    },
  ];
  const pagination = { pageSize: PAGE_SIZE, hideOnSinglePage: true, showSizeChanger: false } as const;

  return (
    <Space direction="vertical" data-testid="clone-preview">
      {state.kind === 'loading' ? (
        <Space>
          <LoadingStatus label={t('platform.clone.preview.loading')} />
          <Typography.Text>{t('platform.clone.preview.loading')}</Typography.Text>
        </Space>
      ) : null}
      {state.kind === 'unavailable' ? (
        <Alert type="warning" showIcon message={t('platform.clone.preview.unavailableTitle')} description={t('platform.clone.preview.unavailableHint')} />
      ) : null}
      {state.kind === 'error' ? (
        <Space direction="vertical">
          <ProblemMessage error={state.error} />
          <Typography.Text type="secondary">{t('platform.clone.preview.errorHint')}</Typography.Text>
        </Space>
      ) : null}
      {state.kind === 'ready' ? (
        <Space direction="vertical">
          <Space wrap>
            <Tag color={ACTION_TAG.clone}>{t('platform.clone.preview.countClone', { count: state.summary.counts.clone })}</Tag>
            <Tag color={ACTION_TAG.keep_reference}>{t('platform.clone.preview.countKeep', { count: state.summary.counts.keep_reference })}</Tag>
            <Tag color={ACTION_TAG.conflict}>{t('platform.clone.preview.countConflict', { count: state.summary.conflictCount })}</Tag>
          </Space>
          {state.summary.conflictCount > 0 ? (
            <Alert type="error" showIcon role="alert" message={t('platform.clone.preview.blockedTitle', { count: state.summary.conflictCount })} description={t('platform.clone.preview.blockedHint')} />
          ) : null}
          {state.summary.truncated ? (
            <Alert type="warning" showIcon role="alert" message={t('platform.clone.preview.truncatedTitle', { max: LIMITS.clonePreviewNodes.maxItems })} description={t('platform.clone.preview.truncatedHint')} />
          ) : null}
          {!state.summary.blocked ? <Alert type="success" showIcon message={t('platform.clone.preview.ok')} /> : null}
          {state.summary.conflicts.length > 0 ? (
            <Space direction="vertical">
              <Typography.Title level={5}>{t('platform.clone.preview.conflictsTitle')}</Typography.Title>
              <Table<PreviewRow> size="small" rowKey="key" columns={conflictColumns} dataSource={state.summary.conflicts} pagination={pagination} aria-label={t('platform.clone.preview.conflictsTitle')} />
            </Space>
          ) : null}
          <Typography.Title level={5}>{t('platform.clone.preview.graphTitle')}</Typography.Title>
          <Table<PreviewRow>
            size="small"
            rowKey="key"
            columns={graphColumns}
            dataSource={state.summary.tree}
            pagination={pagination}
            // every level open: what is kept or cloned deep in the graph is what the admin checks here
            expandable={{ defaultExpandAllRows: true }}
            aria-label={t('platform.clone.preview.graphTitle')}
          />
        </Space>
      ) : null}
      <Space wrap>
        <Button onClick={onBack}>{t('platform.clone.back')}</Button>
        {state.kind !== 'loading' ? (
          <Button onClick={onRetry} loading={refreshing}>
            {t('platform.clone.preview.retry')}
          </Button>
        ) : null}
        <Button type="primary" disabled={!canGoOn || refreshing} onClick={onNext}>
          {t('platform.clone.next')}
        </Button>
      </Space>
    </Space>
  );
}

export function ClonePreviewStep({ request, onBack, onNext }: { request: TenantCloneRequest; onBack: () => void; onNext: () => void }) {
  const q = useClonePreview(request);
  const summary = useMemo(() => (q.data ? summarizePreview(q.data) : null), [q.data]);
  const state: ClonePreviewState = q.isError
    ? isPreviewUnavailable(q.error)
      ? { kind: 'unavailable' }
      : { kind: 'error', error: q.error }
    : summary
      ? { kind: 'ready', summary }
      : { kind: 'loading' };
  return <ClonePreviewView state={state} refreshing={q.isFetching && !q.isPending} onBack={onBack} onNext={onNext} onRetry={() => void q.refetch()} />;
}
