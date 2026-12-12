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
import {renderToStaticMarkup} from 'react-dom/server';
import {setWebRuntime} from '@lersosa/platform-web-runtime';
import {DataTable} from '../../src/components/DataTable';
import type {SystemColumn} from '../../src/resources/model';
import {toText} from '../../src/resources/lib/normalization';
import {formatDateTime} from '../../src/resources/lib/dateTime';
import {buildSubmitPayload} from '../../src/resources/lib/payloads';

test('the first table render uses saved visible columns', () => {
  const restore = setWebRuntime({ request: {} as never, t: (key) => key, useLocale: () => ({ t: (key) => key }), getCurrentUserId: () => '42' });
  const columns: SystemColumn[] = ['name', 'status'].map((name) => ({
    name,
    json_name: name,
    label: name,
    type: 'string',
    kind: 'string',
    primary: false,
    required: false
  }));
  vi.stubGlobal('window', { localStorage: { getItem: () => '["name"]' } });
  try {
    const markup = renderToStaticMarkup(<DataTable resource="user" columns={columns} rows={[{ name: 'Alice', status: 'normal' }]} />);
    expect(markup).toContain('Alice');
    expect(markup).not.toMatch(/<th\b[^>]*title="status"/);
  } finally {
    restore();
    vi.unstubAllGlobals();
  }
});

test('an explicit cell renderer displays media while other columns retain default rendering', () => {
  const restore = setWebRuntime({ request: {} as never, t: (key) => key, useLocale: () => ({ t: (key) => key }) });
  const columns: SystemColumn[] = ['url', 'name'].map((name) => ({
    name,
    json_name: name,
    label: name,
    type: 'string',
    kind: 'string',
    primary: false,
    required: false
  }));
  const renderImage = vi.fn((value: unknown, row: Record<string, unknown>) => <img src={toText(value)} alt={toText(row.name)} />);
  try {
    const row = { id: '9223372036854775807', name: 'Candidate A', url: 'https://images.example/candidate.png' };
    const markup = renderToStaticMarkup(<DataTable resource="candidate" columns={columns} rows={[row]} cellRenderers={{ url: renderImage }} />);
    expect(renderImage).toHaveBeenCalledWith(row.url, row);
    expect(markup).toContain('<img src="https://images.example/candidate.png" alt="Candidate A"');
    expect(markup).toContain('Candidate A');
    expect(markup).not.toContain('>https://images.example/candidate.png<');
  } finally {
    restore();
  }
});

test('time columns format their display while row values and custom renderers retain the API timestamp', () => {
  const restore = setWebRuntime({ request: {} as never, t: (key) => key, useLocale: () => ({ t: (key) => key }) });
  const columns: SystemColumn[] = ['create_time', 'expire_time'].map((name) => ({
    name,
    json_name: name,
    label: name,
    type: 'datetime',
    kind: 'time',
    primary: false,
    required: false
  }));
  const timestamp = '2026-10-29T01:02:03.123456789Z';
  const row = { id: '42', createTime: timestamp, expireTime: timestamp };
  const renderExpiry = vi.fn((value: unknown) => <span>{toText(value)}</span>);
  try {
    const markup = renderToStaticMarkup(
      <DataTable resource="tenant-time" columns={columns} rows={[row]} cellRenderers={{ expireTime: renderExpiry }} />
    );
    expect(markup).toContain(formatDateTime(timestamp));
    expect(renderExpiry).toHaveBeenCalledWith(timestamp, row);
    expect(row.createTime).toBe(timestamp);
    expect(row.expireTime).toBe(timestamp);
    expect(buildSubmitPayload({ expireTime: row.expireTime }, [columns[1]])).toEqual({ expireTime: timestamp });
  } finally {
    restore();
  }
});
