import { localeRegistrations } from './locales';
import type { MicroFrontendRemoteManifest, MicroFrontendSharedDependencies } from '@lersosa/contracts-microfrontend';
import { configureWebRemote, type WebRuntime } from '@lersosa/platform-web-runtime';
import { stellarRoutes, type StellarRouteLoader } from './routes';

export const stellarSharedDependencies = {
  react: {
    singleton: true,
    requiredVersion: '^19.2.8'
  },
  'react-dom': {
    singleton: true,
    requiredVersion: '^19.2.8'
  }
} satisfies MicroFrontendSharedDependencies;

export const stellarRemoteManifest = {
  name: '@lersosa/module-stellar',
  entry: '/remotes/stellar/remote.js',
  version: '1.0.0',
  routeResolution: 'remote-first',
  shared: stellarSharedDependencies,
  routes: stellarRoutes
} satisfies MicroFrontendRemoteManifest<StellarRouteLoader>;

export function configureStellarRemote(runtime: WebRuntime): () => void {
  return configureWebRemote(runtime, localeRegistrations);
}

export default stellarRemoteManifest;

export async function createFrontRemote(entry: string) {
  if (typeof document === 'undefined') throw new Error('Stellar research pages are available on Web only.');
  const { adaptStellarRemote } = await import('./host-adapters/front');
  return adaptStellarRemote({ stellarRemoteManifest, configureStellarRemote }, entry);
}
