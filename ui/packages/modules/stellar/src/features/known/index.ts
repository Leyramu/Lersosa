import type { ModuleFeature } from '@lersosa/contracts-microfrontend';
export const feature = {
  id: 'known',
  routes: [
    { component: 'stellar/known/index', loader: () => import('./pages/KnownPage') },
    { component: 'stellar/known/knownpage', loader: () => import('./pages/KnownPage') }
  ]
} satisfies ModuleFeature;
