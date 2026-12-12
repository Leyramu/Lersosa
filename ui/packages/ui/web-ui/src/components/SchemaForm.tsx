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

import type { ReactNode } from 'react';
import { Col, Form, Input, InputNumber, Radio, Row, Select, TreeSelect } from 'antd';
import { useLocale } from '@lersosa/platform-web-runtime';
import type {FormMode, SystemColumn, SystemTreeSelectNode} from '../resources/model';
import {apiField, getDictTypeForColumn, isSortColumn} from '../resources/lib';
import {useCrudDictionaries} from '../resources/hooks/useCrudDictionaries';

export type FormFieldOption = {
  label: ReactNode;
  value: string | number;
  disabled?: boolean;
};

export type FormFieldSchema = {
  name: string;
  label?: string;
  widget?: 'input' | 'password' | 'textarea' | 'number' | 'select' | 'multiSelect' | 'treeSelect' | 'radio' | 'custom';
  placeholder?: string;
  options?: FormFieldOption[];
  treeData?: SystemTreeSelectNode[];
  required?: boolean;
  span?: number;
  maxLength?: number;
  min?: number;
  max?: number;
  defaultValue?: string;
  visibleFor?: FormMode[];
  separator?: string;
  disabled?: boolean;
  /** 扩展字段的插入下标：sort=N 表示插入到第 N 个列字段之前（0=最前，≥列数则末尾）；仅对 extraFields 生效 */
  sort?: number;
  render?: ReactNode;
  control?: ReactNode;
};

type Props = {
  /** 元数据列——SchemaForm 内部自动解析为字段（bool→select/dict→select/number→number/其余→input） */
  columns?: SystemColumn[];
  /** columns 模式下的 per-field 选项覆盖（如 listClass 静态列表） */
  fieldOptions?: Record<string, FormFieldOption[]>;
  /** columns 模式下需禁用的字段集合 */
  disabledFields?: Set<string>;
  /** columns 模式下的 per-field 属性覆盖（widget/treeData/options/control/span/visibleFor 等） */
  fieldOverrides?: Record<string, Partial<FormFieldSchema>>;
  /** columns 模式后追加的额外字段（用于关系字段 postIds/roleIds 等不在表列中的项） */
  extraFields?: FormFieldSchema[];
  /** columns 解析的默认栅格宽度，默认 24 */
  defaultSpan?: number;
  form: Record<string, string>;
  mode: FormMode;
  onChange?: (form: Record<string, string>) => void;
  className?: string;
};

const SchemaForm = ({ columns, fieldOptions, disabledFields, fieldOverrides, extraFields, defaultSpan, form, mode, onChange, className }: Props) => {
  const { t } = useLocale();
  const dictionaries = useCrudDictionaries();
  const setField = (name: string, value: string) => onChange?.({ ...form, [name]: value });

  const columnFields: FormFieldSchema[] = columns
    ? columns.map((column) => {
        const field = apiField(column);
        const dictType = getDictTypeForColumn(column);
        const options = fieldOptions?.[field] ?? (dictType ? (dictionaries[dictType] ?? []) : []);
        const disabled = (disabledFields?.has(field) ?? false) || Boolean(dictType && options.length === 0);
        const span = defaultSpan ?? 24;

        let base: FormFieldSchema;
        if (dictType || options.length > 0) {
          base = { name: field, label: column.label, required: column.required, span, widget: 'select' as const, options, disabled };
        } else if (column.kind === 'number') {
          base = {
            name: field,
            label: column.label,
            required: column.required || isSortColumn(column),
            span,
            widget: 'number' as const,
            disabled,
            ...(isSortColumn(column) ? { min: 1, max: 2147483647 } : {})
          };
        } else {
          base = { name: field, label: column.label, required: column.required, span, disabled };
        }

        const override = fieldOverrides?.[field];
        return override ? { ...base, ...override } : base;
      })
    : [];

  const resolvedFields: FormFieldSchema[] = (() => {
    const tail: FormFieldSchema[] = [];
    const buckets = new Map<number, FormFieldSchema[]>();
    for (const field of extraFields ?? []) {
      if (typeof field.sort === 'number') {
        const idx = Math.max(0, Math.min(field.sort, columnFields.length));
        const bucket = buckets.get(idx);
        if (bucket) bucket.push(field);
        else buckets.set(idx, [field]);
      } else {
        tail.push(field);
      }
    }
    const result: FormFieldSchema[] = [];
    for (let i = 0; i <= columnFields.length; i += 1) {
      const bucket = buckets.get(i);
      if (bucket) result.push(...bucket);
      if (i < columnFields.length) result.push(columnFields[i]);
    }
    result.push(...tail);
    return result;
  })();

  const placeholderOf = (field: FormFieldSchema): string =>
    field.placeholder ??
    (field.widget === 'select' || field.widget === 'multiSelect' || field.widget === 'treeSelect'
      ? t('components.searchField.selectPlaceholder', { label: field.label ?? '' })
      : t('components.searchField.inputPlaceholder', { label: field.label ?? '' }));

  const isVisible = (field: FormFieldSchema): boolean => !field.visibleFor || field.visibleFor.includes(mode);

  const control = (field: FormFieldSchema): ReactNode => {
    const value = form[field.name] ?? '';
    const placeholder = placeholderOf(field);

    switch (field.widget) {
      case 'password':
        return (
          <Input.Password
            value={value}
            placeholder={placeholder}
            disabled={field.disabled}
            maxLength={field.maxLength}
            onChange={(event) => setField(field.name, event.target.value)}
          />
        );
      case 'textarea':
        return (
          <Input.TextArea
            value={value}
            placeholder={placeholder}
            disabled={field.disabled}
            maxLength={field.maxLength}
            onChange={(event) => setField(field.name, event.target.value)}
          />
        );
      case 'number': {
        const numericValue = value === '' ? field.defaultValue : value;
        return (
          <InputNumber
            style={{ width: '100%' }}
            value={numericValue === undefined ? undefined : Number(numericValue)}
            placeholder={placeholder}
            disabled={field.disabled}
            min={field.min}
            max={field.max}
            onChange={(next) => setField(field.name, next === null || next === undefined ? '' : String(next))}
          />
        );
      }
      case 'select':
        return (
          <Select
            allowClear
            disabled={field.disabled}
            value={value || field.defaultValue || undefined}
            placeholder={placeholder}
            options={field.options}
            onChange={(next) => setField(field.name, next === undefined || next === null ? '' : String(next))}
          />
        );
      case 'radio':
        return (
          <Radio.Group
            disabled={field.disabled}
            value={value || field.defaultValue || undefined}
            options={field.options}
            onChange={(event) => setField(field.name, String(event.target.value))}
          />
        );
      case 'multiSelect': {
        const separator = field.separator ?? ',';
        return (
          <Select
            mode="multiple"
            disabled={field.disabled}
            value={value ? value.split(separator).filter(Boolean) : []}
            placeholder={placeholder}
            options={field.options}
            onChange={(values) => setField(field.name, values.join(separator))}
          />
        );
      }
      case 'treeSelect':
        return (
          <TreeSelect
            disabled={field.disabled}
            value={value || field.defaultValue || undefined}
            treeData={field.treeData}
            placeholder={placeholder}
            treeDefaultExpandAll
            style={{ width: '100%' }}
            styles={{ popup: { root: { maxHeight: 300, overflow: 'auto' } } }}
            onChange={(next) => setField(field.name, next === undefined || next === null ? '' : String(next))}
          />
        );
      default:
        return (
          <Input
            value={value}
            placeholder={placeholder}
            disabled={field.disabled}
            maxLength={field.maxLength}
            onChange={(event) => setField(field.name, event.target.value)}
          />
        );
    }
  };

  return (
    <Form layout="vertical" className={className}>
      <Row gutter={16}>
        {resolvedFields.filter(isVisible).map((field) => {
          // custom: render owns its Form.Item (e.g. credential field). control: caller-provided node wrapped by Form.Item.
          if (field.widget === 'custom') {
            return (
              <Col key={field.name} span={field.span ?? 12}>
                {field.render ?? null}
              </Col>
            );
          }
          return (
            <Col key={field.name} span={field.span ?? 12}>
              <Form.Item label={field.label} required={field.required}>
                {field.control !== undefined ? field.control : control(field)}
              </Form.Item>
            </Col>
          );
        })}
      </Row>
    </Form>
  );
};

export default SchemaForm;

export { SchemaForm };
