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

import {expect, test, vi} from 'vite-plus/test';
import {exportSystemRowsCsv, toRowsCsv} from '../../src/resources/lib/csv';
import type {SystemColumn} from '../../src/resources/model';

test('row CSV preserves CRLF, embedded newlines, quotes and object details', () => {
  expect(
    toRowsCsv(
      [{ value: 'a\n"b"', object: { x: 1 } }],
      [
        ['value', 'Value'],
        ['object', 'Object']
      ]
    )
  ).toBe('\uFEFFValue,Object\r\n"a\n""b""","{""x"":1}"');
});

test('exported CSV keeps object details and escapes JSON quotes', async () => {
  let downloaded: Blob | undefined;
  const createURL = vi.spyOn(URL, 'createObjectURL').mockImplementation((blob) => {
    downloaded = blob as Blob;
    return 'blob:csv';
  });
  const revokeURL = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
  vi.stubGlobal('document', { createElement: () => ({ click() {} }), body: { appendChild() {}, removeChild() {} } });
  const column: SystemColumn = {
    name: 'details',
    json_name: 'details',
    label: 'Details',
    type: 'string',
    kind: 'string',
    primary: false,
    required: false
  };
  try {
      await exportSystemRowsCsv('export', [{details: {message: 'a,b'}}], [column]);
    expect(await downloaded?.text()).toBe('Details\n"{""message"":""a,b""}"');
  } finally {
    createURL.mockRestore();
    revokeURL.mockRestore();
    vi.unstubAllGlobals();
  }
});
