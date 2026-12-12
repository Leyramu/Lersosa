/*
 * Copyright (c) 2026 Leyramu Group. All rights reserved.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 *
 * This project (Lersosa), including its source code, documentation, and any associated materials, is the intellectual property of Leyramu. No part of this software may be reproduced, distributed, or transmitted in any form or by any means, including photocopying, recording, or other electronic or mechanical methods, without the prior written permission of the copyright owner, Miraitowa_zcx, except in the case of brief quotations embodied in critical reviews and certain other noncommercial uses permitted by copyright law.
 *
 * For inquiries related to licensing or usage outside the scope of this notice, please contact the copyright holder at 2038322151@qq.com.
 *
 * The author disclaims all warranties, express or implied, including but not limited to the warranties of merchantability and fitness for a particular purpose. Under no circumstances shall the author be liable for any special, incidental, indirect, or consequential damages arising from the use of this software.
 *
 * By using this project, users acknowledge and agree to abide by these terms and conditions.
 */

/// <reference types='vite-plus/client' />

declare module '*.mp4' {
  const src: string;
  export default src;
}

declare module 'virtual:mobile-browser-remotes' {
    export const browserRegistry: import('@lersosa/contracts-microfrontend').ModuleDeploymentManifest[];
    export const browserImports: ReadonlyMap<string, () => Promise<Record<string, unknown>>>;
}

interface ImportMetaEnv {
  readonly VITE_APP_BASE_API: string;
  readonly VITE_MOBILE_PROFILE_URL?: string;
  readonly VITE_APP_BASE_PATH?: string;
  readonly VITE_APP_PORT?: string;
  readonly VITE_APP_API_URL?: string;
  readonly VITE_APP_BUN_NATIVE_PROXY?: string;
  readonly VITE_APP_BUN_HTTP_VERSION?: 'auto' | 'http1' | 'http2' | 'http3' | 'best';
  readonly VITE_APP_HTTPS?: string;
  readonly VITE_APP_HTTPS_KEY?: string;
  readonly VITE_APP_HTTPS_CERT?: string;
  readonly VITE_APP_HTTPS_CA?: string;
  readonly VITE_APP_PROXY_SECURE?: string;
  readonly VITE_APP_PROXY_CHANGE_ORIGIN?: string;
  readonly VITE_APP_PROXY_CA?: string;
  readonly VITE_APP_PROXY_CLIENT_KEY?: string;
  readonly VITE_APP_PROXY_CLIENT_CERT?: string;
  readonly VITE_APP_PROXY_CLIENT_PASSPHRASE?: string;
  readonly VITE_BUILD_COMPRESS?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
