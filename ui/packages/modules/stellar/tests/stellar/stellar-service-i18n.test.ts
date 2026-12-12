import { useKnownManagement } from '../../src/features/known/hooks/useKnownManagement';
import { table } from '../../src/features/known/model/resourceTable';
import type * as ReactModule from 'react';
import { expect, test, vi } from 'vite-plus/test';
import { setWebRuntime } from '@lersosa/platform-web-runtime';

vi.mock('react', async (original) => ({
  ...(await original<typeof ReactModule>()),
  useState: <T>(initial: T) => [initial, vi.fn()],
  useCallback: <T>(fn: T) => fn,
  useMemo: <T>(fn: () => T) => fn(),
  useContext: () => ({}),
  useEffect: vi.fn()
}));
vi.mock('antd', () => ({ Modal: { confirm: vi.fn() }, message: { success: vi.fn() } }));

test('the catalog hook translates every table and column label through the host locale', () => {
  const request = vi.fn(),
    t = (key: string) => 'translated:' + key;
  const restore = setWebRuntime({ request: { post: request } as never, t, useLocale: () => ({ t }) });
  try {
    const { currentTable } = useKnownManagement();
    expect(currentTable?.resource).toBe('known');
    expect(currentTable?.label).toBe(t(table.label));
    expect(currentTable?.columns.map((column) => column.label)).toEqual(table.columns.map((column) => t(column.label)));
    expect(request).not.toHaveBeenCalled();
  } finally {
    restore();
  }
});
