// F143-AC-23: an id without a name is a short one-line label with the full id in a tooltip; category codes get labels.
import { render, screen } from '@testing-library/react';
import { I18nextProvider } from 'react-i18next';
import { describe, expect, it } from 'vitest';
import { createI18n } from '../../i18n';
import { categoryLabel } from '../chatSafety/ui';
import { IdLabel, idTail } from './IdLabel';

describe('IdLabel and categoryLabel (F143-AC-23)', () => {
  it('short label on one line, never the raw id', async () => {
    const i18n = await createI18n('vi-VN');
    const id = '0193a4d2-6666-7000-8000-00000000abc1';
    render(
      <I18nextProvider i18n={i18n}>
        <IdLabel kind="student" id={id} />
      </I18nextProvider>,
    );
    const label = screen.getByTestId('id-label');
    expect(label).toHaveTextContent('Học sinh #00abc1');
    expect(label).toHaveStyle({ whiteSpace: 'nowrap' });
    expect(screen.queryByText(id)).toBeNull();
    expect(idTail(id)).toBe('00abc1');
  });

  it('category codes in Vietnamese; an unknown code shows itself', async () => {
    const i18n = await createI18n('vi-VN');
    const t = (k: string, o?: { defaultValue: string }) => i18n.t(k, o);
    expect(categoryLabel(t, 'insult')).toBe('Xúc phạm');
    expect(categoryLabel(t, 'spam')).toBe('Tin rác');
    expect(categoryLabel(t, 'new_category')).toBe('new_category');
    expect(categoryLabel(t, null)).toBe('');
  });
});
