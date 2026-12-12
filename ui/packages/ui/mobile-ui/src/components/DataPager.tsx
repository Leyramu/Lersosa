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

import {type ReactElement, useCallback, useEffect, useRef, useState} from 'react';
import {
    ActivityIndicator,
    FlatList,
    type GestureResponderEvent,
    type NativeScrollEvent,
    type NativeSyntheticEvent,
    Platform,
    View
} from 'react-native';
import {useMobilePalette} from '@lersosa/mobile-ui';
import {styles} from './DataPager.styles';

export function usePullToRefresh(onRefresh: (() => void) | undefined, loading = false) {
    const current = useRef({onRefresh, loading, offset: 0, startedAtTop: false, x: 0, y: 0});
    useEffect(() => {
        current.current.onRefresh = onRefresh;
        current.current.loading = loading;
    }, [onRefresh, loading]);
    const start = useCallback((event: GestureResponderEvent) => {
        current.current.startedAtTop = current.current.offset <= 0;
        current.current.x = event.nativeEvent.pageX;
        current.current.y = event.nativeEvent.pageY;
        return false;
    }, []);
    const move = useCallback((event: GestureResponderEvent) => {
        const dy = event.nativeEvent.pageY - current.current.y;
        const dx = event.nativeEvent.pageX - current.current.x;
        return Boolean(current.current.onRefresh && !current.current.loading && current.current.startedAtTop && dy > 12 && dy > Math.abs(dx) * 1.5);
    }, []);
    const release = useCallback((event: GestureResponderEvent) => {
        const ready = current.current.startedAtTop && !current.current.loading && event.nativeEvent.pageY - current.current.y >= 64;
        current.current.startedAtTop = false;
        if (ready) current.current.onRefresh?.();
    }, []);
    return {
        panHandlers: Platform.OS === 'web' ? {
            onStartShouldSetResponder: start,
            onMoveShouldSetResponderCapture: move,
            onResponderMove: (event: GestureResponderEvent) => event.preventDefault(),
            onResponderRelease: release
        } : {},
        onScroll: (event: NativeSyntheticEvent<NativeScrollEvent>) => {
            current.current.offset = event.nativeEvent.contentOffset.y;
        }
    };
}

export function DataPager<T>({
                                 page,
                                 resetKey,
                                 rows,
                                 rowKey,
                                 renderRow,
                                 moreLabel,
                                 loading,
                                 onLoadMore,
                                 onRefresh,
                                 children
                             }: {
    page: number;
    resetKey?: string;
    rows: readonly T[];
    rowKey: (row: T) => string;
    renderRow: (row: T) => ReactElement;
    moreLabel: string;
    loading?: boolean;
    onLoadMore?: () => void;
    onRefresh?: () => void;
    children: ReactElement[];
}) {
    const [saved, setSaved] = useState<{ resetKey?: string; pages: { page: number; rows: readonly T[] }[] }>();
    const requested = useRef<{ page: number; resetKey?: string; rows: readonly T[] } | undefined>(undefined);
    const palette = useMobilePalette();
    const earlier = saved?.resetKey === resetKey ? (saved?.pages.filter((entry) => entry.page < page) ?? []) : [];
    const previous = useRef<{ page: number; rows: readonly T[]; resetKey?: string } | undefined>(undefined);
    useEffect(() => {
        if (loading) return;
        const prior = previous.current;
        previous.current = {page, rows, resetKey};
        if (prior?.page === page && prior.resetKey === resetKey && prior.rows !== rows && earlier.length > 0 && onRefresh) {
            setSaved(undefined);
            requested.current = undefined;
            onRefresh();
        }
    }, [page, rows, resetKey, loading, onRefresh, earlier.length]);
    const currentKeys = new Set(rows.map(rowKey));
    const earlierRows = earlier
        .flatMap((entry) => entry.rows)
        .filter((row) => {
            const key = rowKey(row);
            if (!key) return !rows.includes(row);
            if (currentKeys.has(key)) return false;
            currentKeys.add(key);
            return true;
        });
    const refresh = onRefresh && (() => {
        requested.current = undefined;
        setSaved(undefined);
        onRefresh();
    });
    const pull = usePullToRefresh(refresh, loading);
    return (
        <View style={styles.root} {...pull.panHandlers}>
            <FlatList
                data={[...earlierRows.map(renderRow), ...children]}
                keyExtractor={(item, index) => String(item.key ?? index)}
                renderItem={({item}) => item}
                style={styles.viewport}
                contentContainerStyle={styles.list}
                showsVerticalScrollIndicator={false}
                showsHorizontalScrollIndicator={false}
                keyboardShouldPersistTaps="handled"
                keyboardDismissMode="on-drag"
                onScroll={pull.onScroll}
                scrollEventThrottle={16}
                onEndReachedThreshold={0.3}
                onEndReached={() => {
                    if (!onLoadMore || loading || (requested.current?.page === page && requested.current.resetKey === resetKey)) return;
                    if (requested.current && requested.current.resetKey === resetKey && requested.current.rows === rows && requested.current.page < page)
                        return;
                    requested.current = {page, resetKey, rows};
                    setSaved({resetKey, pages: [...earlier, {page, rows}]});
                    onLoadMore();
                }}
                refreshing={Boolean(loading && page === 1)}
                onRefresh={refresh}
                ListFooterComponent={loading ? <ActivityIndicator accessibilityLabel={moreLabel} color={palette.primary}
                                                                  style={styles.footer}/> : undefined}
            />
        </View>
    );
}
