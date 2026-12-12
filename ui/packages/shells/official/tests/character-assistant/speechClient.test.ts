import { describe, expect, test } from 'vite-plus/test';
import { createSpeechClient } from '../../src/features/character-assistant/services/speechClient';

function sseResponse(chunks: string[]): Response {
  const encoder = new TextEncoder();
  return new Response(
    new ReadableStream({
      start(controller) {
        chunks.forEach((chunk) => controller.enqueue(encoder.encode(chunk)));
        controller.close();
      }
    }),
    { status: 200 }
  );
}

describe('speech client', () => {
  test('extracts audio from split SSE frames and flushes a trailing frame', async () => {
    const fetcher = async (): Promise<Response> =>
      sseResponse(['data: {"choices":[{"delta":{"audio":{"da', 'ta":"AQI="}}}]}\n\n', 'data: {"choices":[{"delta":{"audio":{"data":"AwQ="}}}]}']);
    const client = createSpeechClient({
      apiUrl: 'https://example.com/tts',
      apiKey: 'test-key',
      model: 'test-model',
      voice: 'test-voice',
      fetcher
    });

    const blob = await client.synthesize('你好', new AbortController().signal);
    const bytes = new Uint8Array(await blob.arrayBuffer());

    expect(Array.from(bytes.slice(44))).toEqual([1, 2, 3, 4]);
  });

  test('rejects a successful response with no audio data', async () => {
    const client = createSpeechClient({
      apiUrl: 'https://example.com/tts',
      apiKey: 'test-key',
      model: 'test-model',
      voice: 'test-voice',
      fetcher: async () => sseResponse(['data: [DONE]\n\n'])
    });

    await expect(client.synthesize('你好', new AbortController().signal)).rejects.toThrow('No audio data received');
  });
});
