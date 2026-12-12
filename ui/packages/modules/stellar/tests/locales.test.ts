import { expect, test, vi } from 'vite-plus/test';
import { configureStellarRemote } from '../src/remote';
import type { WebRuntime } from '@lersosa/platform-web-runtime';

test('registers owned bilingual resources and releases each configuration once', () => {
  const releases: ReturnType<typeof vi.fn>[] = [];
  const registerResources = vi.fn((_owner: string, resources: Record<string, Record<string, unknown>>) => {
    const flatten = (value: Record<string, unknown>, prefix = ''): string[] =>
      Object.entries(value).flatMap(([name, item]) => {
        const key = prefix ? prefix + '.' + name : name;
        return item && typeof item === 'object' ? flatten(item as Record<string, unknown>, key) : [key];
      });
    expect(flatten(resources['zh-CN']).sort()).toEqual(flatten(resources['en-US']).sort());
    const release = vi.fn();
    releases.push(release);
    return release;
  });
  const runtime = {
    localization: { registerResources },
    request: { post: vi.fn(), get: vi.fn(), put: vi.fn(), delete: vi.fn() },
    t: (key: string) => key,
    useLocale: () => ({ t: (key: string) => key })
  } as WebRuntime;
  const first = configureStellarRemote(runtime);
  expect(registerResources.mock.calls.length).toBeGreaterThan(0);
  const count = registerResources.mock.calls.length;
  expect(new Set(registerResources.mock.calls.map(([owner]) => owner)).size).toBe(count);
  expect(registerResources.mock.calls.every(([owner]) => owner.startsWith('@lersosa/module-stellar/'))).toBe(true);
  const second = configureStellarRemote(runtime);
  expect(registerResources).toHaveBeenCalledTimes(count * 2);
  second();
  first();
  first();
  for (const release of releases) expect(release).toHaveBeenCalledTimes(1);
});
