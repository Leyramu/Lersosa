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

export type PersistentStoragePort = {
    getItem(this: void, key: string): string | null;
    setItem(this: void, key: string, value: string): void
};

export function createPersistentStorage(port: PersistentStoragePort): Storage {
    const registry = 'lersosa.storage.keys';
    const encoded = (key: string) => 'lersosa.' + Array.from(key, (char) => char.charCodeAt(0).toString(16)).join('-');
    const keys = (): string[] => {
        try {
            const value: unknown = JSON.parse(port.getItem(registry) || '[]');
            return Array.isArray(value) ? value.filter((key): key is string => typeof key === 'string') : [];
        } catch {
            return [];
        }
    };
    const remove = (key: string) => {
        port.setItem(encoded(key), '');
        port.setItem(registry, JSON.stringify(keys().filter((item) => item !== key)));
    };
    return {
        get length() {
            return keys().length;
        },
        key: (index) => keys()[index] ?? null,
        getItem: (key) => (keys().includes(key) ? port.getItem(encoded(key)) : null),
        setItem(this: void, key, value) {
            port.setItem(encoded(key), value);
            const list = keys();
            if (!list.includes(key)) port.setItem(registry, JSON.stringify([...list, key]));
        },
        removeItem: remove,
        clear: () => keys().forEach(remove)
    };
}
