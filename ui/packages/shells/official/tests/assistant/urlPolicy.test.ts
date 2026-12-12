import { describe, expect, test } from 'vite-plus/test';
import { validateExternalUrl } from '../../src/features/assistant/tools/network/urlPolicy';

describe('assistant network URL policy', () => {
  test('allows ordinary HTTPS URLs', () => {
    expect(validateExternalUrl('https://example.com/path').href).toBe('https://example.com/path');
  });

  test('rejects unsafe protocols and embedded credentials', () => {
    expect(() => validateExternalUrl('file:///etc/passwd')).toThrow();
    expect(() => validateExternalUrl('data:text/plain,hello')).toThrow();
    expect(() => validateExternalUrl('https://user:pass@example.com')).toThrow();
  });

  test('rejects localhost, loopback and private IPv4 targets', () => {
    expect(() => validateExternalUrl('http://localhost:3000')).toThrow();
    expect(() => validateExternalUrl('http://127.0.0.1')).toThrow();
    expect(() => validateExternalUrl('http://10.0.0.1')).toThrow();
    expect(() => validateExternalUrl('http://172.16.0.1')).toThrow();
    expect(() => validateExternalUrl('http://192.168.1.1')).toThrow();
    expect(() => validateExternalUrl('http://169.254.1.1')).toThrow();
  });

  test('rejects loopback and private IPv6 targets', () => {
    expect(() => validateExternalUrl('http://[::1]')).toThrow();
    expect(() => validateExternalUrl('http://[fc00::1]')).toThrow();
    expect(() => validateExternalUrl('http://[fe80::1]')).toThrow();
  });
});
