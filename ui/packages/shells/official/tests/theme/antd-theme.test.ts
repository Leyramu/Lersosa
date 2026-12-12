import { expect, test } from 'vite-plus/test';
import { theme } from 'antd';
import { createOfficialAntdTheme } from '../../src/styles/antdTheme';

test('Official maps its own CSS colors while preserving its existing dark palette and controls', () => {
  const values: Record<string, string> = {
    '--color-primary': '#6366f1',
    '--color-success': '#22c55e',
    '--color-warning': '#eab308',
    '--color-danger': '#ef4444',
    '--glass-bg': 'rgba(255, 255, 255, 0.05)',
    '--bg-section-alt': '#0f0f23',
    '--glass-border': 'rgba(255, 255, 255, 0.08)',
    '--text-primary': '#f0f0ff',
    '--text-secondary': '#a0a0c0'
  };
  const result = createOfficialAntdTheme((name) => values[name] ?? 'fixture');
  expect(result.algorithm).toBe(theme.darkAlgorithm);
  expect(result.token).toMatchObject({
    colorPrimary: '#6366f1',
    colorInfo: '#6366f1',
    colorSuccess: '#22c55e',
    colorWarning: '#eab308',
    colorError: '#ef4444',
    colorBgContainer: 'rgba(255, 255, 255, 0.05)',
    colorBgElevated: '#0f0f23',
    colorBorder: 'rgba(255, 255, 255, 0.08)',
    colorText: '#f0f0ff',
    colorTextSecondary: '#a0a0c0',
    fontSize: 16,
    borderRadius: 10
  });
  expect(result.components?.Button).toMatchObject({ controlHeight: 44, paddingInline: 24, fontWeight: 600 });
  const custom = createOfficialAntdTheme((name) => (name === '--color-primary' ? '#abcdef' : (values[name] ?? 'fixture')));
  expect(custom.token?.colorPrimary).toBe('#abcdef');
  expect(custom.components?.Input?.activeBorderColor).toBe('#abcdef');
});
