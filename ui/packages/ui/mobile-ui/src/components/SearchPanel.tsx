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

import {type ReactNode, type SetStateAction, useContext, useState} from 'react';
import {View} from 'react-native';
import {ClientButton, ClientText, Surface, useMobilePalette} from '@lersosa/mobile-ui';
import {NativeResourceDialog} from './FormDrawer';
import {type FormFieldSchema, SchemaForm} from './SchemaForm';
import {SearchField} from './SearchField';
import {styles} from './SearchPanel.styles';
import {ToolbarDismiss} from './Toolbar';
import {TouchableRipple} from 'react-native-paper';

type Filters = Record<string, string>;

export function SearchFields({
                                 fields,
                                 filters,
                                 disabled,
                                 loading,
                                 onChange,
                                 onSearch,
                                 onReset,
                                 t
                             }: {
    fields: readonly FormFieldSchema[];
    filters: Filters;
    disabled?: boolean;
    loading?: boolean;
    onChange: (next: SetStateAction<Filters>) => void;
    onSearch: () => void;
    onReset: () => void;
    t: (key: string) => string;
}) {
    const [draft, setDraft] = useState(filters);
    const close = useContext(ToolbarDismiss);
    const queryFields = fields.map((field) => ({
        ...field,
        disabled: disabled || field.disabled,
        options:
            field.options ??
            (field.kind === 'bool'
                ? [
                    {value: '', label: t('common.clear')},
                    {value: 'true', label: t('common.yes')},
                    {value: 'false', label: t('common.no')}
                ]
                : undefined)
    }));
    return (
        <Surface style={styles.fields}>
            <SchemaForm fields={queryFields} values={draft}
                        onChange={(name, value) => setDraft((current) => ({...current, [name]: value}))}/>
            <View style={styles.actions}>
                <ClientButton
                    label={t('common.search')}
                    disabled={loading || disabled}
                    onPress={() => {
                        if (Object.entries(draft).some(([key, value]) => filters[key] !== value)) onChange(draft);
                        else onSearch();
                        close?.();
                    }}
                />
                <ClientButton
                    label={t('common.reset')}
                    disabled={disabled}
                    secondary
                    onPress={() => {
                        onReset();
                        close?.();
                    }}
                />
            </View>
        </Surface>
    );
}

export function SearchPanel({
                                searchKey,
                                searchLabel,
                                hasAdvanced,
                                filters,
                                onChange,
                                renderAdvanced,
                                t
                            }: {
    searchKey: string;
    searchLabel: string;
    hasAdvanced: boolean;
    filters: Filters;
    onChange: (next: SetStateAction<Filters>) => void;
    renderAdvanced: (draft: Filters, setField: (key: string, value: string) => void) => ReactNode;
    t: (key: string) => string;
}) {
    const palette = useMobilePalette();
    const [draft, setDraft] = useState<Filters>();
    const close = () => setDraft(undefined);
    const open = () => {
        const next = {...filters};
        delete next[searchKey];
        setDraft(next);
    };
    return (
        <>
            <View style={styles.search}>
                <View style={styles.input}>
                    <SearchField
                        label={searchLabel}
                        value={filters[searchKey] ?? ''}
                        onChange={(value) => onChange((current) => ({...current, [searchKey]: value}))}
                    />
                </View>
                {hasAdvanced && (
                    <TouchableRipple accessibilityRole="button" accessibilityLabel={t('common.filter')} onPress={open}
                                     style={styles.filter}>
                        <View style={styles.filterGlyph}>
                            {[20, 14, 6].map((width) => (
                                <View key={width} style={[styles.filterLine, {width, backgroundColor: palette.muted}]}/>
                            ))}
                            {Object.entries(filters).some(([key, value]) => key !== searchKey && Boolean(value)) && (
                                <ClientText style={styles.badge}>{'•'}</ClientText>
                            )}
                        </View>
                    </TouchableRipple>
                )}
            </View>
            {draft && (
                <NativeResourceDialog
                    title={t('common.filter')}
                    onClose={close}
                    footer={
                        <>
                            <ClientButton label={t('common.cancel')} secondary onPress={close}/>
                            <ClientButton
                                label={t('common.reset')}
                                secondary
                                onPress={() => setDraft(Object.fromEntries(Object.keys(draft).map((key) => [key, ''])))}
                            />
                            <ClientButton
                                label={t('common.confirm')}
                                onPress={() => {
                                    onChange((current) => ({...current, ...draft}));
                                    close();
                                }}
                            />
                        </>
                    }
                >
                    {renderAdvanced(draft, (key, value) => setDraft((current) => current && {
                        ...current,
                        [key]: value
                    }))}
                </NativeResourceDialog>
            )}
        </>
    );
}
