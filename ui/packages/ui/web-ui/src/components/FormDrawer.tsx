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

import {Modal, Space, Button} from 'antd';
import type {ReactNode} from 'react';
import type {FormMode} from '../resources/model';
import {useLocale} from '@lersosa/platform-web-runtime';
import './FormDrawer.scss';

type Props = {
    open: boolean;
    mode: FormMode;
    title: string;
    width?: number;
    saving?: boolean;
    children?: ReactNode;
    onClose: () => void;
    onSubmit: () => void;
};

const FormDrawer = ({open, mode, title, width = 640, saving, children, onClose, onSubmit}: Props) => {
    const {t} = useLocale();
    return (
        <Modal
            open={open}
            width={width}
            className="form-drawer"
            styles={{body: {maxHeight: 'calc(100vh - 220px)', overflowY: 'auto'}}}
            title={
                <div>
                    <div style={{fontSize: 16, fontWeight: 600}}>
                        {mode === 'create' ? t('components.formDrawer.createRecord') : t('components.formDrawer.editRecord')}
                    </div>
                    <div style={{fontSize: 12, fontWeight: 400, color: '#909399', marginTop: 2}}>{title}</div>
                </div>
            }
            onCancel={onClose}
            destroyOnHidden
            footer={
                <div style={{display: 'flex', justifyContent: 'center'}}>
                    <Space>
                        <Button onClick={onClose}>{t('common.cancel')}</Button>
                        <Button type="primary" onClick={onSubmit} loading={saving}>
                            {t('common.save')}
                        </Button>
                    </Space>
                </div>
            }
        >
            {children}
        </Modal>
    );
};

export default FormDrawer;

export {FormDrawer};
