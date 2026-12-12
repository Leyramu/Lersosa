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

import {useCallback, useEffect, useRef, useState} from 'react';
import {App} from 'antd';
import {getWebRuntime, useLocale} from '@lersosa/platform-web-runtime';
import type {SystemColumn, SystemDictionaryMap} from '../model';
import type {ResourceImportRow, ResourceImportRules} from '../model/resourceBindings';
import {exportSystemTemplate, MAX_IMPORT_FILE_SIZE, readSystemImport, saveSystemImport} from '../lib/import';

type Options = {
    resource: string;
    label: string;
    columns: SystemColumn[];
    dictionaries: SystemDictionaryMap;
    rules?: ResourceImportRules;
    importFile?: (file: File) => Promise<void>;
    loadRows: () => Promise<void>;
};

export function useResourceImport({resource, label, columns, dictionaries, rules, importFile, loadRows}: Options) {
    const {t} = useLocale();
    const {message, modal} = App.useApp();
    const [importOpen, setImportOpen] = useState(false);
    const [importRows, setImportRows] = useState<ResourceImportRow[]>([]);
    const [importError, setImportError] = useState('');
    const [importBusy, setImportBusy] = useState(false);
    const [importCompleted, setImportCompleted] = useState(false);
    const file = useRef<File | undefined>(undefined);
    const version = useRef(0);
    const request = useRef(false);
    const finished = useRef(false);
    const openedScope = useRef('');

    useEffect(() => () => {
        version.current++;
    }, []);

    const scope = useCallback(() => {
        const auth = getWebRuntime().auth;
        return JSON.stringify([resource, auth?.getTenantId(), auth?.service.getSessionUser()?.userId, !!auth?.getToken()]);
    }, [resource]);

    const openImport = useCallback(() => {
        if (request.current || !importFile) return;
        version.current++;
        file.current = undefined;
        finished.current = false;
        openedScope.current = scope();
        setImportRows([]);
        setImportError('');
        setImportCompleted(false);
        setImportOpen(true);
    }, [importFile, scope]);

    const closeImport = useCallback(() => {
        if (request.current) return;
        version.current++;
        file.current = undefined;
        setImportOpen(false);
    }, []);

    const exportTemplate = useCallback(async () => {
        try {
            await exportSystemTemplate(label, columns, dictionaries, t);
        } catch (error) {
            message.error(error instanceof Error ? error.message : String(error));
        }
    }, [columns, dictionaries, label, message, t]);

    const readImportFile = useCallback(async (input: File) => {
        if (request.current || finished.current) return;
        file.current = undefined;
        setImportRows([]);
        setImportError('');
        if (!/\.xlsx$/i.test(input.name) || input.size > MAX_IMPORT_FILE_SIZE) {
            setImportError(t('components.importDialog.fileFormat'));
            return;
        }
        const current = version.current;
        request.current = true;
        setImportBusy(true);
        try {
            const rows = await readSystemImport(await input.arrayBuffer(), columns, dictionaries, t, rules);
            if (current === version.current) {
                if (openedScope.current !== scope()) throw new Error(t('components.importDialog.interrupted'));
                file.current = input;
                setImportRows(rows);
            }
        } catch (error) {
            if (current === version.current) setImportError(error instanceof Error ? error.message : t('components.importDialog.readFailed'));
        } finally {
            request.current = false;
            if (current === version.current) setImportBusy(false);
        }
    }, [columns, dictionaries, rules, scope, t]);

    const submitImport = useCallback(async () => {
        if (!importFile || !file.current || request.current || finished.current || !importRows.length || importRows.some((row) => row.errors.length)) return;
        const current = version.current;
        const input = file.current;
        request.current = true;
        finished.current = true;
        setImportBusy(true);
        setImportError('');
        try {
            const result = await saveSystemImport(
                importRows,
                async (rows) => {
                    await importFile(input);
                    return rows.map(({row}) => ({row, status: 'success' as const}));
                },
                (rows) => {
                    if (current === version.current) setImportRows(rows);
                },
                t,
                () => current === version.current && openedScope.current === scope(),
                (failure) => {
                    if (current === version.current) modal.error({
                        title: t('common.import'),
                        content: failure,
                        okText: t('common.confirm'),
                        centered: true
                    });
                }
            );
            if (current === version.current && result.some((row) => row.status === 'success')) {
                try {
                    await loadRows();
                } catch {
                    setImportError(t('components.importDialog.refreshFailed'));
                }
            }
        } finally {
            request.current = false;
            if (current === version.current) {
                setImportBusy(false);
                setImportCompleted(true);
            }
        }
    }, [importFile, importRows, loadRows, modal, scope, t]);

    return {
        importOpen, importRows, importError, importBusy, importCompleted,
        importColumns: columns, importSensitiveFields: rules?.sensitiveFields ?? [],
        openImport, closeImport, exportTemplate, readImportFile, submitImport
    };
}
