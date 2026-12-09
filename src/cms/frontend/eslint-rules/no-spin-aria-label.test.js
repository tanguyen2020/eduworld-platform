// ew/no-spin-aria-label (DESIGN_SYSTEM §4.5): aria-label/aria-labelledby on antd Spin fail lint; LoadingStatus passes.
import { RuleTester } from 'eslint';
import tseslint from 'typescript-eslint';
import { describe, it } from 'vitest';
import rule from './no-spin-aria-label.js';

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const tester = new RuleTester({ languageOptions: { parser: tseslint.parser, parserOptions: { ecmaFeatures: { jsx: true } } } });

tester.run('ew/no-spin-aria-label', rule, {
  valid: [
    { code: 'import { Spin } from "antd"; const a = <Spin size="small" />;' },
    { code: 'import { LoadingStatus } from "@eduworld/ops-ui"; const a = <LoadingStatus label={t("app.loading")} />;' },
    { code: 'import { Spin } from "antd"; const a = <span role="status" aria-label={t("x")}><Spin aria-hidden /></span>;' },
    { code: 'const a = <Button aria-label={t("x")} />;' },
  ],
  invalid: [
    { code: 'import { Spin } from "antd"; const a = <Spin aria-label={t("app.loading")} />;', errors: [{ messageId: 'spinAriaName' }] },
    { code: 'import { Spin } from "antd"; const a = <Spin size="large" aria-labelledby="h1" />;', errors: [{ messageId: 'spinAriaName' }] },
    { code: 'import { Spin as Loader } from "antd"; const a = <Loader aria-label="x" />;', errors: [{ messageId: 'spinAriaName' }] },
    { code: 'import * as antd from "antd"; const a = <antd.Spin aria-label="x" />;', errors: [{ messageId: 'spinAriaName' }] },
  ],
});
