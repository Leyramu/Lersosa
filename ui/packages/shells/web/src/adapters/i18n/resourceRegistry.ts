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

import type {i18n} from 'i18next';
import type {WebLocalizationAccess} from '@lersosa/platform-web-runtime';

export function frontendText(translate: (key: string) => string, key: string): string {
  return translate(key);
}

export function backendText(text: string): string {
  return text;
}

export function createLocaleResourceRegistry(instance: i18n): WebLocalizationAccess {
  const consumers = new Map<string, number>();
  function fallbacks(): readonly string[] {
    const value = instance.options.fallbackNS;
    return typeof value === 'string' ? [value] : value || [];
  }
  return {
    registerResources(owner, resources) {
      const count = consumers.get(owner) ?? 0;
      consumers.set(owner, count + 1);
      if (count === 0) {
        instance.options.fallbackNS = [...fallbacks(), owner];
        for (const [language, bundle] of Object.entries(resources)) instance.addResourceBundle(language, owner, bundle);
      }
      let released = false;
      return () => {
        if (released) return;
        released = true;
        const remaining = (consumers.get(owner) ?? 1) - 1;
        if (remaining > 0) {
          consumers.set(owner, remaining);
          return;
        }
        consumers.delete(owner);
        instance.options.fallbackNS = fallbacks().filter((namespace) => namespace !== owner);
        for (const language of Object.keys(resources)) instance.removeResourceBundle(language, owner);
      };
    }
  };
}
