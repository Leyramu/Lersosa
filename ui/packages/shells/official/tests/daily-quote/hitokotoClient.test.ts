import { describe, expect, test } from 'vite-plus/test';
import { fetchHitokoto, pickHitokotoFallback } from '../../src/features/daily-quote/services/hitokotoClient';

describe('hitokoto client', () => {
  test('normalizes hitokoto and text response shapes', async () => {
    const first = await fetchHitokoto('https://example.com/one', {
      fetcher: async () => Response.json({ hitokoto: '第一句', from: '来源一' })
    });
    const second = await fetchHitokoto('https://example.com/two', {
      fetcher: async () => Response.json({ text: '第二句' })
    });

    expect(first).toEqual({ text: '第一句', from: '来源一' });
    expect(second).toEqual({ text: '第二句', from: '' });
  });

  test('aborts requests after the timeout', async () => {
    let signal: AbortSignal | undefined;
    const request = fetchHitokoto('https://example.com/slow', {
      timeoutMs: 5,
      fetcher: async (_input, init) => {
        signal = init?.signal ?? undefined;
        await new Promise<void>((resolve) => signal?.addEventListener('abort', () => resolve()));
        throw new DOMException('Aborted', 'AbortError');
      }
    });

    await expect(request).rejects.toThrow();
    expect(signal?.aborted).toBe(true);
  });

  test('selects a deterministic local fallback', () => {
    const fallback = pickHitokotoFallback(
      [
        { text: '第一句', from: 'A' },
        { text: '第二句', from: 'B' }
      ],
      () => 0.75
    );

    expect(fallback).toEqual({ text: '第二句', from: 'B' });
  });
});
