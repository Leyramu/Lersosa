import { describe, expect, test } from 'vite-plus/test';
import { AgentSession } from '../../src/features/assistant/model/session';
import type { AgentRunner, AgentRunnerResult } from '../../src/features/assistant/model/types';

describe('AgentSession', () => {
  test('publishes an explicit final reply after a completed run', async () => {
    const result: AgentRunnerResult = {
      messages: [
        {
          id: 'assistant-1',
          role: 'assistant',
          content: '最终回答',
          timestamp: '2026-06-18T00:00:00.000Z'
        }
      ],
      finalReply: {
        id: 'assistant-1',
        role: 'assistant',
        content: '最终回答',
        timestamp: '2026-06-18T00:00:00.000Z'
      }
    };
    const runner: AgentRunner = {
      run: async () => result
    };
    const session = new AgentSession(runner);

    await session.send('你好');

    expect(session.getSnapshot().finalReply?.content).toBe('最终回答');
    expect(session.getSnapshot().status).toBe('ready');
  });

  test('aborts an active run when disposed', async () => {
    let signal: AbortSignal | undefined;
    const runner: AgentRunner = {
      run: async (_content, _history, currentSignal) => {
        signal = currentSignal;
        await new Promise<void>((resolve) => currentSignal.addEventListener('abort', () => resolve()));
        throw new DOMException('Aborted', 'AbortError');
      }
    };
    const session = new AgentSession(runner);
    const pending = session.send('你好');

    session.dispose();
    await pending;

    expect(signal?.aborted).toBe(true);
    expect(session.getSnapshot().status).toBe('ready');
  });

  test('keeps session-owned memory isolated', () => {
    const runner: AgentRunner = {
      run: async () => ({ messages: [], finalReply: null })
    };
    const first = new AgentSession(runner);
    const second = new AgentSession(runner);

    first.memory.set('name', '墨雨');

    expect(first.memory.get('name')).toBe('墨雨');
    expect(second.memory.get('name')).toBeUndefined();
  });
});
