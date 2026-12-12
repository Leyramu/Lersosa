import { describe, expect, test } from 'vite-plus/test';
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative, resolve, sep } from 'node:path';

const projectRoot = resolve(import.meta.dirname, '../..');
const sourceRoot = join(projectRoot, 'src');
const legacyAllowlist = new Set<string>();

function collectSourceFiles(directory: string): string[] {
  return readdirSync(directory).flatMap((entry) => {
    const path = join(directory, entry);
    if (statSync(path).isDirectory()) return collectSourceFiles(path);
    return /\.(ts|tsx)$/.test(entry) ? [path] : [];
  });
}

function normalize(path: string): string {
  return relative(projectRoot, path).split(sep).join('/');
}

function resolveAliasImport(sourceFile: string, specifier: string): string | null {
  if (specifier.startsWith('@/')) {
    return join(sourceRoot, specifier.slice(2));
  }
  if (specifier.startsWith('.')) {
    return resolve(dirname(sourceFile), specifier);
  }
  return null;
}

function featureName(path: string): string | null {
  const normalized = normalize(path);
  const match = normalized.match(/^src\/features\/([^/]+)/);
  return match?.[1] ?? null;
}

function findViolations(): string[] {
  const violations: string[] = [];

  for (const file of collectSourceFiles(sourceRoot)) {
    const normalized = normalize(file);
    const content = readFileSync(file, 'utf8');

    if (normalized.includes('/hooks/')) {
      const filename = normalized.split('/').pop() ?? '';
      if (filename !== 'index.ts' && !filename.startsWith('use')) {
        violations.push(`${normalized}: hook directories may only contain use* source files`);
      }
    }

    if (/\bnew\s+Function\s*\(/.test(content) || /\beval\s*\(/.test(content)) {
      violations.push(`${normalized}: dynamic code execution is forbidden`);
    }

    if (/\bwindow\.fetch\s*=/.test(content)) {
      violations.push(`${normalized}: replacing window.fetch is forbidden`);
    }

    if (normalized.startsWith('src/pages/') && /\b(fetch\s*\(|new\s+Audio\s*\()/.test(content)) {
      violations.push(`${normalized}: pages may not use browser transports directly`);
    }

    if (normalized.startsWith('src/features/assistant/tools/') && /from\s+['"]@\/agent(?:\/|['"])/.test(content)) {
      violations.push(`${normalized}: assistant tools may not depend on legacy agent modules`);
    }

    if (
      normalized.startsWith('src/features/assistant/tools/') &&
      !normalized.endsWith('/context.ts') &&
      !normalized.endsWith('/network/urlPolicy.ts') &&
      /\bfetch\s*\(/.test(content)
    ) {
      violations.push(`${normalized}: assistant tools must use the injected network policy helper`);
    }

    if (
      /from\s+['"]@\/(?:agent|components|hooks|utils\/appConfig|utils\/live2d|live2d)(?:\/|['"])/.test(content) ||
      /from\s+['"]@\/types\/(?:components|hooks|utils)(?:\/|['"])/.test(content)
    ) {
      violations.push(`${normalized}: obsolete root compatibility import is forbidden`);
    }

    if (normalized !== 'src/features/character-assistant/services/live2dRuntime.ts' && /@\/vendor\/live2d\//.test(content)) {
      violations.push(`${normalized}: only the Live2D runtime may import vendor internals`);
    }

    const importerFeature = featureName(file);
    const importPattern = /(?:import|export)\s+(?:type\s+)?(?:[^'"]+?\s+from\s+)?['"]([^'"]+)['"]/g;
    for (const match of content.matchAll(importPattern)) {
      const target = resolveAliasImport(file, match[1]);
      if (!target) continue;
      const targetNormalized = normalize(target);

      if (/^src\/(shared|ui|hooks|lib)\//.test(normalized) && /^src\/(app|pages|features)\//.test(targetNormalized)) {
        violations.push(`${normalized}: shared may not depend on ${targetNormalized}`);
      }

      const targetFeature = featureName(target);
      const isFeaturePublicEntry = targetFeature
        ? targetNormalized === `src/features/${targetFeature}` || targetNormalized === `src/features/${targetFeature}/index`
        : false;
      if (importerFeature && targetFeature && importerFeature !== targetFeature && !isFeaturePublicEntry) {
        violations.push(`${normalized}: feature internals may not import ${targetNormalized}`);
      }
    }
  }

  return violations.filter((violation) => !legacyAllowlist.has(violation));
}

describe('official module architecture', () => {
  test('routes compose final feature owners rather than owning their business and animation hooks', () => {
    for (const feature of ['content-config', 'daily-quote', 'character-assistant', 'personal-profile', 'site-content']) {
      expect(existsSync(join(sourceRoot, 'features', feature, 'index.ts')), feature).toBe(true);
    }
    for (const [route, page, feature] of [
      ['home', 'HomePage', 'site-content'],
      ['about', 'AboutPage', 'site-content'],
      ['products', 'ProductsPage', 'site-content'],
      ['contact', 'ContactPage', 'site-content'],
      ['me', 'MePage', 'personal-profile']
    ]) {
      const source = readFileSync(join(sourceRoot, 'pages', route, page + '.tsx'), 'utf8');
      expect(source).toContain('@/features/' + feature);
      expect(source).not.toMatch(/use\w+Config|useTypingEffect|useVideoMute/);
      expect(source).not.toMatch(/export\s*\{\s*default/);
      expect(existsSync(join(sourceRoot, 'pages', route, 'index.ts'))).toBe(false);
    }
    expect(existsSync(join(sourceRoot, 'pages/me/components')) && readdirSync(join(sourceRoot, 'pages/me/components')).length > 0).toBe(false);
    expect(existsSync(join(sourceRoot, 'shared/hooks/index.ts'))).toBe(false);
    expect(existsSync(join(sourceRoot, 'ui/components/Reveal.tsx'))).toBe(true);
    expect(existsSync(join(sourceRoot, 'hooks/useReveal.ts'))).toBe(true);
  });

  test('has no forbidden dependency or browser-boundary violations', () => {
    expect(findViolations()).toEqual([]);
  });
});
