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

import {useEffect, useRef, useState} from 'react';
import {View} from 'react-native';
import {Button, Surface} from 'react-native-paper';
import {
    EnrichedText,
    EnrichedTextInput,
    type EnrichedTextInputInstance,
    type OnChangeStateEvent
} from 'react-native-enriched-html';
import {useLocale} from '@lersosa/platform-web-runtime';
import {useMobilePalette} from '@lersosa/mobile-ui';
import {styles} from './RichTextEditor.styles';

const methods = {
    bold: 'toggleBold',
    italic: 'toggleItalic',
    unorderedList: 'toggleUnorderedList',
    orderedList: 'toggleOrderedList'
} as const;
export type RichTextCommandKey = keyof typeof methods;
const commands = Object.keys(methods) as RichTextCommandKey[];

export function RichTextEditor({
                                   value,
                                   onChange,
                                   readOnly = false,
                                   placeholder,
                                   ariaLabel,
                                   minHeight = 112
                               }: {
    value: string;
    onChange?: (html: string) => void;
    readOnly?: boolean;
    placeholder?: string;
    ariaLabel?: string;
    minHeight?: number;
}) {
    const {t} = useLocale();
    const palette = useMobilePalette();
    const editor = useRef<EnrichedTextInputInstance>(null);
    const applied = useRef(value);
    const [format, setFormat] = useState<OnChangeStateEvent>();
    const label = ariaLabel ?? t('components.richTextEditor.ariaLabel');

    useEffect(() => {
        if (applied.current === value || !editor.current) return;
        applied.current = value;
        editor.current.setValue(value);
    }, [value, readOnly]);

    if (readOnly)
        return (
            <EnrichedText selectable style={{...styles.preview, color: palette.text}}>
                {value}
            </EnrichedText>
        );

    return (
        <Surface elevation={0}
                 style={[styles.surface, {borderColor: palette.border, backgroundColor: palette.surface}]}>
            <View style={[styles.toolbar, {backgroundColor: palette.background, borderColor: palette.border}]}>
                {commands.map((command) => (
                    <Button
                        key={command}
                        mode={format?.[command].isActive ? 'contained-tonal' : 'text'}
                        disabled={format?.[command].isBlocking}
                        textColor={palette.primary}
                        contentStyle={styles.command}
                        onPress={() => editor.current?.[methods[command]]()}
                    >
                        {t(`components.richTextEditor.${command}`)}
                    </Button>
                ))}
            </View>
            <EnrichedTextInput
                ref={editor}
                defaultValue={value}
                accessibilityLabel={label}
                placeholder={placeholder ?? t('components.richTextEditor.placeholder')}
                placeholderTextColor={palette.muted}
                style={{...styles.input, minHeight, color: palette.text}}
                onChangeState={(event) => setFormat(event.nativeEvent)}
                onChangeHtml={(event) => {
                    const html = event.nativeEvent.value;
                    applied.current = html;
                    onChange?.(html);
                }}
            />
        </Surface>
    );
}
