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

import "strings"

// TrimOptional 将 optional 指针语义的 *string 去首尾空格后仍以指针返回，nil 保持 nil。
//
// 用途：proto optional string（Go 端 *string）在透传给查询条件时，只整理内容、
// 不折叠存在性——"没传"（nil）与"传了空串"（非 nil 指向 ""）保留区分。
//
// 参数:
//   - value: 待裁剪的字符串指针
//
// 返回:
//   - *string: 入参为 nil 时返回 nil；否则返回指向裁剪后新值的指针
//
// 示例:
//
//	// nil -> nil
//	TrimOptional(nil)
//
//	// " a " -> 指向 "a" 的新指针
//	TrimOptional(pkgPtr.To(" a "))
//
//	// "" -> 指向 "" 的新指针（存在性保留）
//	TrimOptional(new(""))
func TrimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
