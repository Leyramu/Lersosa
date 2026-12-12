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

import {createContext, useCallback, useEffect, useRef, useState, type ReactNode} from 'react';
import {Platform, View} from 'react-native';
import {TouchableRipple} from 'react-native-paper';
import {ClientActionContext, ClientText, useMobilePalette} from '@lersosa/mobile-ui';
import {styles} from './Toolbar.styles';
import {NativeResourceDialog} from './FormDrawer';

export const ToolbarDismiss = createContext<(() => void) | undefined>(undefined);

export function Toolbar({
                            filterLabel,
                            moreLabel,
                            children
                        }: {
    filterLabel?: string;
    moreLabel: string;
    children: [ReactNode, ReactNode, ReactNode];
}) {
    const [open, setOpen] = useState<'filter' | 'more'>();
    const [closing, setClosing] = useState(false);
    const pending = useRef<(() => void) | undefined>(undefined);
    const dismiss = useCallback(() => {
        const action = pending.current;
        pending.current = undefined;
        setOpen(undefined);
        setClosing(false);
        action?.();
    }, []);
    useEffect(() => {
        if (!closing || Platform.OS === 'ios') return;
        const frame = requestAnimationFrame(dismiss);
        return () => cancelAnimationFrame(frame);
    }, [closing, dismiss]);
    const close = () => setClosing(true);
    const palette = useMobilePalette();
    const [primary, filters, more] = children;
    const toggle = (kind: 'filter' | 'more', label: string) => (
        <TouchableRipple
            accessibilityRole="button"
            accessibilityLabel={label}
            aria-expanded={open === kind}
            onPress={() => {
                setClosing(false);
                setOpen(kind);
            }}
            rippleColor={palette.primary + '1a'}
            style={[styles.toggle, {backgroundColor: open === kind ? palette.primary + '1a' : palette.surface}]}
        >
            {kind === 'filter' ? (
                <View style={styles.filterGlyph}>
                    {[20, 14, 6].map((width) => (
                        <View key={width}
                              style={{width, height: 2, borderRadius: 1, backgroundColor: palette.primary}}/>
                    ))}
                </View>
            ) : (
                <ClientText style={[styles.label, {color: palette.text}]}>{'⋯'}</ClientText>
            )}
        </TouchableRipple>
    );
    return (
        <View style={styles.root}>
            <View style={styles.row}>
                {primary}
                <View style={styles.spacer}/>
                {filterLabel && toggle('filter', filterLabel)}
                {more != null && toggle('more', moreLabel)}
            </View>
            {open && (
                <NativeResourceDialog visible={!closing}
                                      title={open === 'filter' ? (filterLabel ?? moreLabel) : moreLabel} onClose={close}
                                      onDismiss={dismiss}>
                    {open === 'filter' ? (
                        <ToolbarDismiss.Provider value={close}>{filters}</ToolbarDismiss.Provider>
                    ) : (
                        <ClientActionContext.Provider
                            value={(action) => {
                                pending.current = action;
                                close();
                            }}
                        >
                            <View style={styles.actions}>{more}</View>
                        </ClientActionContext.Provider>
                    )}
                </NativeResourceDialog>
            )}
        </View>
    );
}
