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

import { expect, test, vi } from 'vite-plus/test';
import type * as ReactModule from 'react';
import type {ResourceCatalogBindings, SystemDictionaryMap} from '@lersosa/web-ui/model';
import {useResourceCatalog} from '@lersosa/web-ui/catalog-management';

const feedback = vi.hoisted(() => ({
  success: vi.fn(),
  warning: vi.fn(),
  confirm: vi.fn(),
  state: vi.fn(),
  dictionaries: {} as SystemDictionaryMap
}));
vi.mock('antd', () => ({ message: feedback, Modal: { confirm: feedback.confirm } }));
vi.mock('react', async (original) => ({
  ...(await original<typeof ReactModule>()),
  useState: (initial: unknown) => [initial, feedback.state],
  useMemo: (factory: () => unknown) => factory(),
  useCallback: (callback: unknown) => callback,
  useContext: () => feedback.dictionaries,
  useEffect: vi.fn()
}));
vi.mock('@lersosa/platform-web-runtime', () => ({ useWebRuntimeLocale: () => ({ t: (key: string) => `translated:${key}` }) }));

test('resource metadata is available on the first render without an effect-driven state update', () => {
  const read = vi.fn().mockResolvedValue({ rows: [], total: 0 });
  const bindings: ResourceCatalogBindings = {
    resource: 'type',
    table: { resource: 'type', table_name: 'type', primary_key: ['typeId'], label: 'type.title', columns: [] },
    queryFields: [],
    readonlyFields: new Set(),
    read
  };
  const result = useResourceCatalog(bindings);
  expect(result.currentTable?.label).toBe('translated:type.title');
  expect(read).not.toHaveBeenCalled();
});

test('catalog operations use shared feedback keys without a per-domain messages parameter', async () => {
  feedback.success.mockClear();
  feedback.warning.mockClear();
  feedback.confirm.mockClear();
  const save = vi.fn().mockResolvedValue({});
  const result = useResourceCatalog({
    resource: 'type',
    table: { resource: 'type', table_name: 'type', primary_key: ['typeId'], label: 'stellar.type', columns: [] },
    queryFields: [],
    readonlyFields: new Set(),
    read: vi.fn().mockResolvedValue({ rows: [], total: 0 }),
    save
  });
  await result.submit();
  expect(save).toHaveBeenCalledWith({});
  expect(feedback.success).toHaveBeenCalledWith('translated:system.confirm.actionSuccess');
  await result.remove();
  expect(feedback.warning).toHaveBeenCalledWith('translated:system.confirm.selectToDeleteMsg');
  await result.remove({ typeId: '9007199254740993' });
  expect(feedback.confirm).toHaveBeenCalledWith(
    expect.objectContaining({ title: 'translated:system.confirm.confirmDelete', okText: 'translated:common.confirm' })
  );
});

test('catalog create form uses a boolean enable field with the schema default', () => {
  feedback.state.mockClear();
  feedback.dictionaries = {
    sys_yes_no: [
      { value: 'false', label: '后端停用', isDefault: true, sort: 2, isEnable: true },
      { value: 'true', label: '后端正常', sort: 1, isEnable: true }
    ]
  };
  try {
    const result = useResourceCatalog({
      resource: 'type',
      table: {
        resource: 'type',
        table_name: 'type',
        primary_key: ['typeId'],
        label: 'stellar.type',
        columns: [
          {
            name: 'is_enable',
            json_name: 'is_enable',
            label: 'isEnable',
            type: 'bool',
            kind: 'bool',
            required: true,
            primary: false,
            dict_type: 'sys_yes_no'
          }
        ]
      },
      queryFields: [],
      readonlyFields: new Set(),
      read: vi.fn()
    });
    result.openCreate();
    expect(feedback.state).toHaveBeenCalledWith({ isEnable: 'true' });
  } finally {
    feedback.dictionaries = {};
  }
});
