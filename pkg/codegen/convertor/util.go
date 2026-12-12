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

package convertor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PascalCase 按下划线转 Pascal 命名规则
func PascalCase(s string) string {
	if s == "" {
		return s
	}
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

// LowerFirst 首字母小写
func LowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// Singularize 应用简单复数转单数规则
func Singularize(s string) string {
	if strings.HasSuffix(s, "ies") && len(s) > 3 {
		return s[:len(s)-3] + "y"
	}
	if strings.HasSuffix(s, "s") && len(s) > 1 {
		return s[:len(s)-1]
	}
	return s
}

// UnderscoreFree 去除全部下划线
func UnderscoreFree(s string) string {
	return strings.ReplaceAll(s, "_", "")
}

// UniqueImports 保留每个导入路径首次出现
func UniqueImports(imports []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, imp := range imports {
		if !seen[imp] {
			result = append(result, imp)
			seen[imp] = true
		}
	}
	return result
}

// BuildImports 按出现顺序引用并去重导入路径
func BuildImports(imports []string) []string {
	var result []string
	seen := make(map[string]bool)
	for _, imp := range imports {
		if !seen[imp] {
			result = append(result, fmt.Sprintf("\"%s\"", imp))
			seen[imp] = true
		}
	}
	return result
}

// ExtractPkgAlias 返回导入路径最后一段
func ExtractPkgAlias(importPath string) string {
	parts := strings.Split(importPath, "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

// FindModuleRoot 向上查找 go.mod 所在目录
func FindModuleRoot(dir string) string {
	dir = filepath.Clean(dir)
	for {
		if fi, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !fi.IsDir() {
			return dir
		}
		d := filepath.Dir(dir)
		if d == dir {
			break
		}
		dir = d
	}
	return ""
}

// ModuleName 读取 module 声明
func ModuleName(moduleRoot string) string {
	modContent, _ := os.ReadFile(filepath.Join(moduleRoot, "go.mod"))
	for line := range strings.SplitSeq(string(modContent), "\n") {
		if after, ok := strings.CutPrefix(line, "module "); ok {
			return strings.TrimSpace(after)
		}
	}
	return ""
}

// UsesPtrUtil 判断映射是否引用 ptrutil
func UsesPtrUtil(convertors []ConvertorFunc) bool {
	return UsesAny(convertors, "ptrutil.")
}

// UsesSlicesClone 判断映射是否引用 slices.Clone
func UsesSlicesClone(convertors []ConvertorFunc) bool {
	return UsesAny(convertors, "slices.Clone(")
}
