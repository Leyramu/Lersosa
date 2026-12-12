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
import {Checkbox, List, RadioButton, Switch, TouchableRipple} from 'react-native-paper';
import {ClientButton, ClientField, ClientText, useMobilePalette} from '@lersosa/mobile-ui';
import {useLocale} from '@lersosa/platform-web-runtime';
import {NativeResourceDialog} from './FormDrawer';
import type {ResourceOption} from '../resources/model/table';
import {styles} from './SchemaForm.styles';

export interface FormFieldSchema {
    name: string;
    label: string;
    kind?: string;
    options?: readonly ResourceOption[];
    multiple?: boolean;
    disabled?: boolean;
    multiline?: boolean;
    secureTextEntry?: boolean;
    placeholder?: string;
}

function renderSchemaField(field: FormFieldSchema, value: string, onChange: (value: string) => void) {
    const {name, label, options, kind, disabled} = field;
    if (options)
        return (
            <NativeOptions key={name} label={label} value={value} options={options} multiple={field.multiple}
                           disabled={disabled} onChange={onChange}/>
        );
    if (kind === 'bool') {
        return (
            <View key={name} style={styles.switchRow}>
                <ClientText style={styles.label}>{label}</ClientText>
                <Switch accessibilityLabel={label} value={value === 'true'} disabled={disabled}
                        onValueChange={(next) => onChange(String(next))}/>
            </View>
        );
    }
    return (
        <ClientField
            key={name}
            label={label}
            value={value}
            editable={!disabled}
            keyboardType={kind === 'number' ? 'numeric' : 'default'}
            multiline={field.multiline}
            secureTextEntry={field.secureTextEntry}
            placeholder={field.placeholder}
            onChangeText={onChange}
        />
    );
}

export function SchemaForm({
                               fields,
                               values,
                               disabled,
                               onChange
                           }: {
    fields: readonly FormFieldSchema[];
    values: Readonly<Record<string, string>>;
    disabled?: boolean;
    onChange: (name: string, value: string) => void;
}) {
    return fields.map((field) =>
        renderSchemaField({
            ...field,
            disabled: disabled || field.disabled
        }, values[field.name] ?? '', (value) => onChange(field.name, value))
    );
}

export interface NativeOptionsProps {
    label: string;
    value: string;
    options: readonly ResourceOption[];
    multiple?: boolean;
    disabled?: boolean;
    onChange: (value: string) => void;
}

export function NativeOptions({label, value, options, multiple, disabled, onChange}: NativeOptionsProps) {
    const [open, setOpen] = useState(false);
    const palette = useMobilePalette();
    const {t} = useLocale();
    const selected = multiple ? value.split(',').filter(Boolean) : value ? [value] : [];
    const description = options
        .filter((option) => selected.includes(String(option.value)))
        .map((option) => option.label)
        .join('、');
    return (
        <View style={styles.field}>
            <TouchableRipple
                accessibilityRole="combobox"
                accessibilityLabel={label}
                accessibilityValue={{text: description}}
                accessibilityState={{expanded: open, disabled}}
                aria-expanded={open}
                aria-disabled={disabled}
                aria-valuetext={description}
                disabled={disabled}
                onPress={() => setOpen(true)}
                style={[styles.picker, {
                    borderColor: palette.border,
                    backgroundColor: palette.surface,
                    opacity: disabled ? 0.5 : 1
                }]}
            >
                <View style={styles.pickerContent}>
                    <View style={styles.value}>
                        <ClientText style={[styles.label, {color: palette.muted}]}>{label}</ClientText>
                        {Boolean(description) && (
                            <ClientText numberOfLines={2} style={styles.selected}>
                                {description}
                            </ClientText>
                        )}
                    </View>
                    <ClientText style={{color: palette.muted}}>{'⌄'}</ClientText>
                </View>
            </TouchableRipple>
            {open && (
                <NativeResourceDialog
                    title={label}
                    onClose={() => setOpen(false)}
                    footer={multiple ?
                        <ClientButton label={t('common.confirm')} onPress={() => setOpen(false)}/> : undefined}
                >
                    {options.map((option) => {
                        const key = String(option.value);
                        const checked = selected.includes(key);
                        return (
                            <List.Item
                                key={key}
                                title={option.label}
                                titleNumberOfLines={3}
                                accessibilityRole={multiple ? 'checkbox' : 'radio'}
                                accessibilityLabel={option.label}
                                accessibilityState={{checked, disabled: disabled || option.disabled}}
                                aria-checked={checked}
                                aria-disabled={disabled || option.disabled}
                                disabled={disabled || option.disabled}
                                style={[styles.option, {backgroundColor: checked ? palette.primary + '12' : palette.surface}]}
                                right={() => <View pointerEvents="none" aria-hidden accessibilityElementsHidden
                                                   importantForAccessibility="no-hide-descendants">{multiple ?
                                    <Checkbox status={checked ? 'checked' : 'unchecked'}/> :
                                    <RadioButton value={key} status={checked ? 'checked' : 'unchecked'}/>}</View>}
                                onPress={() => {
                                    if (disabled || option.disabled) return;
                                    onChange(multiple ? (checked ? selected.filter((item) => item !== key) : [...selected, key]).join(',') : checked ? '' : key);
                                    if (!multiple) setOpen(false);
                                }}
                            />
                        );
                    })}
                </NativeResourceDialog>
            )}
        </View>
    );
}
