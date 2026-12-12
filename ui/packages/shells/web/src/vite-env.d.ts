/// <reference types='vite-plus/client' />

declare module '*.mp4' {
  const src: string;
  export default src;
}

interface ImportMetaEnv {
  readonly VITE_BUILD_COMPRESS?: string;
  readonly VITE_APP_BASE_API: string;
  readonly VITE_APP_BASE_PATH?: string;
  readonly VITE_APP_PORT?: string;
  readonly VITE_APP_HOST?: string;
  readonly VITE_APP_API_URL?: string;
  readonly VITE_APP_GITHUB_URL?: string;
  readonly VITE_APP_DOCS_URL?: string;
  readonly VITE_APP_HTTPS_KEY?: string;
  readonly VITE_APP_HTTPS_CERT?: string;
  readonly VITE_APP_HTTPS_CA?: string;
  readonly VITE_APP_PROXY_CLIENT_PASSPHRASE?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}

