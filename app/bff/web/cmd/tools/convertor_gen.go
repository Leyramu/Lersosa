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

package main

import (
	"github.com/leyramu/lersosa/pkg/codegen/convertor"
)

// generateConvertor 以约定式引擎产出「当前 go:generate 目录」对应资源的 ACL 生成文件。
// domain/resource 由运行目录 internal/acl/<domain>/<resource>/convertor 反推，
// model 由 pb 的 {Model}GetReply（缺省时 {Model}PageReply_{Model}）反推，
// Get/Page/Save/Modify 按 pb 实际存在的类型按需生成，无 pb 来源的聚合字段自动跳过、
// *int32→枚举指针等按类型策略自动生成 helper。因此新增资源完全不改动本文件，
// 非 CRUD payload 从 API 目录下的 acl.json 读取例外映射，命令无需参数。
func generateConvertor() (string, error) {
	return convertor.GenerateGraphQLACL(convertor.ACLResource{})
}
