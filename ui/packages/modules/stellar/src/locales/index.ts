import { stellarFeatures } from '../routes';
import { localeResources as common0 } from './shared';
import { localeResources as common1 } from './catalog';
export const localeRegistrations = [
  { owner: '@lersosa/module-stellar/shared', resources: common0 },
  { owner: '@lersosa/module-stellar/catalog', resources: common1 },
  ...stellarFeatures.locales
];
