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

import {
    createContext,
    useCallback,
    useContext,
    useEffect,
    useRef,
    useState,
    type ComponentProps,
    type ReactNode
} from 'react';
import {Platform, View} from 'react-native';
import {Checkbox, List, TouchableRipple} from 'react-native-paper';
import {ClientButton, ClientState, ClientText, useMobilePalette} from '@lersosa/mobile-ui';
import {NativeResourceDialog} from './FormDrawer';
import {DataPager} from './DataPager';
import {InfoPanel} from './InfoPanel';
import {
    resourceCells,
    resourceRowKey,
    type ResourceCollection,
    type ResourceRecord
} from '../resources/model/resourceTable';
import type {ResourceOption} from '../resources/model/table';
import {styles} from './DataTable.styles';

const DetailActions = createContext<((action: () => void) => void) | null>(null);

export function DataTable({
                              data,
                              onPageChange,
                              onRetry,
                              renderActions,
                              summary,
                              status,
                              selectedKeys = [],
                              onSelectionChange,
                              options,
                              showDetails = true,
                              t
                          }: {
    data: ResourceCollection;
    onPageChange: (page: number) => void;
    onRetry?: () => void;
    renderActions?: (row: ResourceRecord) => ReactNode;
    summary?: (row: ResourceRecord) => { title: string; supporting?: string };
    status?: (row: ResourceRecord) => string;
    selectedKeys?: readonly (string | number)[];
    onSelectionChange?: (keys: (string | number)[]) => void;
    options?: Readonly<Record<string, readonly ResourceOption[]>>;
    showDetails?: boolean;
    t: (key: string) => string;
}) {
    const {rows, tableColumns, dictionaries, currentTable, page, pageCount, filters, loading, saving, error} = data;
    const rowKey = (row: ResourceRecord) => resourceRowKey(row, currentTable);
    const renderRow = (row: ResourceRecord) => {
        const id = rowKey(row);
        const fields = resourceCells(row, tableColumns, dictionaries, options, t);
        const values = fields.map((field) => field.value).filter(Boolean);
        const {title, supporting} = summary?.(row) ?? {title: values[0] ?? '', supporting: values[1]};
        const selected = selectedKeys.some((key) => String(key) === id);
        const actions = renderActions?.(row);
        return (
            <DataTableRow
                key={id}
                summary={title || t('common.detail')}
                supporting={supporting === title ? undefined : supporting}
                status={status?.(row)}
                label={t('common.operation')}
                detailLabel={t('common.detail')}
                cancelLabel={t('common.cancel')}
                selected={selected}
                selectionMode={selectedKeys.length > 0}
                selectionDisabled={saving}
                onToggleSelection={
                    onSelectionChange && id
                        ? () => onSelectionChange(selected ? selectedKeys.filter((key) => String(key) !== id) : [...selectedKeys, id])
                        : undefined
                }
                details={showDetails && fields.length > 0 ? <InfoPanel fields={fields}/> : undefined}
            >
                {actions}
            </DataTableRow>
        );
    };
    return (
        <View style={styles.root}>
            {Boolean(error) && (
                <ClientState title={t('common.error')} description={error ?? undefined}
                             action={onRetry ? t('common.retry') : undefined} onAction={onRetry}/>
            )}
            <DataPager
                page={page}
                rows={rows}
                rowKey={rowKey}
                renderRow={renderRow}
                moreLabel={t('common.loadMore')}
                loading={loading || saving}
                onRefresh={
                    onRetry &&
                    (() => {
                        if (page === 1) onRetry();
                        else onPageChange(1);
                    })
                }
                resetKey={JSON.stringify(Object.entries(filters).sort(([left], [right]) => left.localeCompare(right)))}
                onLoadMore={!error && rows.length && page < pageCount ? () => onPageChange(page + 1) : undefined}
            >
                {rows.map(renderRow)}
            </DataPager>
            {!loading && rows.length === 0 && page <= 1 && <ClientState title={t('common.noData')}/>}
        </View>
    );
}

export function DataTableRow({
                                 summary,
                                 supporting,
                                 status,
                                 label,
                                 detailLabel,
                                 details,
                                 cancelLabel,
                                 selected = false,
                                 selectionMode = false,
                                 selectionDisabled,
                                 onToggleSelection,
                                 children
                             }: {
    summary: string;
    supporting?: string;
    status?: string;
    label: string;
    detailLabel: string;
    details?: ReactNode;
    cancelLabel: string;
    selected?: boolean;
    selectionMode?: boolean;
    selectionDisabled?: boolean;
    onToggleSelection?: () => void;
    children: ReactNode;
}) {
    const [open, setOpen] = useState(false);
    const [showDetails, setShowDetails] = useState(false);
    const pending = useRef<(() => void) | undefined>(undefined);
    const palette = useMobilePalette();
    const dismiss = useCallback(() => {
        const action = pending.current;
        pending.current = undefined;
        action?.();
    }, []);
    useEffect(() => {
        if (open || Platform.OS === 'ios' || !pending.current) return;
        const frame = requestAnimationFrame(dismiss);
        return () => cancelAnimationFrame(frame);
    }, [dismiss, open]);
    const choose = (action: () => void) => {
        if (pending.current) return;
        pending.current = action;
        setOpen(false);
    };
    return (
        <View style={[styles.row, {
            backgroundColor: selected ? palette.primary + '12' : palette.surface,
            borderColor: palette.border
        }]}>
            <TouchableRipple
                accessibilityRole={selectionMode && onToggleSelection ? 'checkbox' : undefined}
                accessibilityLabel={summary}
                accessibilityState={{checked: selectionMode ? selected : undefined, disabled: selectionDisabled}}
                aria-checked={selectionMode ? selected : undefined}
                aria-disabled={selectionDisabled}
                disabled={!onToggleSelection || selectionDisabled}
                onLongPress={onToggleSelection}
                onPress={selectionMode ? onToggleSelection : undefined}
                style={styles.record}
            >
                <View style={styles.recordContent}>
                    {selectionMode && onToggleSelection && (
                        <View pointerEvents="none" aria-hidden accessibilityElementsHidden
                              importantForAccessibility="no-hide-descendants">
                            <Checkbox status={selected ? 'checked' : 'unchecked'} disabled={selectionDisabled}/>
                        </View>
                    )}
                    <View style={styles.summary}>
                        <ClientText style={styles.title}>{summary}</ClientText>
                        {Boolean(supporting) &&
                            <ClientText style={[styles.supporting, {color: palette.muted}]}>{supporting}</ClientText>}
                    </View>
                </View>
            </TouchableRipple>
            {Boolean(status) && <ClientText style={[styles.status, {
                backgroundColor: palette.background,
                color: palette.text
            }]}>{status}</ClientText>}
            {(children || details) && (
                <TouchableRipple
                    accessibilityRole="button"
                    accessibilityLabel={`${summary} · ${label}`}
                    onPress={() => {
                        setShowDetails(false);
                        setOpen(true);
                    }}
                    rippleColor={palette.primary + '1a'}
                    style={styles.action}
                >
                    <ClientText style={[styles.actionGlyph, {color: palette.primary}]}>{'⋯'}</ClientText>
                </TouchableRipple>
            )}
            {(children || details) && (
                <NativeResourceDialog
                    visible={open}
                    title={summary}
                    onClose={() => setOpen(false)}
                    onDismiss={dismiss}
                    footer={<ClientButton secondary label={cancelLabel} onPress={() => setOpen(false)}/>}
                >
                    {showDetails ? (
                        details
                    ) : (
                        <DetailActions.Provider value={choose}>
                            {details &&
                                <ClientButton secondary label={detailLabel} onPress={() => setShowDetails(true)}/>}
                            {children}
                        </DetailActions.Provider>
                    )}
                </NativeResourceDialog>
            )}
        </View>
    );
}

export function ResourceDetailButton({onPress, label, disabled}: ComponentProps<typeof ClientButton>) {
    const closeThen = useContext(DetailActions);
    return (
        <List.Item
            title={label}
            accessibilityLabel={label}
            accessibilityRole="button"
            disabled={disabled}
            style={{minHeight: 52}}
            onPress={onPress && closeThen ? () => closeThen(onPress) : onPress}
        />
    );
}
