import { createWebRemoteViteConfig } from '@lersosa/tooling-vite';

export default createWebRemoteViteConfig({
  rootDir: import.meta.dirname,
  external: ['react', 'react-dom', '@lersosa/contracts-microfrontend', '@lersosa/mobile-ui', '@lersosa/platform-mobile-runtime']
});
