import { describe, expect, test } from 'vite-plus/test';
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

const rootDir = join(import.meta.dirname, '..');
const sourceDir = join(rootDir, 'src');

function sourceFiles(dir: string): string[] {
  if (!existsSync(dir)) {
    return [];
  }
  return readdirSync(dir).flatMap((entry) => {
    const path = join(dir, entry);
    return statSync(path).isDirectory() ? sourceFiles(path) : [path];
  });
}

describe('admin-ui package boundaries', () => {
  test('does not import service or backend API implementations', () => {
    const violations = sourceFiles(sourceDir).flatMap((file) => {
      const text = readFileSync(file, 'utf8');
      return /from ['"].*(services|api)\/|from ['"].*runtime\/request|@\/features|@\/app/.test(text) ? [relative(rootDir, file)] : [];
    });

    expect(violations).toEqual([]);
  });
});
