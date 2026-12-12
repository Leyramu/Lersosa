import { localeRegistrations } from './locales';
import type { MicroFrontendRemoteManifest, MicroFrontendSharedDependencies } from '@lersosa/contracts-microfrontend';
import { configureWebRemote, type WebRuntime } from '@lersosa/platform-web-runtime';
import { ossRoutes, type OssRouteLoader } from './routes';

export const ossSharedDependencies = {
  react: { singleton: true, requiredVersion: '^19.2.8' },
  'react-dom': { singleton: true, requiredVersion: '^19.2.8' }
} satisfies MicroFrontendSharedDependencies;

export const ossRemoteManifest = {
  name: '@lersosa/module-oss',
  entry: '/remotes/oss/remote.js',
  version: '1.0.0',
  routeResolution: 'remote-first',
  shared: ossSharedDependencies,
  routes: ossRoutes
} satisfies MicroFrontendRemoteManifest<OssRouteLoader>;

export function configureOssRemote(runtime: WebRuntime): () => void {
  return configureWebRemote(runtime, localeRegistrations);
}

export default ossRemoteManifest;
