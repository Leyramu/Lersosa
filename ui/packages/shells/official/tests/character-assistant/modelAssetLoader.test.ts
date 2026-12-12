import { describe, expect, test, vi } from 'vite-plus/test';
import { createModelAssetLoader } from '../../src/features/character-assistant/services/modelAssetLoader';

describe('model asset loader', () => {
  test('keeps relative model resources and absolute public assets on their original transport paths', async () => {
    const requested: string[] = [];
    const loader = createModelAssetLoader({
      fetcher: async (input) => {
        requested.push(input instanceof Request ? input.url : input.toString());
        return new Response(new Uint8Array([1]));
      },
      decrypt: async (buffer) => buffer
    });
    await loader.fetch('./models/YaDianNa/YaDianNa.model3.json');
    await loader.fetch('/live2d/live2dcubismcore.min.js');
    await loader.fetch('/models/YaDianNa/YaDianNa.model3.json.enc');
    expect(requested).toEqual([
      './models/YaDianNa/YaDianNa.model3.json.enc',
      '/live2d/live2dcubismcore.min.js',
      '/models/YaDianNa/YaDianNa.model3.json.enc'
    ]);
  });

  test('root model URLs keep working when the page opens through a deep route', async () => {
    const requested: string[] = [];
    const loader = createModelAssetLoader({
      fetcher: async (input) => {
        requested.push(input instanceof Request ? input.url : input.toString());
        return new Response(new Uint8Array([1]));
      },
      decrypt: async (buffer) => buffer
    });
    await loader.fetch(new URL('/models/YaDianNa/YaDianNa.model3.json', 'https://official.example/me/details'));
    expect(requested).toEqual(['https://official.example/models/YaDianNa/YaDianNa.model3.json.enc']);
  });

  test('fetches encrypted model resources and returns decrypted bytes', async () => {
    const requested: string[] = [];
    const loader = createModelAssetLoader({
      fetcher: async (input) => {
        requested.push(input instanceof Request ? input.url : input.toString());
        return new Response(new Uint8Array([9, 9, 9]));
      },
      decrypt: async () => new Uint8Array([1, 2, 3]).buffer,
      createObjectURL: () => 'blob:model',
      revokeObjectURL: () => {}
    });

    const response = await loader.fetch('/models/eve/model3.json');

    expect(requested).toEqual(['/models/eve/model3.json.enc']);
    expect(Array.from(new Uint8Array(await response.arrayBuffer()))).toEqual([1, 2, 3]);
  });

  test('surfaces decryption failures', async () => {
    const loader = createModelAssetLoader({
      fetcher: async () => new Response(new Uint8Array([9])),
      decrypt: async () => {
        throw new Error('invalid asset');
      },
      createObjectURL: () => 'blob:model',
      revokeObjectURL: () => {}
    });

    await expect(loader.fetch('/models/eve/model3.json')).rejects.toThrow('invalid asset');
  });

  test('releases every object URL on dispose', async () => {
    const revoke = vi.fn(() => {});
    let nextUrl = 0;
    const loader = createModelAssetLoader({
      fetcher: async () => new Response(new Uint8Array([1])),
      decrypt: async (buffer) => buffer,
      createObjectURL: () => `blob:model-${++nextUrl}`,
      revokeObjectURL: revoke
    });
    await loader.createObjectUrl('/models/eve/a.png');
    await loader.createObjectUrl('/models/eve/b.png');

    loader.dispose();

    expect(revoke).toHaveBeenCalledTimes(2);
    expect(revoke).toHaveBeenCalledWith('blob:model-1');
    expect(revoke).toHaveBeenCalledWith('blob:model-2');
  });
});
