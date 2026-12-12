import { describe, expect, test } from 'vite-plus/test';
import { evaluateMathExpression } from '../../src/features/assistant/tools/utility/calculator';

describe('safe calculator', () => {
  test('respects precedence and parentheses', () => {
    expect(evaluateMathExpression('2 + 3 * 4')).toBe(14);
    expect(evaluateMathExpression('(2 + 3) * 4')).toBe(20);
  });

  test('supports an allowlist of math functions', () => {
    expect(evaluateMathExpression('sqrt(16) + pow(2, 3)')).toBe(12);
    expect(evaluateMathExpression('round(sin(0))')).toBe(0);
  });

  test('rejects malformed expressions and code injection', () => {
    expect(() => evaluateMathExpression('2 +')).toThrow();
    expect(() => evaluateMathExpression('globalThis.alert(1)')).toThrow();
    expect(() => evaluateMathExpression('constructor.constructor("return 1")()')).toThrow();
  });
});
