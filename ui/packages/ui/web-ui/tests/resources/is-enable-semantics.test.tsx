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

import {expect, test} from 'vite-plus/test';
import {renderToStaticMarkup} from 'react-dom/server';
import {setWebRuntime} from '@lersosa/platform-web-runtime';
import {DataTable} from '../../src/components/DataTable';
import {buildEditablePayload} from '../../src/resources/lib/payloads';
import {buildDictionaryDefaults} from '../../src/resources/lib/dictionaries';
import type {SystemColumn} from '../../src/resources/model';

const column: SystemColumn = {
  name: 'is_enable',
  json_name: 'is_enable',
  label: 'Enable',
  type: 'bool',
  kind: 'bool',
  required: true,
  primary: false
};
test('enable columns preserve explicit false and initialize to the database default', () => {
  expect(buildEditablePayload([column], { isEnable: true }, { isEnable: false }, new Set(), new Set())).toEqual({ isEnable: false });
  expect(buildDictionaryDefaults([column], {})).toEqual({ isEnable: 'true' });
});
test('enable switches render Boolean values without status enum conversion', () => {
  const restore = setWebRuntime({ request: {} as never, t: (key) => key, useLocale: () => ({ t: (key) => key }) });
  try {
    for (const isEnable of [true, false]) {
      const markup = renderToStaticMarkup(
        <DataTable resource="enable-contract" columns={[column]} rows={[{ id: '1', isEnable }]} onStatusChange={() => undefined} />
      );
      expect(markup).toContain(`aria-checked="${isEnable}"`);
    }
  } finally {
    restore();
  }
});
