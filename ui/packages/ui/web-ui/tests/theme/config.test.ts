import { expect, test } from 'vite-plus/test';
import { createWebAntdTheme } from '../../src/theme';
import { readFileSync } from 'node:fs';
const css = readFileSync(new URL('../../src/theme/index.scss', import.meta.url), 'utf8');
const defaults = Object.fromEntries(
  [...css.slice(css.indexOf(':root {'), css.indexOf('.dark {')).matchAll(/(--[\w-]+):\s*([^;]+);/g)].map((match) => [match[1], match[2]])
);
const appTheme = createWebAntdTheme((name) => defaults[name] ?? '');

test('CSS has the same default primary as the existing Ant theme', () => {
  expect(css).toContain(`--color-primary: ${appTheme.token?.colorPrimary}`);
});

test('preserves the current visual theme tokens', () => {
  expect(appTheme.token).toMatchObject({
    colorPrimary: '#5b9cf6',
    borderRadius: 8,
    controlHeight: 36
  });
  expect(appTheme.components?.Table).toMatchObject({
    rowHoverBg: 'color-mix(in srgb, var(--color-primary) 10%, transparent)',
    headerBorderRadius: 12
  });
});
