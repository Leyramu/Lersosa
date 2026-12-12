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

import {useState} from 'react';
import {View} from 'react-native';
import {Checkbox, TouchableRipple} from 'react-native-paper';
import {ClientButton, ClientText, Surface, useMobilePalette} from '@lersosa/mobile-ui';
import type {ResourceTreeNode} from '../resources/model/tree';
import {space} from '../styles/variables';
import {useLocale} from '@lersosa/platform-web-runtime';
import {NativeResourceDialog} from './FormDrawer';
import {styles} from './DeptTree.styles';

export {flattenNativeTreeOptions} from '../resources/lib/trees';

export interface NativeTreeOptionsProps {
    label: string;
    tree: readonly ResourceTreeNode[];
    value: string;
    linked?: boolean;
    disabled?: boolean;
    onChange: (value: string) => void;
}

interface TreeOption {
    key: string;
    label: string;
    depth: number;
    disabled: boolean;
    parent?: TreeOption;
    children: TreeOption[];
}

export function DeptTree({label, tree, value, linked = false, disabled, onChange}: NativeTreeOptionsProps) {
    const [open, setOpen] = useState(false);
    const [expanded, setExpanded] = useState<Set<string>>(new Set());
    const palette = useMobilePalette();
    const {t} = useLocale();
    const options: TreeOption[] = [];
    const seen = new Set<string>();
    const visit = (nodes: readonly ResourceTreeNode[], depth: number, parent?: TreeOption): TreeOption[] => {
        const children: TreeOption[] = [];
        for (const node of nodes) {
            const key = String(node.id);
            if (seen.has(key)) continue;
            seen.add(key);
            const option: TreeOption = {
                key,
                label: node.label,
                depth,
                disabled: parent?.disabled === true || node.disabled === true,
                parent,
                children: []
            };
            options.push(option);
            children.push(option);
            option.children = visit(node.children ?? [], depth + 1, option);
        }
        return children;
    };
    visit(tree, 0);
    const selected = new Set(value.split(',').filter(Boolean));
    const toggle = (option: TreeOption) => {
        if (disabled || option.disabled) return;
        const next = new Set(selected);
        const checked = !next.has(option.key);
        const update = (entry: TreeOption) => {
            if (entry.disabled) return;
            if (checked) next.add(entry.key);
            else next.delete(entry.key);
            if (linked) entry.children.forEach(update);
        };
        update(option);
        if (linked) {
            let parent = option.parent;
            while (parent && !parent.disabled) {
                if (parent.children.every((child) => child.disabled || next.has(child.key))) next.add(parent.key);
                else next.delete(parent.key);
                parent = parent.parent;
            }
        }
        onChange([...next].join(','));
    };
    const visible = options.filter((option) => {
        let parent = option.parent;
        while (parent) {
            if (!expanded.has(parent.key)) return false;
            parent = parent.parent;
        }
        return true;
    });
    const description = options.filter((option) => selected.has(option.key)).map((option) => option.label).join('、');
    return (
        <View style={styles.field}>
            <TouchableRipple accessibilityRole="combobox" accessibilityLabel={label} aria-expanded={open}
                             disabled={disabled} onPress={() => setOpen(true)}
                             style={[styles.picker, {borderColor: palette.border}]}>
                <View style={styles.pickerContent}>
                    <View style={{flex: 1, gap: space.xs}}>
                        <ClientText style={[styles.label, {color: palette.muted}]}>{label}</ClientText>
                        {Boolean(description) && <ClientText numberOfLines={2}>{description}</ClientText>}
                    </View>
                    <ClientText>{'⌄'}</ClientText>
                </View>
            </TouchableRipple>
            {open && <NativeResourceDialog title={label} onClose={() => setOpen(false)}
                                           footer={<ClientButton label={t('common.confirm')}
                                                                 onPress={() => setOpen(false)}/>}>
                <Surface style={styles.options}>
                    {visible.map((option) => (
                        <View key={option.key}
                              style={[styles.branch, {marginStart: Math.min(option.depth, 4) * space.md}]}>
                            <TouchableRipple
                                accessibilityLabel={option.label}
                                accessibilityRole="checkbox"
                                accessibilityState={{
                                    checked: selected.has(option.key),
                                    disabled: disabled || option.disabled
                                }}
                                aria-checked={selected.has(option.key)}
                                aria-disabled={disabled || option.disabled}
                                disabled={disabled || option.disabled}
                                onPress={() => toggle(option)}
                                style={styles.node}
                            >
                                <View style={styles.nodeContent}>
                                    <View pointerEvents="none" aria-hidden accessibilityElementsHidden
                                          importantForAccessibility="no-hide-descendants">
                                        <Checkbox status={selected.has(option.key) ? 'checked' : 'unchecked'}
                                                  disabled={disabled || option.disabled}/>
                                    </View>
                                    <ClientText style={styles.nodeLabel}>{option.label}</ClientText>
                                </View>
                            </TouchableRipple>
                            {option.children.length > 0 &&
                                <TouchableRipple accessibilityRole="button" accessibilityLabel={option.label}
                                                 aria-expanded={expanded.has(option.key)}
                                                 onPress={() => setExpanded((current) => {
                                                     const next = new Set(current);
                                                     if (next.has(option.key)) next.delete(option.key); else next.add(option.key);
                                                     return next;
                                                 })}
                                                 style={styles.expand}><ClientText>{expanded.has(option.key) ? '⌄' : '›'}</ClientText></TouchableRipple>}
                        </View>
                    ))}
                </Surface>
            </NativeResourceDialog>}
        </View>
    );
}
