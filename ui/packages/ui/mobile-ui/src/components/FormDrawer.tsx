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

import {type ReactNode, useRef, useState} from 'react';
import {KeyboardAvoidingView, Modal, Platform, SafeAreaView, ScrollView, View} from 'react-native';
import {ClientButton, ClientText, Surface, useMobilePalette} from '@lersosa/mobile-ui';
import {TouchableRipple} from 'react-native-paper';
import {useLocale} from '@lersosa/platform-web-runtime';
import {styles} from './FormDrawer.styles';

export function NativeResourceDialog({
                                         title,
                                         children,
                                         footer,
                                         onClose,
                                         onDismiss,
                                         visible = true,
                                         scrollable = true
                                     }: {
    title: string;
    children: ReactNode;
    footer?: ReactNode;
    onClose: () => void;
    onDismiss?: () => void;
    visible?: boolean;
    scrollable?: boolean;
}) {
    const palette = useMobilePalette();
    const {t} = useLocale();
    return (
        <Modal visible={visible} transparent animationType="none" onRequestClose={onClose} onDismiss={onDismiss}>
            <SafeAreaView style={styles.scrim}>
                <KeyboardAvoidingView behavior={Platform.OS === 'ios' ? 'padding' : undefined}
                                      style={styles.keyboardArea}>
                    <Surface accessibilityViewIsModal style={[styles.dialog, !scrollable && styles.listDialog]}>
                        <View style={styles.header}>
                            <ClientText accessibilityRole="header" style={styles.title}>
                                {title}
                            </ClientText>
                            <TouchableRipple accessibilityRole="button" accessibilityLabel={t('common.close')}
                                             onPress={onClose} style={styles.close}>
                                <ClientText style={styles.closeGlyph}>{'×'}</ClientText>
                            </TouchableRipple>
                        </View>
                        {scrollable ? (
                            <ScrollView
                                showsVerticalScrollIndicator={false}
                                showsHorizontalScrollIndicator={false}
                                style={styles.scroll}
                                contentContainerStyle={styles.body}
                                keyboardShouldPersistTaps="handled"
                            >
                                {children}
                            </ScrollView>
                        ) : (
                            <View style={[styles.body, styles.listBody]}>{children}</View>
                        )}
                        {footer && <View style={[styles.footer, {borderColor: palette.border}]}>{footer}</View>}
                    </Surface>
                </KeyboardAvoidingView>
            </SafeAreaView>
        </Modal>
    );
}

export function NativeFormDialog({
                                     title,
                                     saving,
                                     children,
                                     onClose,
                                     onSubmit,
                                     validate,
                                     scrollable,
                                     t
                                 }: {
    title: string;
    saving?: boolean;
    children: ReactNode;
    onClose: () => void;
    onSubmit: (onError: (error: string) => void) => void | Promise<void>;
    validate?: () => string | undefined;
    scrollable?: boolean;
    t: (key: string) => string;
}) {
    const [error, setError] = useState<string>();
    const [pending, setPending] = useState(false);
    const submitting = useRef(false);
    const busy = saving || pending;
    const palette = useMobilePalette();
    const cancel = () => {
        if (!saving && !submitting.current) onClose();
    };
    const save = async () => {
        if (saving || submitting.current) return;
        const validationError = validate?.();
        setError(validationError);
        if (validationError) return;
        submitting.current = true;
        setPending(true);
        try {
            await onSubmit(setError);
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : String(failure));
        } finally {
            submitting.current = false;
            setPending(false);
        }
    };
    return (
        <NativeResourceDialog
            title={title}
            scrollable={scrollable}
            onClose={cancel}
            footer={
                <>
                    <ClientButton label={t('common.cancel')} secondary disabled={busy} onPress={cancel}/>
                    <ClientButton label={t(busy ? 'common.loading' : 'common.save')} disabled={busy}
                                  onPress={() => void save()}/>
                </>
            }
        >
            {Boolean(error) && (
                <ClientText accessibilityRole="alert"
                            style={[styles.error, {color: palette.text, backgroundColor: palette.background}]}>
                    {error}
                </ClientText>
            )}
            {children}
        </NativeResourceDialog>
    );
}

export interface FormDrawerProps {
    open: boolean;
    mode?: 'create' | 'edit';
    title: string;
    saving?: boolean;
    children?: ReactNode;
    onClose: () => void;
    onSubmit: () => void;
    t: (key: string) => string;
    scrollable?: boolean;
}

export function FormDrawer({open, title, saving, children, onClose, onSubmit, t, scrollable}: FormDrawerProps) {
    return (
        <NativeResourceDialog
            visible={open}
            title={title}
            scrollable={scrollable}
            onClose={() => {
                if (!saving) onClose();
            }}
            footer={
                <>
                    <ClientButton label={t('common.cancel')} secondary disabled={saving} onPress={onClose}/>
                    <ClientButton label={t(saving ? 'common.loading' : 'common.save')} disabled={saving}
                                  onPress={onSubmit}/>
                </>
            }
        >
            {children}
        </NativeResourceDialog>
    );
}
