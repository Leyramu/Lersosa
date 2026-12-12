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

package timeutil

import (
	"fmt"
	"time"
)

// ParseFlexible 灵活解析时间字符串，支持多种常见格式。
//
// 支持的格式:
//   - RFC3339 (2006-01-02T15:04:05Z07:00)
//   - 标准日期时间 (2006-01-02 15:04:05)
//   - 纯日期 (2006-01-02)
//
// 参数:
//   - value: 时间字符串
//
// 返回:
//   - time.Time: 解析后的时间，如果解析失败返回零值
//   - error: 解析错误，如果 value 为空或格式不支持则返回错误
//
// 示例:
//
//	// RFC3339 格式
//	t, err := timeutil.ParseFlexible("2024-01-15T10:30:00Z")
//
//	// 标准日期时间格式
//	t, err := timeutil.ParseFlexible("2024-01-15 10:30:00")
//
//	// 纯日期格式
//	t, err := timeutil.ParseFlexible("2024-01-15")
func ParseFlexible(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, fmt.Errorf("时间字符串为空")
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析时间字符串: %s", value)
}

// ParseOptionalFlexible 灵活解析可选时间字符串 空字符串返回nil
func ParseOptionalFlexible(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := ParseFlexible(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
