import type { Config } from 'postcss-load-config';
import { resolve } from 'node:path';

export default {
  plugins: {
    '@tailwindcss/postcss': { base: resolve(import.meta.dirname, '../..') },
    autoprefixer: {}
  }
} satisfies Config;
