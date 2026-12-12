import { describe, expect, test, vi } from 'vite-plus/test';
import { SpeechPlayer, type SpeechAudio } from '../../src/features/character-assistant/services/speechPlayer';

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}

function createAudio() {
  const audio: SpeechAudio = {
    onended: null,
    onerror: null,
    play: vi.fn(async () => {}),
    pause: vi.fn(() => {})
  };
  return audio;
}

describe('SpeechPlayer', () => {
  test('ignores a stale synthesis result after a newer task starts', async () => {
    const firstBlob = deferred<Blob>();
    const audios: SpeechAudio[] = [];
    const player = new SpeechPlayer({
      createAudio: () => {
        const audio = createAudio();
        audios.push(audio);
        return audio;
      },
      createObjectURL: () => 'blob:audio',
      revokeObjectURL: () => {}
    });

    const first = player.play(() => firstBlob.promise);
    const second = player.play(async () => new Blob(['second']));
    firstBlob.resolve(new Blob(['first']));
    await first;

    expect(audios).toHaveLength(1);
    audios[0].onended?.(new Event('ended'));
    await second;
  });

  test('releases audio and object URL after natural completion', async () => {
    const audio = createAudio();
    const revoke = vi.fn(() => {});
    const player = new SpeechPlayer({
      createAudio: () => audio,
      createObjectURL: () => 'blob:natural',
      revokeObjectURL: revoke
    });

    const playback = player.play(async () => new Blob(['audio']));
    await Promise.resolve();
    await Promise.resolve();
    audio.onended?.(new Event('ended'));
    await playback;

    expect(revoke).toHaveBeenCalledWith('blob:natural');
    expect(audio.onended).toBeNull();
    expect(audio.onerror).toBeNull();
  });

  test('cleans resources when audio playback fails', async () => {
    const audio = createAudio();
    audio.play = vi.fn(async () => {
      throw new Error('play failed');
    });
    const revoke = vi.fn(() => {});
    const player = new SpeechPlayer({
      createAudio: () => audio,
      createObjectURL: () => 'blob:failed',
      revokeObjectURL: revoke
    });

    await expect(player.play(async () => new Blob(['audio']))).rejects.toThrow('play failed');

    expect(revoke).toHaveBeenCalledWith('blob:failed');
    expect(audio.onended).toBeNull();
    expect(audio.onerror).toBeNull();
  });

  test('dispose aborts synthesis and releases active playback', async () => {
    let signal: AbortSignal | undefined;
    const player = new SpeechPlayer({
      createAudio,
      createObjectURL: () => 'blob:audio',
      revokeObjectURL: () => {}
    });
    const playback = player.play(async (currentSignal) => {
      signal = currentSignal;
      await new Promise<void>((resolve) => currentSignal.addEventListener('abort', () => resolve()));
      throw new DOMException('Aborted', 'AbortError');
    });

    player.dispose();
    await playback;

    expect(signal?.aborted).toBe(true);
    expect(player.isPlaying()).toBe(false);
  });
});
