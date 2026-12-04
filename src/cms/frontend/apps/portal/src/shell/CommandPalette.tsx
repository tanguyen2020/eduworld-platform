// "Tìm nhanh" (F143 T010, F143-AC-04/05): Ctrl+K / ⌘K or the topbar search button opens a dialog listing the home and
// the visible menus of every workspace the user has (commandPalette.ts); arrows + Enter or a click go there, Esc closes
// and focus returns to where it was (antd Modal). ARIA combobox + listbox; values from tokens only.
import { EnterOutlined, SearchOutlined } from '@ant-design/icons';
import { EmptyState } from '@eduworld/ops-ui';
import { Flex, Input, Modal, Typography, theme, type InputRef } from 'antd';
import { useEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import { usePermissions } from '../permissions/usePermissions';
import { filterEntries, paletteEntries } from './paletteSearch';
import { WORKSPACE_ICONS } from './navigation';

const LIST_ID = 'ew-palette-list';
const optionId = (i: number) => `ew-palette-opt-${i}`;

/** Opens on Ctrl+K / ⌘K anywhere in the shell (also inside inputs: the shortcut is reserved by the portal). */
export function usePaletteShortcut(open: () => void): void {
  useEffect(() => {
    const onKey = (e: globalThis.KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        open();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open]);
}

export function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  const { view } = usePermissions();
  const navigate = useNavigate();
  const [query, setQuery] = useState('');
  const [active, setActive] = useState(0);
  const listRef = useRef<HTMLUListElement>(null);
  const inputRef = useRef<InputRef>(null);
  const entries = useMemo(() => (view ? paletteEntries(view, t) : []), [view, t]);
  const results = useMemo(() => filterEntries(entries, query), [entries, query]);

  useEffect(() => {
    if (open) {
      setQuery('');
      setActive(0);
    }
  }, [open]);
  useEffect(() => setActive(0), [query]);
  useEffect(() => {
    listRef.current?.querySelector(`#${optionId(active)}`)?.scrollIntoView?.({ block: 'nearest' });
  }, [active]);

  const go = (i: number) => {
    const e = results[i];
    if (!e) return;
    onClose();
    navigate(e.path);
  };
  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setActive((a) => (results.length ? (a + 1) % results.length : 0));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActive((a) => (results.length ? (a - 1 + results.length) % results.length : 0));
    } else if (e.key === 'Enter') {
      e.preventDefault();
      go(active);
    } else if (e.key === 'Escape') {
      // closed here too: the dialog's own Esc handler needs the legacy keyCode, which not every input method sends
      e.preventDefault();
      onClose();
    }
  };

  return (
    <Modal
      open={open}
      onCancel={onClose}
      footer={null}
      closable={false}
      destroyOnHidden
      // The Modal focus trap focuses its own wrapper on open: move focus to the search box once it is shown.
      afterOpenChange={(shown) => {
        if (shown) inputRef.current?.focus();
      }}
      title={t('shell.search.title')}
      width={token.screenSM}
      styles={{ body: { paddingBlockStart: token.paddingXS } }}
      data-testid="command-palette"
    >
      <Input
        ref={inputRef}
        autoFocus
        size="large"
        allowClear
        prefix={<SearchOutlined aria-hidden />}
        placeholder={t('shell.search.placeholder')}
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        onKeyDown={onKeyDown}
        role="combobox"
        aria-label={t('shell.search.inputLabel')}
        aria-expanded={results.length > 0}
        aria-controls={LIST_ID}
        aria-autocomplete="list"
        aria-activedescendant={results.length ? optionId(active) : undefined}
      />
      {results.length === 0 ? (
        <EmptyState compact title={t('shell.search.emptyTitle')} description={t('shell.search.emptyHint')} />
      ) : (
        <ul
          id={LIST_ID}
          ref={listRef}
          role="listbox"
          aria-label={t('shell.search.results')}
          style={{ listStyle: 'none', margin: 0, marginBlockStart: token.marginSM, padding: 0, maxHeight: token.screenXS, overflowY: 'auto' }}
        >
          {results.map((e, i) => {
            const Icon = WORKSPACE_ICONS[e.workspace];
            const selected = i === active;
            return (
              <li
                key={e.key}
                id={optionId(i)}
                role="option"
                aria-selected={selected}
                onMouseEnter={() => setActive(i)}
                onMouseDown={(ev) => ev.preventDefault()}
                onClick={() => go(i)}
                style={{
                  cursor: 'pointer',
                  borderRadius: token.borderRadius,
                  padding: `${token.paddingXS}px ${token.paddingSM}px`,
                  background: selected ? token.controlItemBgActive : undefined,
                }}
              >
                <Flex align="center" gap="small">
                  <Icon aria-hidden />
                  <Flex vertical style={{ minWidth: 0, flex: 1 }}>
                    <Typography.Text strong ellipsis>
                      {e.label}
                    </Typography.Text>
                    <Typography.Text type="secondary" ellipsis>
                      {e.context}
                    </Typography.Text>
                  </Flex>
                  {selected ? <EnterOutlined aria-hidden /> : null}
                </Flex>
              </li>
            );
          })}
        </ul>
      )}
      <Typography.Paragraph type="secondary" style={{ marginBlockStart: token.marginSM, marginBlockEnd: 0 }}>
        {t('shell.search.footer')}
      </Typography.Paragraph>
    </Modal>
  );
}
