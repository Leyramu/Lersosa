import { describe, expect, test } from 'vite-plus/test';
import { ossRemoteManifest } from '../src/remote';

describe('admin system storage remote manifest', () => {
  test('exposes storage routes only', () => {
    const components = ossRemoteManifest.routes.map((route) => route.component);
    expect(ossRemoteManifest.name).toBe('@lersosa/module-oss');
    expect(components).toContain('system/oss/index');
    expect(components).toContain('system/oss/config');
    expect(components).toContain('system/ossconfig/index');
    expect(components).not.toContain('system/tenant/index');
  });
});
