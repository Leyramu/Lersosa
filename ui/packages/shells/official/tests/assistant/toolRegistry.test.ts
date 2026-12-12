import { describe, expect, test } from 'vite-plus/test';
import type { SessionMemory } from '../../src/features/assistant/model/types';
import type { ToolExecutionContext } from '../../src/features/assistant/tools/context';
import { findAssistantTool } from '../../src/features/assistant/tools/registry';

function createMemory(): SessionMemory {
  const values = new Map<string, string>();
  return {
    get: (key) => values.get(key),
    set: (key, value) => values.set(key, value),
    delete: (key) => values.delete(key),
    clear: () => values.clear(),
    entries: () => Array.from(values.entries())
  };
}

function createContext(overrides: Partial<ToolExecutionContext> = {}): ToolExecutionContext {
  return {
    memory: createMemory(),
    fetcher: async () => new Response('{}'),
    now: () => new Date('2026-06-18T12:34:56.000Z'),
    random: () => 0.25,
    fillRandomValues: (array) => {
      array.fill(0);
      return array;
    },
    ...overrides
  };
}

describe('assistant tool registry', () => {
  test('reverses text without splitting emoji or combining characters', async () => {
    const tool = findAssistantTool('text_process');
    expect(tool).toBeDefined();
    expect(await tool?.execute({ action: 'reverse', text: 'A👨‍👩‍👧‍👦e\u0301' }, createContext())).toEqual({
      action: 'reverse',
      result: 'e\u0301👨‍👩‍👧‍👦A'
    });
  });

  test('uses the session clock for the time tool', async () => {
    const tool = findAssistantTool('get_time');
    expect(tool).toBeDefined();

    const result = await tool?.execute({}, createContext());

    expect(result).toMatchObject({
      iso: '2026-06-18T12:34:56.000Z'
    });
  });

  test('uses the session random source for random interactions', async () => {
    const tool = findAssistantTool('random_fun');
    expect(tool).toBeDefined();

    const result = await tool?.execute(
      { action: 'coin' },
      createContext({
        random: () => 0.75
      })
    );

    expect(result).toMatchObject({
      action: 'coin',
      result: '反面'
    });
  });

  test('uses the injected secure random source for password generation', async () => {
    let fills = 0;
    const tool = findAssistantTool('generate_password');
    expect(tool).toBeDefined();

    const result = await tool?.execute(
      { length: 8 },
      createContext({
        fillRandomValues: (array) => {
          fills += 1;
          array.fill(0);
          return array;
        }
      })
    );

    expect(fills).toBeGreaterThan(0);
    expect(result).toMatchObject({ length: 8 });
  });
});
