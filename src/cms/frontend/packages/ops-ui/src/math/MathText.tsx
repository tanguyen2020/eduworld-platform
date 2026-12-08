// MathText (F053-AC-19, DESIGN_SYSTEM §4.6, TC-UI-011): shows a content text whose formulas (`\( \)`, `\[ \]`, or a
// whole `latex` value) are rendered by MathJax 4 (mhchem included) as SVG in `currentColor`, so they take the theme
// text color in light and dark mode. Each formula is an `img` with its speech text as accessible name. Text parts are
// plain React text (never HTML); the SVG comes from MathJax after the LaTeX allowlist check (renderMath). A formula
// that does not render shows its LaTeX source in the error color, never a broken box.
// A text served by module learning (preview, ADR-0111) has no LaTeX: its formulas are placeholders resolved through
// `formulas` (servedMath) and drawn from their CDN SVG as a mask in `currentColor` (the theme text colour); the speech
// text stands in while the SVG loads or when it fails. A placeholder without a table entry is dropped.
import { Typography } from 'antd';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { OPS_UI_NS } from '../i18n';
import { splitMath } from './delimiters';
import { renderMath, type RenderedMath } from './renderMath';
import { splitPlaceholders, type FormulaTable, type ServedFormula } from './servedMath';
import type { SpeechLanguage } from './speech';

export interface MathTextProps {
  /** Text with delimiters, or a bare LaTeX formula when `latex` is set. */
  text?: string;
  latex?: string;
  display?: boolean;
  language?: SpeechLanguage;
  /** Formula table of the placeholders in `text` (served content, ADR-0111). */
  formulas?: FormulaTable;
}

/** Only http(s) URLs, quote-safe inside CSS `url("…")`. */
function cssUrl(url: string | undefined): string | undefined {
  if (!url || !/^https?:\/\//.test(url)) return undefined;
  return url.replace(/["\\\n\r]/g, encodeURIComponent);
}

/** A formula served as an SVG (svg_url + speech_text): no LaTeX, no MathJax. */
export function ServedFormulaView({ formula, display = false }: { formula: ServedFormula; display?: boolean }) {
  const url = cssUrl(formula.svg_url);
  const [size, setSize] = useState<{ w: number; h: number } | null>(null);
  useEffect(() => {
    if (!url) return;
    let live = true;
    setSize(null);
    const img = new Image();
    img.onload = () => live && setSize({ w: img.naturalWidth, h: img.naturalHeight });
    img.onerror = () => live && setSize(null);
    img.src = url;
    return () => {
      live = false;
    };
  }, [url]);
  const speech = formula.speech_text ?? '';
  if (!url || !size || size.w <= 0) return <Typography.Text type="secondary">{speech}</Typography.Text>;
  const mask = `url("${url}") center / contain no-repeat`;
  // The SVG's natural size is at the browser's 16px default font: em keeps the formula in scale with the text.
  const shape = (
    <span
      className="ew-math"
      data-display={display}
      role="img"
      aria-label={speech}
      style={{ display: 'inline-block', verticalAlign: 'middle', width: `${size.w / 16}em`, height: `${size.h / 16}em`, backgroundColor: 'currentColor', mask, WebkitMask: mask }}
    />
  );
  return display ? <div className="ew-math-block">{shape}</div> : shape;
}

function Formula({ latex, display, language }: { latex: string; display: boolean; language: SpeechLanguage }) {
  const { t } = useTranslation(OPS_UI_NS);
  const [state, setState] = useState<{ r?: RenderedMath; failed?: boolean }>({});
  useEffect(() => {
    let live = true;
    setState({});
    renderMath(latex, { display, language }).then(
      (r) => live && setState({ r }),
      () => live && setState({ failed: true }),
    );
    return () => {
      live = false;
    };
  }, [latex, display, language]);
  if (state.failed) {
    return (
      <Typography.Text type="danger" code aria-label={t('math.renderFailed')}>
        {latex}
      </Typography.Text>
    );
  }
  if (!state.r) return <Typography.Text type="secondary">{latex}</Typography.Text>;
  const Tag = display ? 'div' : 'span';
  return <Tag className="ew-math" data-display={display} role="img" aria-label={state.r.speech_text} dangerouslySetInnerHTML={{ __html: decorativeSvg(state.r.svg) }} />;
}

/**
 * The MathJax `<svg role="img">` has no name of its own: the wrapper carries the speech text, so the drawing is hidden
 * from assistive technology (axe svg-img-alt). Display only — the stored SVG (math_id) is unchanged.
 */
export function decorativeSvg(svg: string): string {
  return svg.replace(/^<svg\b(?![^>]*\baria-hidden=)/, '<svg aria-hidden="true"');
}

function Delimited({ text, language }: { text: string; language: SpeechLanguage }) {
  return (
    <>
      {splitMath(text).map((s, i) =>
        s.kind === 'text' ? <span key={i}>{s.value}</span> : <Formula key={i} latex={s.latex} display={s.display} language={language} />,
      )}
    </>
  );
}

export function MathText({ text, latex, display = false, language = 'vi', formulas }: MathTextProps) {
  if (latex !== undefined) return <Formula latex={latex} display={display} language={language} />;
  return (
    <>
      {splitPlaceholders(text ?? '').map((s, i) => {
        if (s.kind === 'text') return <Delimited key={i} text={s.value} language={language} />;
        const f = formulas?.[s.id];
        return f ? <ServedFormulaView key={i} formula={f} display={s.block} /> : null;
      })}
    </>
  );
}
