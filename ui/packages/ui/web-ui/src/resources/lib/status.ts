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

import { toText } from './fields';
import type { SystemDictOption } from '../model';

const enabledValues = new Set(['normal', '0', 'true', 'enabled', 'enable', 'active', 'open']);

const disabledValues = new Set(['disable', 'disabled', '1', 'false', 'inactive', 'closed', 'close']);

const enabledLabels = ['正常', '启用', '开启', '有效', 'active', 'enabled', 'normal'];
const disabledLabels = ['停用', '禁用', '关闭', '无效', 'inactive', 'disabled', 'disable'];

export type StatusTransition = {
  checked: boolean;
  checkedValue: string;
  uncheckedValue: string;
  checkedLabel?: string;
  uncheckedLabel?: string;
  nextValue: string;
  interactive: boolean;
};

export function resolveStatusTransition(currentValue: unknown, options: SystemDictOption[]): StatusTransition {
  const enabled = options.find((option) => classifyOption(option) === 'enabled');
  const disabled = options.find((option) => classifyOption(option) === 'disabled');
  const current = normalizeStatusToken(currentValue);
  const interactive = Boolean(enabled && disabled);

  if (!enabled || !disabled) {
    const fallback = toText(currentValue);
    return {
      checked: false,
      checkedValue: enabled?.value ?? '',
      uncheckedValue: disabled?.value ?? '',
      checkedLabel: enabled?.label,
      uncheckedLabel: disabled?.label,
      nextValue: fallback,
      interactive: false
    };
  }

  const checked = current === normalizeStatusToken(enabled.value) || (enabledValues.has(current) && !disabledValues.has(current));

  return {
    checked,
    checkedValue: enabled.value,
    uncheckedValue: disabled.value,
    checkedLabel: enabled.label,
    uncheckedLabel: disabled.label,
    nextValue: checked ? disabled.value : enabled.value,
    interactive
  };
}

function classifyOption(option: SystemDictOption): 'enabled' | 'disabled' | undefined {
  const value = normalizeStatusToken(option.value);
  if (enabledValues.has(value)) {
    return 'enabled';
  }
  if (disabledValues.has(value)) {
    return 'disabled';
  }

  const label = normalizeStatusToken(option.label);
  if (enabledLabels.some((token) => label.includes(token))) {
    return 'enabled';
  }
  if (disabledLabels.some((token) => label.includes(token))) {
    return 'disabled';
  }
  return undefined;
}

function normalizeStatusToken(value: unknown): string {
  return toText(value).trim().toLowerCase();
}
