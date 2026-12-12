import type { ComponentType } from 'react';
import type { ModuleFeature } from '@lersosa/contracts-microfrontend';
import { collectModuleFeatures } from '@lersosa/platform-web-runtime';
export type OssRouteLoader = () => Promise<{ default: ComponentType }>;
export const ossFeatures = collectModuleFeatures(
  import.meta.glob<{ feature: ModuleFeature<OssRouteLoader> }>('./features/*/index.ts', { eager: true })
);
export const ossRoutes = ossFeatures.routes;
