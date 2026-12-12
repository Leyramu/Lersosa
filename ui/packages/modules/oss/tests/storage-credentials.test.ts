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

import { normalizeGraphQLWire } from '../../../platform/http/tests/graphql-wire';
import { expect, test } from 'vite-plus/test';
import { setWebRuntime } from '@lersosa/platform-web-runtime';
import { getOssconfig, readOssconfig } from '../src/features/ossconfig/api/ossconfigApi';

test('OSS configuration credentials are requested only for the edit detail query', async () => {
  const calls: Array<{ query: string; variables?: Record<string, unknown> }> = [];
  const id = '9223372036854775807';
  const restore = setWebRuntime({
    request: {
      post: async (_url: string, body?: unknown) => {
        const payload = body as { query: string; variables?: Record<string, unknown> };
        calls.push(payload);
        if (payload.query.includes('ossConfigs(')) return { data: { ossConfigs: { rows: [{ id }], total: 1 } } } as never;
        return { data: { ossConfig: { id, accessKey: 'test-access', secretKey: 'test-secret' } } } as never;
      }
    } as never,
    t: (key) => key,
    useLocale: () => ({ t: (key) => key })
  });
  try {
    await readOssconfig({ page: 1, pageSize: 10 });
    const detail = await getOssconfig(id);
    expect(normalizeGraphQLWire(calls[0]).query).not.toContain('accessKey');
    expect(normalizeGraphQLWire(calls[0]).query).not.toContain('secretKey');
    expect(normalizeGraphQLWire(calls[1]).query).toContain('accessKey secretKey');
    expect(detail).toMatchObject({ ossConfigId: id, accessKey: 'test-access', secretKey: 'test-secret' });
  } finally {
    restore();
  }
});
