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

import {describe, expect, test} from 'vite-plus/test';

import {sanitizeRichTextHtml} from '../../src/resources/lib/html';

describe('rich text html sanitizer', () => {
  test('keeps supported markup and drops executable tags plus unsafe links', () => {
    expect(sanitizeRichTextHtml('<p><strong>公告</strong><script>alert(1)</script><a href="javascript:x">链接</a></p>')).toBe(
      '<p><strong>公告</strong><a>链接</a></p>'
    );
  });

  test('strips attributes and comments from safe markup', () => {
    expect(sanitizeRichTextHtml('<p class="x"><span style="color:red">内容</span><!--c--><br></p>')).toBe('<p><span>内容</span><br></p>');
  });

  test('keeps http, https and mailto anchors', () => {
    expect(sanitizeRichTextHtml('<a href="https://a.test/?q=1">文档</a>')).toBe('<a href="https://a.test/?q=1">文档</a>');
  });

  test('removes embedded frames and objects together with their content', () => {
    expect(sanitizeRichTextHtml('<iframe src="https://a.test"></iframe><p>ok</p>')).toBe('<p>ok</p>');
  });
});
