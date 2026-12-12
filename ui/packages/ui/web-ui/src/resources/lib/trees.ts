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

import type {DataNode} from 'antd/es/tree';
import type {SystemTreeNode, SystemTreeSelectNode, TreeKey, TreeOptions} from '../model';
import {keyText, readSystemField} from './fields';

const rootValues = new Set(['', '0', 'root', 'undefined', 'null']);

// ==================== 树结构函数 ====================

export function getAllTreeKeys(nodes: SystemTreeNode[]): TreeKey[] {
  return nodes.flatMap((node) => [node.id, ...getAllTreeKeys(node.children ?? [])]);
}

export function rowsToTreeNodes(rows: Record<string, unknown>[], options: TreeOptions): SystemTreeNode[] {
  const nodes = new Map<string, SystemTreeNode>();
  const children = new Map<string, SystemTreeNode[]>();
  const childIds = new Map<string, Set<string>>();

  for (const row of rows) {
    const id = readSystemField(row, options.idField);
    if (id === undefined || id === null || id === '') {
      continue;
    }
    nodes.set(keyText(id), {
      id: id as TreeKey,
      label: keyText(readSystemField(row, options.labelField)) || keyText(id),
      disabled: isDisabledTreeRow(row)
    });
  }

  for (const row of rows) {
    const id = keyText(readSystemField(row, options.idField));
    const node = nodes.get(id);
    if (!node) {
      continue;
    }
    const parentId = keyText(readSystemField(row, options.parentField ?? 'parentId'));
    if (!children.has(parentId)) {
      children.set(parentId, []);
      childIds.set(parentId, new Set());
    }
    if (childIds.get(parentId)?.has(id)) {
      continue;
    }
    childIds.get(parentId)?.add(id);
    children.get(parentId)?.push(node);
  }

  for (const [parentId, childNodes] of children) {
    sortTreeNodes(childNodes, rows, options);
    const parent = nodes.get(parentId);
    if (parent) {
      parent.children = childNodes;
    }
  }

  const rootNodes = rows
    .map((row) => {
      const id = keyText(readSystemField(row, options.idField));
      const parentId = keyText(readSystemField(row, options.parentField ?? 'parentId'));
      return rootValues.has(parentId.toLowerCase()) || !nodes.has(parentId) ? nodes.get(id) : undefined;
    })
    .filter((node, index, list): node is SystemTreeNode => Boolean(node) && list.indexOf(node) === index);
  sortTreeNodes(rootNodes, rows, options);
  return rootNodes;
}

function sortTreeNodes(nodes: SystemTreeNode[], rows: Record<string, unknown>[], options: TreeOptions): void {
  const orderField = options.orderField ?? 'orderNum';
  const orderById = new Map(rows.map((row) => [keyText(readSystemField(row, options.idField)), Number(readSystemField(row, orderField) ?? 0)]));
  nodes.sort((left, right) => (orderById.get(keyText(left.id)) ?? 0) - (orderById.get(keyText(right.id)) ?? 0));
}

function isDisabledTreeRow(row: Record<string, unknown>): boolean {
  const isEnable = readSystemField(row, 'isEnable');
  if (typeof isEnable === 'boolean') return !isEnable;
  const status = keyText(readSystemField(row, 'status')).trim().toLowerCase();
  return ['disabled', 'disable', '1', 'false', 'inactive'].includes(status);
}

export function filterEnabledTree(nodes: SystemTreeNode[]): SystemTreeNode[] {
  return nodes
    .filter((node) => !node.disabled)
    .map((node) => ({
      ...node,
      children: node.children ? filterEnabledTree(node.children) : undefined
    }));
}

// 组织/公司节点只负责组织部门层级，不能作为用户的归属部门。
// 保留这些节点用于展开树，但只有叶子节点可以被用户表单选中。
export function markBranchNodesUnselectable(nodes: SystemTreeNode[]): SystemTreeNode[] {
  return nodes.map((node) => ({
    ...node,
    disabled: node.disabled || Boolean(node.children?.length),
    children: node.children ? markBranchNodesUnselectable(node.children) : undefined
  }));
}

export function toAntdTreeData(nodes: SystemTreeNode[]): DataNode[] {
  return nodes.map((node) => ({
    key: node.id,
    title: node.label,
    disabled: node.disabled,
    children: node.children ? toAntdTreeData(node.children) : undefined
  }));
}

export function toAntdTreeSelectData(nodes: SystemTreeNode[]): SystemTreeSelectNode[] {
  return nodes.map((node) => ({
    key: node.id,
    value: node.id,
    title: node.label,
    disabled: node.disabled,
    selectable: !node.disabled,
    children: node.children ? toAntdTreeSelectData(node.children) : undefined
  }));
}

export function visibleTreeRows(rows: Record<string, unknown>[], options: TreeOptions, expandedKeys: TreeKey[]): Record<string, unknown>[] {
  const expanded = new Set(expandedKeys.map(keyText));
  const rowById = new Map<string, Record<string, unknown>>();
  const children = new Map<string, Record<string, unknown>[]>();

  const sortedRows = [...rows].sort(
    (left, right) =>
      Number(readSystemField(left, options.orderField ?? 'orderNum') ?? 0) - Number(readSystemField(right, options.orderField ?? 'orderNum') ?? 0)
  );

  for (const row of sortedRows) {
    const id = keyText(readSystemField(row, options.idField));
    if (id) {
      rowById.set(id, row);
    }
  }

  for (const row of sortedRows) {
    const parentId = keyText(readSystemField(row, options.parentField ?? 'parentId'));
    if (!children.has(parentId)) {
      children.set(parentId, []);
    }
    children.get(parentId)?.push(row);
  }

  const output: Record<string, unknown>[] = [];
  const visit = (row: Record<string, unknown>, depth: number) => {
    const id = keyText(readSystemField(row, options.idField));
    const rowChildren = children.get(id) ?? [];
    output.push({
      ...row,
      __treeDepth: depth,
      __treeHasChildren: rowChildren.length > 0,
      __treeExpanded: expanded.has(id)
    });
    if (expanded.has(id)) {
      rowChildren.forEach((child) => visit(child, depth + 1));
    }
  };

  for (const row of sortedRows) {
    const parentId = keyText(readSystemField(row, options.parentField ?? 'parentId'));
    if (rootValues.has(parentId.toLowerCase()) || !rowById.has(parentId)) {
      visit(row, 0);
    }
  }

  return output;
}
