import { describe, expect, test, vi } from 'vite-plus/test';
import { createLive2DRuntime } from '../../src/features/character-assistant/services/live2dRuntime';

function canvas(): HTMLCanvasElement {
  return {
    clientWidth: 400,
    clientHeight: 600,
    width: 0,
    height: 0
  } as HTMLCanvasElement;
}

describe('Live2D runtime', () => {
  test('times out while waiting for Cubism Core', async () => {
    const runtime = createLive2DRuntime({
      isCoreReady: () => false,
      loadDelegate: async () => {
        throw new Error('delegate should not load');
      },
      setResourceFetcher: () => {},
      timeoutMs: 5,
      pollIntervalMs: 1
    });

    await expect(runtime.initialize(canvas())).rejects.toThrow('Cubism Core');
  });

  test('release is idempotent', async () => {
    const release = vi.fn(() => {});
    const runtime = createLive2DRuntime({
      isCoreReady: () => true,
      loadDelegate: async () => ({
        initialize: () => true,
        run: () => {},
        release,
        getLive2DManager: () => null
      }),
      setResourceFetcher: () => {}
    });
    await runtime.initialize(canvas());

    runtime.release();
    runtime.release();

    expect(release).toHaveBeenCalledTimes(1);
  });

  test('does not replace global fetch during initialization', async () => {
    const originalFetch = globalThis.fetch;
    const runtime = createLive2DRuntime({
      isCoreReady: () => true,
      loadDelegate: async () => ({
        initialize: () => true,
        run: () => {},
        release: () => {},
        getLive2DManager: () => null
      }),
      setResourceFetcher: () => {}
    });

    await runtime.initialize(canvas());

    expect(globalThis.fetch).toBe(originalFetch);
    runtime.release();
  });
});
