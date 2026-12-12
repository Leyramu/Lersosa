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

package strutil

import "testing"

// TestTrimOptional 钉死 *string→*string 的契约：nil 透传、非 nil 去空格后仍以新指针返回
func TestTrimOptional(t *testing.T) {
	if got := TrimOptional(nil); got != nil {
		t.Fatalf("nil must stay nil, got %q", *got)
	}

	value := "  sys_show_hide  "
	got := TrimOptional(&value)
	if got == nil {
		t.Fatal("non-nil input must yield non-nil pointer")
	}
	if *got != "sys_show_hide" {
		t.Fatalf("expected trimmed content, got %q", *got)
	}
	if got == &value {
		t.Fatal("must return a new pointer, not alias the input")
	}

	// 显式空串：保留非 nil 指针，存在性不折叠
	empty := ""
	if got := TrimOptional(&empty); got == nil || *got != "" {
		t.Fatalf("explicit empty string must stay a set pointer, got %v", got)
	}

	// 纯空白串：trim 为空串但仍非 nil
	blank := "   "
	if got := TrimOptional(&blank); got == nil || *got != "" {
		t.Fatalf("blank string must trim to empty set pointer, got %v", got)
	}
}
