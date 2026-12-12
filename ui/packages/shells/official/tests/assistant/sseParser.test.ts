import { describe, expect, test } from 'vite-plus/test';
import { collectSSEData } from '../../src/features/assistant/services/sseParser';

function streamFrom(chunks: string[]): ReadableStream<Uint8Array> {
  const encoder = new TextEncoder();
  return new ReadableStream({
    start(controller) {
      chunks.forEach((chunk) => controller.enqueue(encoder.encode(chunk)));
      controller.close();
    }
  });
}

describe('assistant SSE parser', () => {
  test('parses events split across transport chunks', async () => {
    const events = await collectSSEData(
      streamFrom(['data: {"choices":[{"delta":{"content":"你"}}]}\n', '\ndata: {"choices":[{"delta":{"content":"好"}}]}\n\n'])
    );

    expect(events).toHaveLength(2);
    expect(events[0]).toContain('"你"');
    expect(events[1]).toContain('"好"');
  });

  test('flushes a trailing event without a final blank line', async () => {
    const events = await collectSSEData(streamFrom(['data: {"choices":[{"delta":{"content":"完成"}}]}']));

    expect(events).toEqual(['{"choices":[{"delta":{"content":"完成"}}]}']);
  });

  test('stops at the done marker', async () => {
    const events = await collectSSEData(streamFrom(['data: {"value":1}\n\ndata: [DONE]\n\ndata: {"value":2}\n\n']));

    expect(events).toEqual(['{"value":1}']);
  });
});
