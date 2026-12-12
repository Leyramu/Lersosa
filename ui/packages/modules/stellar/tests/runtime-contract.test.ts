import { describe, expect, test, vi } from 'vite-plus/test';

import { getWebRuntime, setWebRuntime } from '@lersosa/platform-web-runtime';
import { adaptStellarRemote } from '../src/host-adapters/front';

vi.mock('@lersosa/mobile-ui', () => ({ ClientState: () => null }));

import { readKnown } from '../src/features/known/api/knownApi';

describe('server stellar runtime contract', () => {
  test('routes stellar API calls through the injected request client', async () => {
    const calls: Array<{ method: string; url: string; payload?: unknown }> = [];

    const restore = setWebRuntime({
      request: {
        post: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ method: 'post', url, payload });
          return { data: { stellarKnowns: { rows: [{ id: '1', name: 'PSR' }], total: 1 } } } as T;
        },
        get: async <T = unknown>(url: string): Promise<T> => {
          calls.push({ method: 'get', url });
          return {} as T;
        },
        put: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ method: 'put', url, payload });
          return undefined as T;
        },
        delete: async <T = unknown>(url: string): Promise<T> => {
          calls.push({ method: 'delete', url });
          return undefined as T;
        }
      },
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });

    try {
      await expect(readKnown({ page: 1 })).resolves.toEqual({
        rows: [{ knownId: '1', name: 'PSR' }],
        total: 1
      });
      expect(calls).toHaveLength(1);
      expect(calls[0]).toMatchObject({
        method: 'post',
        url: '/stellar/known/graphql',
        payload: { query: expect.stringContaining('stellarKnowns('), variables: { page: 1, pageSize: 10 } }
      });
    } finally {
      restore();
    }
  });

  test('fails loudly when host runtime adapters are not configured', () => {
    const restore = setWebRuntime(undefined);

    try {
      expect(() => getWebRuntime()).toThrow('remote runtime has not been configured');
    } finally {
      restore();
    }
  });
});

describe('tenant stellar feature discovery', () => {
  const features = ['data', 'filter', 'screen', 'match', 'verify', 'discovery', 'history', 'known', 'type'];
  test.each([...features, 'all'])('omits absent %s routes', async (missing) => {
    const available = features.filter((feature) => missing !== 'all' && feature !== missing);
    const loader = vi.fn(async () => ({ default: () => null }));
    const adapted = adaptStellarRemote(
      {
        default: { name: '@lersosa/module-stellar', routes: available.map((feature) => ({ component: `stellar/${feature}/index`, loader })) },
        configureStellarRemote: () => () => {}
      },
      '/remote.js'
    );
    const routes = adapted.tenantRemoteManifest?.routes ?? [];
    expect(routes.map((route) => route.name)).toEqual(available.map((feature) => `stellar.${feature}`));
    expect(routes.map((route) => route.path)).toEqual(available.map((feature) => `/research/${feature}`));
    for (const route of routes) await route.loader();
    expect(loader).toHaveBeenCalledTimes(available.length);
  });
});
