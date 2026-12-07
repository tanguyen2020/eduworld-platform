// ServedFormulaView stories (ADR-0111, CONTENT_MODEL §9.1, DESIGN_SYSTEM §4.6): a formula as module learning serves
// it — an SVG URL + speech text, never LaTeX. SAMPLE DATA ONLY: the SVG is a synthetic fixture bundled with Storybook
// (not a CDN asset) and the speech texts are made up. The SVG is drawn as a mask in currentColor (theme text colour in
// light and dark); a formula without a usable URL shows its speech text instead.
import type { Meta, StoryObj } from '@storybook/react';
import { Flex, Typography } from 'antd';
import { ServedFormulaView } from './MathText';
import type { ServedFormula } from './servedMath';
import sampleSvgPath from './__fixtures__/sample-formula-three-quarters.svg?url&no-inline';

/** SAMPLE: served formula with an absolute http(s) URL (ServedFormulaView accepts no other scheme). */
const SAMPLE_FRACTION: ServedFormula = {
  svg_url: new URL(sampleSvgPath, window.location.href).href,
  speech_text: 'ba phần tư',
};

/** SAMPLE: no SVG URL — the speech text stands in (same view as while the SVG loads or when it fails). */
const SAMPLE_SPEECH_ONLY: ServedFormula = { speech_text: 'x bình phương cộng một' };

const meta: Meta<typeof ServedFormulaView> = {
  title: 'ops-ui/ServedFormulaView',
  component: ServedFormulaView,
  render: () => (
    <Flex vertical gap="middle">
      <Typography.Text>
        Mẫu (dữ liệu giả): phân số <ServedFormulaView formula={SAMPLE_FRACTION} /> trong câu.
      </Typography.Text>
      <ServedFormulaView formula={SAMPLE_FRACTION} display />
      <Typography.Text>
        Mẫu không có SVG: <ServedFormulaView formula={SAMPLE_SPEECH_ONLY} />
      </Typography.Text>
    </Flex>
  ),
};
export default meta;

type Story = StoryObj<typeof ServedFormulaView>;

export const Light: Story = { parameters: { opsTheme: { mode: 'light', density: 'default' } } };
export const Dark: Story = { parameters: { opsTheme: { mode: 'dark', density: 'default' } } };
export const Compact: Story = { parameters: { opsTheme: { mode: 'light', density: 'compact' } } };
