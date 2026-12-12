import { describe, expect, test } from 'vite-plus/test';
import { selectFinalReplyForSpeech } from '../../src/features/character-assistant/model/agentSpeech';
import type { AgentChatMessage } from '../../src/features/assistant';

const assistant = (id: string, content: string, toolCalls?: AgentChatMessage['toolCalls']): AgentChatMessage => ({
  id,
  role: 'assistant',
  content,
  timestamp: '2026-06-18T00:00:00.000Z',
  toolCalls
});

describe('selectAssistantReplyForSpeech', () => {
  test('does not select a missing final reply', () => {
    expect(selectFinalReplyForSpeech(null, null)).toBeNull();
  });

  test('selects the explicit final reply', () => {
    expect(selectFinalReplyForSpeech(assistant('a1', '最终回答'), null)?.id).toBe('a1');
  });

  test('does not select a reply that was already spoken', () => {
    expect(selectFinalReplyForSpeech(assistant('a1', '最终回答'), 'a1')).toBeNull();
  });

  test('does not select an empty final reply', () => {
    expect(selectFinalReplyForSpeech(assistant('a1', '  '), null)).toBeNull();
  });
});
