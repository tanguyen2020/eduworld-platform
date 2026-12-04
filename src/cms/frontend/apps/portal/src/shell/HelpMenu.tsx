// Help menu of the topbar (F143 T011, F143-AC-06, ADMIN_PORTAL §1.3): "Tìm nhanh", "Phím tắt" (a dialog listing the
// keyboard shortcuts of the shell) and, when the workspace has one, "Hướng dẫn bắt đầu" (back to the workspace home with
// its getting-started list shown again). No external link yet (no URL in the runtime config — AGENTS R3).
import { QuestionCircleOutlined } from '@ant-design/icons';
import { Button, Dropdown, Flex, Modal, Typography, theme, type MenuProps } from 'antd';
import { useState, type CSSProperties } from 'react';
import { useTranslation } from 'react-i18next';

const SHORTCUTS: readonly { keys: string[]; labelKey: string }[] = [
  { keys: ['Ctrl', 'K'], labelKey: 'shell.shortcuts.search' },
  { keys: ['↑', '↓'], labelKey: 'shell.shortcuts.move' },
  { keys: ['Enter'], labelKey: 'shell.shortcuts.open' },
  { keys: ['Esc'], labelKey: 'shell.shortcuts.close' },
  { keys: ['Tab'], labelKey: 'shell.shortcuts.skip' },
];

export function ShortcutsDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  return (
    <Modal open={open} onCancel={onClose} footer={null} title={t('shell.shortcuts.title')} destroyOnHidden>
      <dl style={{ margin: 0 }}>
        {SHORTCUTS.map((s) => (
          <Flex key={s.labelKey} justify="space-between" align="center" gap="middle" style={{ paddingBlock: token.paddingXS, borderBottom: `${token.lineWidth}px ${token.lineType} ${token.colorBorderSecondary}` }}>
            <dt>
              <Typography.Text>{t(s.labelKey)}</Typography.Text>
            </dt>
            <dd style={{ margin: 0 }}>
              <Flex gap="small">
                {s.keys.map((k) => (
                  <Typography.Text key={k} keyboard>
                    {k}
                  </Typography.Text>
                ))}
              </Flex>
            </dd>
          </Flex>
        ))}
      </dl>
      <Typography.Paragraph type="secondary" style={{ marginBlockStart: token.marginSM, marginBlockEnd: 0 }}>
        {t('shell.shortcuts.mac')}
      </Typography.Paragraph>
    </Modal>
  );
}

export function HelpMenu({ onSearch, onGettingStarted, style }: { onSearch: () => void; onGettingStarted?: () => void; style?: CSSProperties }) {
  const { t } = useTranslation();
  const [shortcuts, setShortcuts] = useState(false);
  const items: MenuProps['items'] = [
    { key: 'search', label: t('shell.help.search'), onClick: onSearch },
    { key: 'shortcuts', label: t('shell.help.shortcuts'), onClick: () => setShortcuts(true) },
    ...(onGettingStarted ? [{ key: 'start', label: t('shell.help.gettingStarted'), onClick: onGettingStarted }] : []),
  ];
  return (
    <>
      <Dropdown menu={{ items }} trigger={['click']} placement="bottomRight">
        <Button type="text" icon={<QuestionCircleOutlined />} aria-label={t('shell.help.label')} style={style} data-testid="help-menu" />
      </Dropdown>
      <ShortcutsDialog open={shortcuts} onClose={() => setShortcuts(false)} />
    </>
  );
}
