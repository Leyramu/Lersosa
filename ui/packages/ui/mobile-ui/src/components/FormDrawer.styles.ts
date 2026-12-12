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

import {StyleSheet} from 'react-native';
import {radius, space, touchTarget} from '../styles/variables';

export const styles = StyleSheet.create({
    scrim: {flex: 1, backgroundColor: 'rgba(0, 0, 0, 0.48)'},
    keyboardArea: {flex: 1, justifyContent: 'center', padding: space.lg},
    dialog: {
        alignSelf: 'center',
        width: '100%',
        maxWidth: 440,
        maxHeight: '100%',
        borderRadius: radius.xl,
        padding: 0,
        gap: 0
    },
    listDialog: {height: '85%'},
    listBody: {flex: 1, minHeight: 0},
    header: {flexDirection: 'row', alignItems: 'center', padding: space.md, gap: space.sm},
    title: {flex: 1, fontSize: 20, lineHeight: 26, fontWeight: '700'},
    close: {
        width: touchTarget,
        height: touchTarget,
        alignItems: 'center',
        justifyContent: 'center',
        borderRadius: radius.lg
    },
    closeGlyph: {fontSize: 28, lineHeight: 32},
    scroll: {flexGrow: 0, flexShrink: 1},
    body: {paddingHorizontal: space.lg, paddingBottom: space.md, gap: space.md},
    footer: {
        flexDirection: 'row',
        flexWrap: 'wrap',
        justifyContent: 'flex-end',
        gap: space.sm,
        padding: space.md,
        borderTopWidth: StyleSheet.hairlineWidth
    },
    error: {padding: space.md, borderRadius: radius.sm, fontSize: 14, lineHeight: 20, fontWeight: '600'}
});
