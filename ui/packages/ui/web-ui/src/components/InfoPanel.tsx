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

import {Col, Form, Input, Row} from 'antd';

export type InfoPanelField = {
    /** 字段标识，作为列表 key */
    name: string;
    label: string;
    value?: string;
    /** 栅格宽度，缺省时按内容自适应不占固定列 */
    span?: number;
    /** 输入框宽度是否随文字长度收缩，默认 true；false 时铺满所在列 */
    fitContent?: boolean;
};

type Props = {
    fields: InfoPanelField[];
    /** 标签列宽（px），默认 96 */
    labelWidth?: number;
    /** 字段整体对齐方式，默认居中 */
    align?: 'start' | 'center' | 'end';
    /** 字段横向间距（px），默认 48 */
    gap?: number;
    className?: string;
};

/**
 * 只读信息面板
 * 只负责不可编辑字段的排布：标签与输入框同行、整体居中、输入框宽度随文字自适应、disabled 置灰
 * 卡片外壳与标题由调用方自行用 Card 承载，避免卡片嵌套
 */
export const InfoPanel = ({fields, labelWidth = 96, align = 'center', gap = 48, className}: Props) => (
    <Form layout="horizontal" labelCol={{flex: `${labelWidth}px`}} className={className}>
        <Row justify={align} gutter={[gap, 16]}>
            {fields.map((field) => {
                const value = field.value ?? '';
                return (
                    <Col key={field.name} span={field.span}>
                        <Form.Item label={field.label} style={{marginBottom: 0}}>
                            <Input disabled value={value}
                                   style={field.fitContent === false ? undefined : {width: fitContentWidth(value)}}/>
                        </Form.Item>
                    </Col>
                );
            })}
        </Row>
    </Form>
);

function fitContentWidth(value: string): string {
    const em = Array.from(value).reduce((acc, char) => acc + (char.charCodeAt(0) < 256 ? 0.6 : 1), 0) + 2;
    return `${Math.min(Math.max(em, 6), 40)}em`;
}

export default InfoPanel;
