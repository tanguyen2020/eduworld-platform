// ConfigListPage (F079-AC-01, AC-16, ADMIN_PORTAL §1.6, §3.3, §3.12): the configs of one `config_type` of a menu
// (listGameConfigs: newest version of each config, `status` filter, cursor pages with "Tải thêm" — paged in the database,
// never loaded whole) with code, title, status Tag (shared-tokens colors), version, author, update time (ICT) and the
// thumbnail of THAT version (placeholder + status while the render is pending / failed). The menu's other types are tabs.
// "Tạo mới" is inside ActionGate. A type module game does not serve yet says so (no API call).
// F082: module game types show the server `translation_status` (Đủ / Thiếu / Lỗi thời) and filter on it ("Cần dịch",
// "Bản dịch lỗi thời" — sent to the server); sticker packs show their sticker count, cover and unlock kind.
import { DomainTag, EmptyState, ListToolbar, PageHeader, SearchSelect } from '@eduworld/ops-ui';
import { ThumbnailImage, TranslationStatusBadge } from '@eduworld/ops-ui/game-console';
import { Alert, Button, Flex, Image, Segmented, Table, Tabs, Tag, theme, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useTranslation } from 'react-i18next';
import { IdLabel } from '../../../shared/ui/IdLabel';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { ActionGate } from '../../../permissions/ActionGate';
import { formatIct } from '../../../shared/release/ict';
import { useConfigPages, type ContentStatus, type GameConfigVersion, type TranslationStatus } from '../api/gameConfigs';
import { unlockKindOf, type StickerPack } from '../chat-assets/stickerPack';
import { actionOf, codeOf, COMPETITION_GROUPS, CONFIG_TYPES, isConfigType, nameOf, typesOfGroup, typesOfMenu, type GameOpsMenu } from '../registry/configTypes';
import { GameOpsError } from '../../../shared/errors/gameOpsErrors';

const STATUSES: ContentStatus[] = ['draft', 'in_review', 'approved', 'published', 'archived', 'rejected'];
const TRANSLATION_FILTERS: TranslationStatus[] = ['partial', 'outdated', 'complete'];

export function ConfigListPage({ title, description, menu, extraTabs = [] }: { title: string; description?: string; menu: GameOpsMenu; extraTabs?: { key: string; label: string }[] }) {
  const { t, i18n } = useTranslation();
  const navigate = useNavigate();
  const { configType } = useParams();
  const [params, setParams] = useSearchParams();
  const lang = i18n.language.startsWith('en') ? 'en' : 'vi';
  const menuTypes = typesOfMenu(menu);
  const def = isConfigType(configType) ? CONFIG_TYPES[configType] : menuTypes[0]!;
  // "Thi đấu" (F108 US2): the 5 groups first, then the types of the group as tabs.
  const types = def.group ? typesOfGroup(def.group) : menuTypes;
  const { token } = theme.useToken();
  const status = (params.get('status') ?? undefined) as ContentStatus | undefined;
  const translationStatus = def.translatable ? ((params.get('translation_status') ?? undefined) as TranslationStatus | undefined) : undefined;
  const q = useConfigPages(def.type, { status, translation_status: translationStatus }, def.served);
  const setParam = (k: string, v: string | undefined) => {
    const next = new URLSearchParams(params);
    if (v) next.set(k, v);
    else next.delete(k);
    setParams(next, { replace: true });
  };
  const pack = (v: GameConfigVersion) => v.payload as StickerPack;

  const columns: ColumnsType<GameConfigVersion> = [
    ...(def.has3D
      ? [{ key: 'thumb', title: t('gameOps.list.thumbnail'), render: (_: unknown, v: GameConfigVersion) => <ThumbnailImage src={v.thumbnail_url} status={v.render_status} alt={t('gameOps.editor.thumbnailAlt', { name: v.title ?? codeOf(def, v.payload), version: v.version })} /> }]
      : []),
    { key: 'code', title: t('gameOps.list.code'), render: (_, v) => <Typography.Text code>{codeOf(def, v.payload) || v.config_id.slice(-8)}</Typography.Text> },
    { key: 'title', title: t('gameOps.list.title'), render: (_, v) => v.title || nameOf(def, v.payload, lang) || '—' },
    ...(def.builder === 'sticker-pack'
      ? [
          {
            key: 'cover',
            title: t('gameOps.chatAssets.list.cover'),
            render: (_: unknown, v: GameConfigVersion) => {
              const first = pack(v).stickers?.[0];
              return first?.preview_url ? <Image src={first.preview_url} alt={first.alt_text_vi ?? ''} width={token.controlHeightLG} preview={false} /> : '—';
            },
          },
          { key: 'count', title: t('gameOps.chatAssets.list.count'), render: (_: unknown, v: GameConfigVersion) => String(pack(v).stickers?.length ?? 0) },
          { key: 'unlock', title: t('gameOps.chatAssets.list.unlock'), render: (_: unknown, v: GameConfigVersion) => t(`gameOps.chatAssets.unlock.${unlockKindOf(pack(v))}`) },
        ]
      : []),
    { key: 'status', title: t('gameOps.list.status'), render: (_, v) => <DomainTag kind="content_status" value={v.status} /> },
    ...(def.translatable ? [{ key: 'translation', title: t('gameOps.translations.column'), render: (_: unknown, v: GameConfigVersion) => <TranslationStatusBadge status={v.translation_status} /> }] : []),
    { key: 'version', title: t('gameOps.list.version'), render: (_, v) => <span>{t('gameOps.common.v', { version: v.version })} {v.is_current ? <Tag color="success">{t('gameOps.versions.current')}</Tag> : null}</span> },
    { key: 'author', title: t('gameOps.list.author'), render: (_, v) => (v.author_id ? <IdLabel kind="user" id={v.author_id} /> : '—') },
    { key: 'updated', title: t('gameOps.list.updatedAt'), render: (_, v) => formatIct(v.updated_at) },
  ];

  // the type inside a sentence ("Tạo chương truyện", "Chưa có chương truyện nào"): sentence-case, singular form
  const typeLabel = t(`gameOps.typeInline.${def.type}`);
  const createButton = (primary: boolean) => (
    <ActionGate actionKey={actionOf(def, 'edit')}>
      <Button type={primary ? 'primary' : 'default'} onClick={() => navigate('new')}>
        {t('gameOps.list.create', { type: typeLabel })}
      </Button>
    </ActionGate>
  );
  const filtered = !!status || !!translationStatus;

  return (
    <Flex vertical gap="middle" data-testid="config-list">
      <PageHeader title={title} description={description} extra={def.served ? createButton(true) : null} />
      {def.group && (
        <Segmented
          aria-label={t('gameOps.competition.groups')}
          value={def.group}
          onChange={(g) => navigate(`../${typesOfGroup(g as never)[0]!.type}`, { relative: 'path' })}
          options={COMPETITION_GROUPS.map((g) => ({ value: g, label: t(`gameOps.competition.group.${g}`) }))}
          data-testid="competition-groups"
        />
      )}
      {(types.length > 1 || extraTabs.length > 0) && (
        <Tabs
          activeKey={def.type}
          onChange={(k) => navigate(`../${k}`, { relative: 'path' })}
          items={[...types.map((d) => ({ key: d.type, label: t(`gameOps.type.${d.type}`) })), ...extraTabs]}
        />
      )}
      {!def.served ? (
        <Alert type="info" showIcon message={t('gameOps.list.notServed', { type: t(`gameOps.type.${def.type}`) })} data-testid="type-not-served" />
      ) : (
        <>
          <ListToolbar label={t('gameOps.list.toolbar')}>
            <SearchSelect
              allowClear
              aria-label={t('gameOps.list.status')}
              placeholder={t('gameOps.list.statusFilter')}
              value={status}
              onChange={(v) => setParam('status', v ? String(v) : undefined)}
              options={STATUSES.map((s) => ({ value: s, label: t(`gameOps.status.${s}`) }))}
            />
            {def.translatable && (
              <SearchSelect
                allowClear
                aria-label={t('gameOps.translations.filter')}
                placeholder={t('gameOps.translations.filter')}
                value={translationStatus}
                onChange={(v) => setParam('translation_status', v ? String(v) : undefined)}
                options={TRANSLATION_FILTERS.map((s) => ({ value: s, label: t(`gameOps.translations.filters.${s}`) }))}
              />
            )}
          </ListToolbar>
          {q.error ? (
            <GameOpsError error={q.error} />
          ) : (
            <Table<GameConfigVersion>
              rowKey="config_id"
              loading={q.isPending}
              columns={columns}
              dataSource={q.rows}
              pagination={false}
              scroll={{ x: true }}
              locale={{
                emptyText: filtered ? (
                  <EmptyState compact title={t('gameOps.list.emptyFiltered', { type: typeLabel })} description={t('gameOps.list.emptyFilteredHint')} />
                ) : (
                  <EmptyState compact title={t('gameOps.list.emptyTitle', { type: typeLabel })} description={t('gameOps.list.emptyHint')} action={createButton(false)} />
                ),
              }}
              onRow={(v) => ({ onClick: () => navigate(`${v.config_id}/v/${v.version}`), style: { cursor: 'pointer' } })}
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
        </>
      )}
    </Flex>
  );
}
