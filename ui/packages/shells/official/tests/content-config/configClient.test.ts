import { describe, expect, test, vi } from 'vite-plus/test';
import { createConfigClient } from '../../src/features/content-config/services/configClient';

function validConfig() {
  return {
    home: {},
    products: {},
    about: {},
    contact: {},
    me: {
      avatar: { src: '__ASSET:avatar.webp__' }
    }
  };
}

describe('site config client', () => {
  test('loads and caches the site config once', async () => {
    const fetcher = vi.fn(async () => new Response(JSON.stringify(validConfig())));
    const client = createConfigClient({ fetcher, env: {} });

    await client.load('zh-CN');
    await client.load('zh-CN');

    expect(fetcher).toHaveBeenCalledTimes(1);
  });

  test('rejects a config without required page sections', async () => {
    const client = createConfigClient({
      fetcher: async () => new Response(JSON.stringify({ home: {} })),
      env: {}
    });

    await expect(client.load('zh-CN')).rejects.toThrow('Invalid site config');
  });

  test('resolves registered asset placeholders', async () => {
    const client = createConfigClient({
      fetcher: async () => new Response(JSON.stringify(validConfig())),
      env: {}
    });
    client.registerAsset('avatar.webp', '/assets/avatar.hash.webp');

    const config = await client.load('zh-CN');

    expect(config.me.avatar.src).toBe('/assets/avatar.hash.webp');
  });

  test('overrides public AI and TTS keys from the build environment', async () => {
    const payload = {
      ...validConfig(),
      ai: {
        apiUrl: 'https://example.com/chat',
        apiKey: '',
        model: 'model',
        tts: {
          enabled: true,
          apiUrl: 'https://example.com/tts',
          apiKey: '',
          model: 'tts-model',
          voice: 'voice'
        }
      }
    };
    const client = createConfigClient({
      fetcher: async () => new Response(JSON.stringify(payload)),
      env: {
        VITE_AI_API_KEY: 'public-ai-key',
        VITE_TTS_API_KEY: 'public-tts-key'
      }
    });

    const config = await client.load('zh-CN');

    expect(config.ai?.apiKey).toBe('public-ai-key');
    expect(config.ai?.tts?.apiKey).toBe('public-tts-key');
  });
});
