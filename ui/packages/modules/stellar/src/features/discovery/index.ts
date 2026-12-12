import type { ModuleFeature } from '@lersosa/contracts-microfrontend';
import { localeResources } from './locales';
export const feature = {
  id: 'discovery',
  routes: [
    { component: 'stellar/discovery/index', loader: () => import('./pages/DiscoveryPage') },
    { component: 'stellar/discovery/discoverypage', loader: () => import('./pages/DiscoveryPage') }
  ],
  locales: [{ owner: '@lersosa/module-stellar/discovery', resources: localeResources }]
} satisfies ModuleFeature;
