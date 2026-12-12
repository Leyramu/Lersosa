import type { ModuleFeature } from '@lersosa/contracts-microfrontend';
export const feature = {
  id: 'type',
  routes: [
    { component: 'stellar/type/index', loader: () => import('./pages/TypePage') },
    { component: 'stellar/type/typepage', loader: () => import('./pages/TypePage') }
  ]
} satisfies ModuleFeature;
