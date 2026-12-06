// RichView: read-only display of a server rich content (`{blocks: […]}`, CONTENT_MODEL §9), a served text
// (`{text, math_assets}`, the option feedback of a try-out) or a bilingual text (`{vi, en}` / string) in the chosen
// language. Server content has no LaTeX (ADR-0111): math blocks carry svg_url + speech_text and the formulas written
// in a text are placeholders resolved through the `math_assets` tables (ops-ui MathText `formulas`); a local draft
// still renders its `\( … \)` with MathJax 4. Used by the try-out feedback, explanation and hints (F054-AC-10).
// Presentational only.
import { MathText, ServedFormulaView, formulaTable, textIn, type ContentLang, type I18nTextValue, type RichContent } from '@eduworld/ops-ui/content';
import { Flex, Typography } from 'antd';
import { useTranslation } from 'react-i18next';

export function RichView({ value, language, contentLanguage }: { value: unknown; language: ContentLang; contentLanguage: ContentLang }) {
  const { t } = useTranslation();
  if (value === undefined || value === null) return null;
  const formulas = formulaTable(value);
  const rich = value as Partial<RichContent> & { text?: unknown };
  if (!Array.isArray(rich.blocks)) {
    const text = typeof rich.text === 'string' ? rich.text : textIn(value as I18nTextValue, language, contentLanguage);
    return <MathText text={text} language={language} formulas={formulas} />;
  }
  return (
    <Flex vertical gap="small">
      {rich.blocks.map((b, i) => {
        if (b.type === 'math') {
          if (b.latex === undefined && b.svg_url) return <ServedFormulaView key={i} formula={b} display />;
          return <MathText key={i} latex={b.latex ?? ''} display language={language} />;
        }
        if (b.type === 'image' || b.type === 'audio' || b.type === 'video') return <Typography.Text key={i} type="secondary">{t('content_studio.preview.mediaBlock', { kind: b.type })}</Typography.Text>;
        if (b.type === 'list')
          return (
            <ul key={i}>
              {(b.items ?? []).map((it, k) => (
                <li key={k}>
                  <MathText text={textIn(it, language, contentLanguage)} language={language} formulas={formulas} />
                </li>
              ))}
            </ul>
          );
        return (
          <Typography.Paragraph key={i}>
            <MathText text={textIn(b.text as I18nTextValue | undefined, language, contentLanguage)} language={language} formulas={formulas} />
          </Typography.Paragraph>
        );
      })}
    </Flex>
  );
}
