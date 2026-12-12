import { describe, expect, test } from 'vite-plus/test';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { join, resolve } from 'node:path';

const projectRoot = resolve(import.meta.dirname, '../..');
const sourceRoot = join(projectRoot, 'src');

describe('official style architecture', () => {
  test('uses one shared global style entry', () => {
    const main = readFileSync(join(sourceRoot, 'main.tsx'), 'utf8');

    expect(main).toContain('./styles/index.scss');
    expect(existsSync(join(sourceRoot, 'shared/styles/_tokens.scss'))).toBe(false);
    expect(existsSync(join(sourceRoot, 'styles/_tokens.scss'))).toBe(true);
    expect(existsSync(join(sourceRoot, 'styles/_mixins.scss'))).toBe(true);
  });

  test('component token imports emit no global CSS and do not consume the Web theme', () => {
    const tokens = readFileSync(join(sourceRoot, 'styles/_tokens.scss'), 'utf8');
    expect(tokens).not.toContain(':root');
    const theme = readFileSync(join(sourceRoot, 'styles/antdTheme.ts'), 'utf8');
    expect(theme).not.toContain('@lersosa/web-ui');
    expect(theme).not.toMatch(/#[0-9a-f]{3,8}\b/);
  });

  test('page overrides do not redefine global component classes', () => {
    const forbidden = /^\s*\.(btn|container|section|site-header|site-footer)\b/m;
    const violations = ['pages', 'features'].flatMap((scope) =>
      readdirSync(join(sourceRoot, scope), { recursive: true })
        .filter((entry): entry is string => typeof entry === 'string' && entry.endsWith('.scss'))
        .filter((entry) => forbidden.test(readFileSync(join(sourceRoot, scope, entry), 'utf8')))
        .map((entry) => scope + '/' + entry)
    );

    expect(violations).toEqual([]);
  });
});
