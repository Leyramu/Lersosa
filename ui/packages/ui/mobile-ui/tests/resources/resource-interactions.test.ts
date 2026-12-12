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

import {beforeEach, describe, expect, test, vi} from 'vite-plus/test';
import {message, Modal, useResourceInteractions} from '../../src/resources/lib/resourceInteractions';

const alert = vi.hoisted(() => vi.fn());
vi.mock('react-native', () => ({Alert: {alert}, Platform: {OS: 'android'}}));

beforeEach(() => alert.mockClear());

describe('Native resource interactions', () => {
    test('shares stable feedback ports between hooks and static callers', () => {
        expect(useResourceInteractions()).toBe(useResourceInteractions());
        expect(useResourceInteractions()).toEqual({message, modal: Modal});
        message.success('Saved');
        expect(alert).toHaveBeenCalledWith('', 'Saved');
    });

    test('only runs the asynchronous command after confirmation', async () => {
        const onOk = vi.fn().mockResolvedValue(undefined);
        Modal.confirm({
            title: 'Delete',
            content: 'Delete the selection?',
            okText: 'Confirm',
            cancelText: 'Cancel',
            onOk
        });
        expect(onOk).not.toHaveBeenCalled();
        const [title, content, buttons] = alert.mock.calls[0] ?? [];
        expect([title, content]).toEqual(['Delete', 'Delete the selection?']);
        expect(buttons[0]).toMatchObject({text: 'Cancel', style: 'cancel'});
        expect(buttons[0].onPress).toBeUndefined();
        expect(buttons[1].text).toBe('Confirm');
        await buttons[1].onPress();
        expect(onOk).toHaveBeenCalledOnce();
    });

    test('reports a rejected command without an unhandled platform callback rejection', async () => {
        const error = new Error('Permission denied');
        Modal.confirm({
            onOk: async () => {
                throw error;
            }
        });
        const [, , buttons] = alert.mock.calls[0] ?? [];
        await expect(buttons[1].onPress()).resolves.toBeUndefined();
        expect(alert).toHaveBeenLastCalledWith('', 'Permission denied');
    });
});
