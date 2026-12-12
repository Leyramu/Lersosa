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

import {expect, test, vi} from 'vite-plus/test';
import {renderToStaticMarkup} from 'react-dom/server';
import type {ComponentProps, PropsWithChildren} from 'react';
import type {EnrichedTextInput} from 'react-native-enriched-html';
import {RichTextEditor} from '../../src/components/RichTextEditor';

const editor = vi.hoisted(() => ({input: vi.fn()}));
vi.mock('react-native', () => vi.importActual('react-native-web'));
vi.mock('react-native-paper', () => ({
    Button: ({children}: PropsWithChildren) => <button>{children}</button>,
    Surface: ({children}: PropsWithChildren) => <section>{children}</section>
}));
vi.mock('react-native-enriched-html', () => ({
    EnrichedTextInput: (props: ComponentProps<typeof EnrichedTextInput>) => {
        editor.input(props);
        return null;
    },
    EnrichedText: ({children}: PropsWithChildren) => <article>{children}</article>
}));
vi.mock('@lersosa/mobile-ui', () => ({
    useMobilePalette: () => ({
        border: '#ddd',
        text: '#111',
        muted: '#666',
        primary: '#347'
    })
}));
vi.mock('@lersosa/platform-web-runtime', () => ({useLocale: () => ({t: (key: string) => key})}));

test('the Paper toolbar and native editor keep HTML as the controlled value', () => {
    const original = '<p><strong>Notice</strong></p>';
    const next = '<ol><li><p><em>Updated</em></p></li></ol>';
    const onChange = vi.fn();
    const markup = renderToStaticMarkup(<RichTextEditor value={original} onChange={onChange}/>);
    for (const command of ['bold', 'italic', 'unorderedList', 'orderedList']) expect(markup).toContain(`components.richTextEditor.${command}`);
    expect(editor.input).toHaveBeenCalledWith(expect.objectContaining({defaultValue: original}));
    const [input] = editor.input.mock.lastCall as [ComponentProps<typeof EnrichedTextInput>];
    input.onChangeHtml?.({nativeEvent: {value: next}} as Parameters<NonNullable<typeof input.onChangeHtml>>[0]);
    expect(onChange).toHaveBeenCalledWith(next);
    expect(renderToStaticMarkup(<RichTextEditor value={next} readOnly/>)).not.toContain('<button');
});
