import type { ModuleFeature } from '@lersosa/contracts-microfrontend';
import { localeResources } from './locales';
export const feature = {
  id: 'history',
  routes: [
    { component: 'stellar/history/index', loader: () => import('./pages/HistoryPage') },
    { component: 'stellar/history/historypage', loader: () => import('./pages/HistoryPage') }
  ],
  locales: [{ owner: '@lersosa/module-stellar/history', resources: localeResources }]
} satisfies ModuleFeature;
