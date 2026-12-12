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

package render

import (
	"fmt"
	"strings"
)

// MapDBType 将物理类型映射为目标语言类型；64 位整数在 JS 中使用字符串。
func MapDBType(dbType, language string, isID bool) (string, error) {
	db := strings.ToLower(strings.TrimSpace(dbType))
	if i := strings.IndexByte(db, '('); i >= 0 {
		db = db[:i]
	}
	db = strings.TrimSuffix(db, " unsigned")
	kind := ""
	switch db {
	case "smallint", "int2", "integer", "int", "int4", "tinyint", "serial", "smallserial":
		kind = "int"
	case "bigint", "int8", "bigserial":
		kind = "int64"
	case "numeric", "decimal", "money":
		kind = "decimal"
	case "real", "float", "float4", "float8", "double", "double precision":
		kind = "float"
	case "bool", "boolean":
		kind = "bool"
	case "date", "datetime", "timestamp", "timestamptz", "timestamp with time zone", "timestamp without time zone", "time":
		kind = "time"
	case "json", "jsonb":
		kind = "json"
	case "bytea", "blob", "binary", "varbinary":
		kind = "bytes"
	case "varchar", "character varying", "char", "character", "text", "uuid", "citext":
		kind = "string"
	default:
		return "", fmt.Errorf("不支持的数据库类型: %s", dbType)
	}
	types := map[string]map[string]string{
		"go":         {"int": "int32", "int64": "int64", "decimal": "string", "float": "float64", "bool": "bool", "time": "time.Time", "json": "map[string]any", "bytes": "[]byte", "string": "string"},
		"typescript": {"int": "number", "int64": "string", "decimal": "string", "float": "number", "bool": "boolean", "time": "string", "json": "Record<string, unknown>", "bytes": "string", "string": "string"},
		"rust":       {"int": "i32", "int64": "i64", "decimal": "String", "float": "f64", "bool": "bool", "time": "String", "json": "serde_json::Value", "bytes": "Vec<u8>", "string": "String"},
	}
	language = strings.ToLower(language)
	if language == "ts" {
		language = "typescript"
	}
	if types[language] == nil {
		return "", fmt.Errorf("不支持的目标语言: %s", language)
	}
	if isID && language == "typescript" {
		return "string", nil
	}
	return types[language][kind], nil
}
