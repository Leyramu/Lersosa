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

const blockedContent = /<(script|style|iframe|object|embed)\b[^>]*>[\s\S]*?<\/\1\s*>/gi;

const allowedTags = new Set([
    'p',
    'br',
    'strong',
    'b',
    'em',
    'i',
    'u',
    'ul',
    'ol',
    'li',
    'blockquote',
    'h1',
    'h2',
    'h3',
    'h4',
    'h5',
    'h6',
    'a',
    'span'
]);

/** 只保留安全标签与 http/https/mailto/# 链接，其余标签与属性一律剥离 */
export function sanitizeRichTextHtml(html: string): string {
    return html
        .replace(blockedContent, '')
        .replace(/<!--[\s\S]*?-->/g, '')
        .replace(/<\/?([a-z0-9]+)([^>]*)>/gi, (match, rawTag: string, rawAttributes: string) => {
            const tag = rawTag.toLowerCase();
            if (!allowedTags.has(tag)) {
                return '';
            }
            if (match.startsWith('</')) {
                return `</${tag}>`;
            }
            if (tag === 'br') {
                return '<br>';
            }
            if (tag !== 'a') {
                return `<${tag}>`;
            }
            const href = rawAttributes.match(/\bhref\s*=\s*["']([^"']+)["']/i)?.[1]?.trim();
            if (!href || !/^(https?:|mailto:|#)/i.test(href)) {
                return '<a>';
            }
            return `<a href="${href.replace(/"/g, '&quot;')}">`;
        });
}
