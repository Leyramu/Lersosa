import { describe, expect, test } from 'vite-plus/test';

import { getWebRuntime, setWebRuntime } from '@lersosa/platform-web-runtime';
import { modifyOssconfig, removeOssconfig, saveOssconfig } from '../src/features/ossconfig/api/ossconfigApi';

describe('server system runtime contract', () => {
  test('fails loudly when host runtime adapters are not configured', () => {
    const restore = setWebRuntime(undefined);

    try {
      expect(() => getWebRuntime()).toThrow('remote runtime has not been configured');
    } finally {
      restore();
    }
  });

  test('serializes OSS config save fields with GraphQL input names', async () => {
    const calls: Array<{ url: string; payload?: unknown }> = [];
    const restore = setWebRuntime({
      request: {
        post: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ url, payload });
          return { data: {} } as T;
        },
        get: async <T = unknown>(): Promise<T> => ({}) as T,
        put: async <T = unknown>(): Promise<T> => undefined as T,
        delete: async <T = unknown>(): Promise<T> => undefined as T
      },
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });

    try {
      await saveOssconfig({
        ossConfigId: '2011654592521196',
        configKey: 'browser-fixture',
        accessPolicy: 'public'
      });
      expect(calls[0]).toMatchObject({
        url: '/resource/ossconfig/graphql',
        payload: {
          query: expect.stringContaining('saveOssConfig('),
          variables: { input: { id: '2011654592521196', configKey: 'browser-fixture', accessPolicy: 'public' } }
        }
      });
    } finally {
      restore();
    }
  });

  test('serializes OSS config modify ID and fields with GraphQL input names', async () => {
    const calls: Array<{ url: string; payload?: unknown }> = [];
    const restore = setWebRuntime({
      request: {
        post: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ url, payload });
          return { data: {} } as T;
        },
        get: async <T = unknown>(): Promise<T> => ({}) as T,
        put: async <T = unknown>(): Promise<T> => undefined as T,
        delete: async <T = unknown>(): Promise<T> => undefined as T
      },
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });

    try {
      await modifyOssconfig('2011654592521196', {
        configKey: 'browser-fixture',
        accessPolicy: 'public'
      });
      expect(calls[0]).toMatchObject({
        url: '/resource/ossconfig/graphql',
        payload: {
          query: expect.stringContaining('modifyOssConfig('),
          variables: { input: { id: '2011654592521196', configKey: 'browser-fixture', accessPolicy: 'public' } }
        }
      });
    } finally {
      restore();
    }
  });

  test('serializes OSS config removal IDs with GraphQL input names', async () => {
    const calls: Array<{ url: string; payload?: unknown }> = [];
    const restore = setWebRuntime({
      request: {
        post: async <T = unknown>(url: string, payload?: unknown): Promise<T> => {
          calls.push({ url, payload });
          return { data: { removeOssConfigs: true } } as T;
        },
        get: async <T = unknown>(): Promise<T> => ({}) as T,
        put: async <T = unknown>(): Promise<T> => undefined as T,
        delete: async <T = unknown>(): Promise<T> => undefined as T
      },
      t: (key) => key,
      useLocale: () => ({ t: (key) => key })
    });

    try {
      await removeOssconfig('2011654592521196');
      expect(calls[0]).toMatchObject({
        url: '/resource/ossconfig/graphql',
        payload: { query: expect.stringContaining('removeOssConfigs('), variables: { ids: ['2011654592521196'] } }
      });
    } finally {
      restore();
    }
  });
});
