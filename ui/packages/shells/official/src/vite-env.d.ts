/// <reference types='vite-plus/client' />

declare module '*.css' {
  const css: string;
  export default css;
}

declare module '*.scss' {
  const scss: string;
  export default scss;
}

declare module '*.sass' {
  const sass: string;
  export default sass;
}

declare module '*.less' {
  const less: string;
  export default less;
}

declare module '*.styl' {
  const styl: string;
  export default styl;
}

declare module '*.svg' {
  import type { FC, SVGProps } from 'react';
  const ReactComponent: FC<SVGProps<SVGSVGElement>>;
  export default ReactComponent;
}

declare module '*.png' {
  const png: string;
  export default png;
}

declare module '*.jpg' {
  const jpg: string;
  export default jpg;
}

declare module '*.jpeg' {
  const jpeg: string;
  export default jpeg;
}

declare module '*.gif' {
  const gif: string;
  export default gif;
}

declare module '*.webp' {
  const webp: string;
  export default webp;
}

declare module '*.mp4' {
  const mp4: string;
  export default mp4;
}

