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

import {toText} from './fields';
import type {Key} from 'react';

export type FilterableTreeNode = {
    key: Key;
    children?: FilterableTreeNode[];
};

export type NormalizedDepartmentTreeNode = {
    key: Key;
    title: string;
    disabled?: boolean;
    children?: NormalizedDepartmentTreeNode[];
};

type SystemDepartmentNode = {
    id?: string | number;
    label?: string;
    key?: Key;
    title?: unknown;
    disabled?: boolean;
    children?: SystemDepartmentNode[];
};

export function normalizeDepartmentTreeData(nodes: SystemDepartmentNode[]): NormalizedDepartmentTreeNode[] {
    return nodes.map((node) => ({
        key: node.key ?? node.id ?? '',
        title: toText(node.title ?? node.label),
        disabled: node.disabled,
        children: node.children ? normalizeDepartmentTreeData(node.children) : undefined
    }));
}

export function filterDepartmentTree<T extends FilterableTreeNode>(nodes: T[], searchValue: string): T[] {
    const query = searchValue.trim().toLocaleLowerCase();
    if (!query) {
        return nodes;
    }

    return nodes.flatMap((node) => {
        const label = toText((node as { title?: unknown }).title).toLocaleLowerCase();
        if (label.includes(query)) {
            return [node];
        }
        const children = node.children ? filterDepartmentTree(node.children, query) : [];
        if (children.length === 0) {
            return [];
        }
        return [
            {
                ...node,
                children: children.length > 0 ? children : undefined
            } as T
        ];
    });
}

export function getDepartmentTreeKeys(nodes: FilterableTreeNode[]): Key[] {
    return nodes.flatMap((node) => [node.key, ...getDepartmentTreeKeys(node.children ?? [])]);
}
