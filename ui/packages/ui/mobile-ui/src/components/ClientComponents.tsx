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

import {createContext, useContext, type ComponentProps, type ReactNode} from 'react';
import {ActivityIndicator, Text, View, type StyleProp, type ViewStyle, type TextProps} from 'react-native';
import {Button, List, Surface as PaperSurface, TextInput} from 'react-native-paper';
import {useMobileBrand, useMobilePalette} from '../theme/MobileThemeProvider';
import {styles} from './ClientComponents.styles';

export {MobileThemeProvider, TenantBrandProvider, useMobilePalette} from '../theme/MobileThemeProvider';
export {mobilePalettes} from '../theme/tokens';
export type {MobilePalette} from '../theme/tokens';
export const ClientActionContext = createContext<((action: () => void) => void) | null>(null);

export function ClientText({style, ...props}: TextProps) {
    const palette = useMobilePalette();
    return <Text {...props} style={[{color: palette.text}, style]}/>;
}
export function ClientButton({
  label,
  onPress,
  secondary = false,
  disabled = false
}: {
  label: string;
  onPress?: () => void;
  secondary?: boolean;
  disabled?: boolean;
}) {
    const brand = useMobileBrand();
    const palette = useMobilePalette();
    const contextAction = useContext(ClientActionContext);
    if (contextAction)
        return (
            <List.Item
                title={label}
                accessibilityRole="button"
                accessibilityLabel={label}
                disabled={disabled}
                onPress={onPress && (() => contextAction(onPress))}
                style={{minHeight: 52}}
            />
        );
    return (
        <Button
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      mode={secondary ? 'outlined' : 'contained'}
      buttonColor={secondary ? palette.surface : brand.color}
      textColor={secondary ? palette.text : brand.foreground}
      style={[styles.button, secondary && {borderColor: palette.border}]}
      contentStyle={styles.buttonContent}
      labelStyle={styles.buttonLabel}
    >
            {label}
        </Button>
  );
}

export function Surface({
                            children,
                            style,
                            accessibilityViewIsModal
                        }: {
    children: ReactNode;
    style?: StyleProp<ViewStyle>;
    accessibilityViewIsModal?: boolean;
}) {
    const palette = useMobilePalette();
    return (
        <PaperSurface
            elevation={0}
            accessibilityViewIsModal={accessibilityViewIsModal}
            style={[styles.surface, {backgroundColor: palette.surface, borderColor: palette.border}, style]}
        >
            {children}
        </PaperSurface>
    );
}
export function PageHeading({ eyebrow, title, description }: { eyebrow?: string; title: string; description?: string }) {
    const palette = useMobilePalette();
  return (
    <View style={styles.heading}>
        {Boolean(eyebrow) && <Text style={[styles.eyebrow, {color: palette.muted}]}>{eyebrow}</Text>}
        <Text accessibilityRole="header" style={[styles.title, {color: palette.text}]}>
        {title}
      </Text>
        {Boolean(description) && <Text style={[styles.description, {color: palette.muted}]}>{description}</Text>}
    </View>
  );
}
export function ClientState({
  title,
  description,
  loading,
  action,
  onAction
}: {
  title: string;
  description?: string;
  loading?: boolean;
  action?: string;
  onAction?: () => void;
}) {
    const palette = useMobilePalette();
  return (
    <Surface style={styles.state}>
        {loading && <ActivityIndicator color={palette.primary}/>}
        <Text accessibilityRole="header" style={[styles.stateTitle, {color: palette.text}]}>
        {title}
      </Text>
        {Boolean(description) &&
            <Text style={[styles.description, styles.stateDescription, {color: palette.muted}]}>{description}</Text>}
      {action && <ClientButton label={action} onPress={onAction} />}
    </Surface>
  );
}

export function ClientField({label, style, outlineStyle, ...props}: Omit<ComponentProps<typeof TextInput>, 'label'> & {
    label: string
}) {
    const palette = useMobilePalette();
  return (
      <TextInput
          mode="outlined"
          label={label}
          accessibilityLabel={label}
          placeholderTextColor={palette.muted}
          outlineColor={palette.border}
          activeOutlineColor={palette.primary}
          textColor={palette.text}
          style={[styles.field, {backgroundColor: palette.surface}, style]}
          outlineStyle={[styles.fieldOutline, outlineStyle]}
          {...props}
      />
  );
}
