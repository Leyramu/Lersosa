import { describe, expect, test } from 'vite-plus/test';
import { base64ToBytes, mergeByteChunks, pcm16ToWav } from '../../src/features/character-assistant/services/pcm';

describe('speech PCM helpers', () => {
  test('decodes and merges base64 PCM chunks', () => {
    const merged = mergeByteChunks([base64ToBytes('AQI='), base64ToBytes('AwQ=')]);

    expect(Array.from(merged)).toEqual([1, 2, 3, 4]);
  });

  test('writes a valid mono PCM16 WAV header', async () => {
    const blob = pcm16ToWav(new Uint8Array([1, 2, 3, 4]), 24_000);
    const bytes = new Uint8Array(await blob.arrayBuffer());
    const text = (start: number, end: number) => String.fromCharCode(...bytes.slice(start, end));
    const view = new DataView(bytes.buffer);

    expect(text(0, 4)).toBe('RIFF');
    expect(text(8, 12)).toBe('WAVE');
    expect(text(36, 40)).toBe('data');
    expect(view.getUint32(24, true)).toBe(24_000);
    expect(view.getUint32(40, true)).toBe(4);
    expect(Array.from(bytes.slice(44))).toEqual([1, 2, 3, 4]);
  });
});
