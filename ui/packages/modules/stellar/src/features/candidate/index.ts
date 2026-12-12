import { createElement } from 'react';
import type { ModuleFeature } from '@lersosa/contracts-microfrontend';
import { localeResources } from './locales';
const queue = (mode: 'filter' | 'screen' | 'match' | 'verify') => async () => {
  const { default: Page } = await import('./pages/CandidateQueuePage');
  return { default: () => createElement(Page, { mode }) };
};
const pages = {
  data: () => import('./pages/CandidatePage'),
  filter: queue('filter'),
  screen: queue('screen'),
  match: queue('match'),
  verify: queue('verify')
};
export const feature = {
  id: 'candidate',
  routes: Object.entries(pages).flatMap(([page, loader]) => [
    { component: `stellar/${page}/index`, loader },
    { component: `stellar/${page}/${page}page`, loader }
  ]),
  locales: [{ owner: '@lersosa/module-stellar/candidate', resources: localeResources }]
} satisfies ModuleFeature;
