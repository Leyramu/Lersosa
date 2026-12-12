import { useState, useSyncExternalStore, type CSSProperties, type ComponentType } from 'react';
import { ClientState } from '@lersosa/mobile-ui';
import { App, ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import { createInstance } from 'i18next';
import type { ComponentRemoteManifest, TenantRuntime, TenantRemoteManifest } from '@lersosa/contracts-microfrontend';
import type { TenantRemoteClientContext } from '@lersosa/platform-mobile-runtime';
import './stellar.scss';

type Loader = () => Promise<{ default: ComponentType }>;
type LocaleResources = Record<string, Record<string, unknown>>;
type Runtime = {
  request: TenantRemoteClientContext['request'];
  getCurrentUserId(): string;
  t(key: string, options?: Record<string, unknown>): string;
  useLocale(): { t: Runtime['t'] };
  localization: { registerResources(owner: string, resources: LocaleResources): () => void };
};
type StellarModule = {
  default?: ComponentRemoteManifest<Loader>;
  stellarRemoteManifest?: ComponentRemoteManifest<Loader>;
  configureStellarRemote(runtime: Runtime): () => void;
};
export type TenantModule<T> = {
  default?: TenantRemoteManifest<T>;
  tenantRemoteManifest?: TenantRemoteManifest<T>;
  configureTenantRemote?: (runtime: TenantRuntime & { client?: TenantRemoteClientContext }) => void | (() => void);
};

export function adaptStellarRemote(module: unknown, entry: string): TenantModule<Loader> {
  const remote = module as StellarModule;
  const manifest = remote.stellarRemoteManifest || remote.default;
  if (manifest?.name !== '@lersosa/module-stellar' || typeof remote.configureStellarRemote !== 'function')
    throw new Error('The stellar remote public contract is unavailable.');
  let client: TenantRemoteClientContext | undefined;
  let active = false,
    failure = '';
  const listeners = new Set<() => void>();
  const setFailure = (value: string) => {
    failure = value;
    listeners.forEach((listener) => listener());
  };
  const wrapRequest = <T,>(operation: () => Promise<T>): Promise<T> =>
    operation().catch((error) => {
      if (active && !(error && typeof error === 'object' && error.unauthorized))
        setFailure(error instanceof Error ? error.message : '服务请求失败，请重试。');
      // The original remote does not catch resource rejections. Suspend this obsolete
      // operation while the Tenant boundary shows an error or closes the page.
      return new Promise<T>(() => {});
    });
  return {
    configureTenantRemote(runtime) {
      if (!runtime.client) throw new Error('The tenant client context is unavailable.');
      client = runtime.client;
      const configuredClient = client;
      active = true;
      setFailure('');
      const i18n = createInstance(),
        owners = ['translation'];
      void i18n.init({
        lng: 'zh-CN',
        initAsync: false,
        interpolation: { escapeValue: false },
        resources: {
          'zh-CN': {
            translation: {
              common: {
                add: '新增',
                delete: '删除',
                search: '搜索',
                reset: '重置',
                cancel: '取消',
                createTime: '创建时间',
                operation: '操作',
                detail: '详情',
                next: '下一个',
                previous: '上一个',
                refresh: '刷新',
                stage: '阶段',
                status: '状态',
                stellarDetail: '星体详情',
                type: '类型'
              }
            }
          }
        }
      });
      const registerResources = (owner: string, resources: LocaleResources) => {
        for (const [language, words] of Object.entries(resources)) i18n.addResourceBundle(language, owner, words);
        owners.push(owner);
        return () => {
          i18n.removeResourceBundle('zh-CN', owner);
          const index = owners.indexOf(owner);
          if (index >= 0) owners.splice(index, 1);
        };
      };
      const t: Runtime['t'] = (key, options) => String(i18n.t(key, { ...options, ns: owners }));
      const request: Runtime['request'] = {
        get: (url, options) => wrapRequest(() => configuredClient.request.get(url, options)),
        post: (url, payload, options) => wrapRequest(() => configuredClient.request.post(url, payload, options)),
        put: (url, payload, options) => wrapRequest(() => configuredClient.request.put(url, payload, options)),
        delete: (url) => wrapRequest(() => configuredClient.request.delete(url))
      };
      const cleanup = remote.configureStellarRemote({
        request,
        getCurrentUserId: () => configuredClient.getCurrentUserId(),
        t,
        useLocale: () => ({ t }),
        localization: { registerResources }
      });
      const stylesheet = document.createElement('link');
      stylesheet.rel = 'stylesheet';
      stylesheet.href = new URL('./admin-stellar.css', new URL(entry, document.baseURI)).href;
      document.head.appendChild(stylesheet);
      let released = false;
      return () => {
        if (released) return;
        released = true;
        active = false;
        cleanup();
        stylesheet.remove();
        listeners.clear();
        client = undefined;
      };
    },
    tenantRemoteManifest: {
      name: manifest.name,
      entry,
      tenantScope: 'client-profile',
      capabilities: ['stellar.research'],
      shared: manifest.shared,
      routes: manifest.routes
        .filter((route) => /^stellar\/[^/]+\/index$/.test(route.component))
        .map((route) => {
          const page = route.component.split('/')[1];
          return {
            name: `stellar.${page}`,
            path: `/research/${page}`,
            loader: async () => {
              const { default: Page } = await route.loader();
              return {
                default: function TenantStellarPage() {
                  const error = useSyncExternalStore(
                    (listener) => {
                      listeners.add(listener);
                      return () => {
                        listeners.delete(listener);
                      };
                    },
                    () => failure,
                    () => failure
                  );
                  const [attempt, setAttempt] = useState(0);
                  const color = client?.primaryColor || '#3153a4';
                  return error ? (
                    <ClientState
                      title="服务请求失败"
                      description={error}
                      action="重新加载服务"
                      onAction={() => {
                        setFailure('');
                        setAttempt((value) => value + 1);
                      }}
                    />
                  ) : (
                    <ConfigProvider locale={zhCN} theme={{ token: { colorPrimary: color } }}>
                      <App className="module-stellar tenant-research" style={{ '--color-primary': color } as CSSProperties}>
                        <Page key={attempt} />
                      </App>
                    </ConfigProvider>
                  );
                }
              };
            }
          };
        })
    }
  };
}
