import { defineConfig, lazyPlugins } from 'vite-plus';
import { createFrontendPlugins, createIconCachePlugin } from '@lersosa/tooling-vite/plugins';
import { createFrontendBuildConfig, loadFrontendEnv } from '@lersosa/tooling-vite';
import path from 'path';
import fs from 'fs';
import { minifyPublicJsonFiles } from './vite/plugins/public-minifier';

function createHttpsOptions(rootDir: string, env: Record<string, string | undefined>) {
  return {
    ca: fs.readFileSync(path.resolve(rootDir, 'certs/lersosa-ca-cert.pem')),
    cert: fs.readFileSync(path.resolve(rootDir, 'certs/lersosa-official-server-cert.pem')),
    key: fs.readFileSync(path.resolve(rootDir, 'certs/lersosa-official-server-key.pem')),
    passphrase: env.VITE_TLS_KEY_PASSPHRASE
  };
}

// https://vite.dev/config/
export default defineConfig(({ mode, command }) => {
  const rootDir = import.meta.dirname;
  const env = loadFrontendEnv(rootDir, rootDir, mode, process.env);
  const frontendBuild = createFrontendBuildConfig(mode);
  const buildOutput = frontendBuild.rolldownOptions?.output;
  const useDevHttps = env.VITE_APP_DEV_HTTPS === 'true';

  return {
    run: {
      tasks: {
        compile: {
          command: 'tsc -b --force',
          dependsOn: ['bundle'],
          cache: {
            input: [{ auto: true }, { pattern: '!tmp/**', base: 'workspace' }, '!*.config.d.ts', '!vite/**/*.d.ts'],
            output: ['*.config.d.ts', 'vite/**/*.d.ts']
          }
        },
        bundle: {
          command: 'vp build',
          cache: {
            env: ['VITE_*'],
            output: ['dist/**', 'src/app/generated/auto-imports.d.ts'],
            input: [
              { auto: true },
              { pattern: 'packages/tooling/vite/src/**', base: 'workspace' },
              { pattern: '!tmp/**', base: 'workspace' },
              '!dist/**',
              '!*.config.d.ts',
              '!vite/**/*.d.ts',
              '!src/app/generated/auto-imports.d.ts'
            ]
          }
        }
      }
    },
    base: env.VITE_APP_BASE_PATH || '/',
    cacheDir: '../../../tmp/vite-cache/official-web',

    resolve: {
      alias: {
        '@': path.resolve(rootDir, './src')
      },
      extensions: ['.mjs', '.js', '.ts', '.jsx', '.tsx', '.json']
    },

    plugins: [
      createIconCachePlugin(),
      lazyPlugins(() =>
        createFrontendPlugins({
          rootDir,
          sourceRoot: rootDir,
          command,
          entry: 'src/main.tsx',
          target: 'shell',
          autoImports: ['react', 'react-router-dom'],
          mode,
          compress: env.VITE_BUILD_COMPRESS,
          dtsPath: path.resolve(rootDir, 'src/app/generated/auto-imports.d.ts'),
          beforeCompress: async (outDir) => {
            minifyPublicJsonFiles(outDir);
          }
        })
      )
    ].filter(Boolean),

    server: {
      host: '0.0.0.0',
      port: Number(env.VITE_APP_PORT) || 3100,
      strictPort: false,
      open: false,
      hmr: {
        protocol: useDevHttps ? 'wss' : 'ws',
        host: env.VITE_HMR_HOST || 'localhost',
        port: Number(env.VITE_HMR_PORT) || Number(env.VITE_APP_PORT) || 3100
      },
      https: useDevHttps ? createHttpsOptions(rootDir, env) : undefined
    },

    preview: {
      host: '0.0.0.0',
      port: Number(env.VITE_APP_PORT) || 3100,
      hmr: {
        protocol: 'wss',
        host: env.VITE_HMR_HOST || 'localhost',
        port: Number(env.VITE_HMR_PORT) || Number(env.VITE_APP_PORT) || 3100
      },
      https: createHttpsOptions(rootDir, env)
    },

    css: {
      preprocessorOptions: {
        scss: {
          silenceDeprecations: ['legacy-js-api']
        }
      }
    },

    build: {
      outDir: 'dist',
      ...frontendBuild,
      rolldownOptions: {
        output: {
          ...(Array.isArray(buildOutput) ? buildOutput[0] : buildOutput),
          manualChunks(id) {
            if (id.includes('node_modules')) {
              if (id.includes('react') || id.includes('react-dom')) {
                return 'vendor';
              }
              if (id.includes('react-router')) {
                return 'router';
              }
              if (id.includes('antd') || id.includes('@ant-design')) {
                return 'ui';
              }
            }
          }
        }
      },
      chunkSizeWarningLimit: 1000
    },

    optimizeDeps: {
      include: ['react', 'react-dom', 'react-router-dom', 'antd', '@ant-design/icons', 'lucide-react']
    }
  };
});
