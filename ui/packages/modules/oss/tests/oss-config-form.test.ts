import { describe, expect, test } from 'vite-plus/test';
import { ossProtocol } from '../src/features/ossconfig/model/resourceDefinition';
import { getOssConfigTable } from '../src/features/ossconfig/model/resourceTable';

describe('OSS configuration form', () => {
  test('uses dictionary metadata for policies and boolean fields', () => {
    const table = getOssConfigTable((key) => key);
    expect(table.columns.find((column) => column.name === 'access_policy')?.dict_type).toBe('sys_oss_access_policy');
    expect(table.columns.find((column) => column.name === 'is_default')?.kind).toBe('bool');
  });
  test('renders HTTPS from the backend boolean string form value', () => {
    expect(ossProtocol('true')).toBe('https://');
    expect(ossProtocol('false')).toBe('http://');
  });
});
