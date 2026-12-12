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
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// ParseStruct 返回与文件名匹配的结构体
func ParseStruct(path string) (StructInfo, error) {
	pkgName, infos, err := parseNamedStructs(path)
	if err != nil {
		return StructInfo{}, err
	}
	want := PascalCase(strings.TrimSuffix(filepath.Base(path), ".go"))
	result := StructInfo{PkgName: pkgName, FieldMap: make(map[string]Field)}
	for _, info := range infos {
		if result.Name != "" && info.Name != want {
			continue
		}
		result.Name = info.Name
		for _, field := range info.Fields {
			result.Fields = append(result.Fields, field)
			result.FieldMap[field.Name] = field
		}
		if info.Name == want {
			break
		}
	}
	return result, nil
}

// ParseAllStructs 返回单个 Go 源文件中所有命名结构体
func ParseAllStructs(path string) ([]StructInfo, error) {
	_, infos, err := parseNamedStructs(path)
	return infos, err
}

// FindStruct 按名返回结构体缺失时为空值
func FindStruct(path, name string) (StructInfo, error) {
	infos, err := ParseAllStructs(path)
	if err != nil {
		return StructInfo{}, err
	}
	for _, info := range infos {
		if info.Name == name {
			return info, nil
		}
	}
	return StructInfo{}, nil
}

// MustParseStruct 解析单个结构体失败即退出
func MustParseStruct(path string) StructInfo {
	info, err := ParseStruct(path)
	if err != nil {
		log.Fatal(err)
	}
	return info
}

// MustParseAllStructs 解析所有结构体失败即退出
func MustParseAllStructs(path string) []StructInfo {
	infos, err := ParseAllStructs(path)
	if err != nil {
		log.Fatal(err)
	}
	return infos
}

// MustFindStruct 按名查找结构体失败即退出
func MustFindStruct(path, name string) StructInfo {
	info, err := FindStruct(path, name)
	if err != nil {
		log.Fatal(err)
	}
	return info
}

// FindStructInDir 在目录内按文件名顺序查找指定结构体
func FindStructInDir(dir, structName string) StructInfo {
	files, _ := os.ReadDir(dir)
	names := make([]string, 0, len(files))
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".go") {
			continue
		}
		names = append(names, f.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		info, err := FindStruct(filepath.Join(dir, name), structName)
		if err == nil && info.Name != "" {
			return info
		}
	}
	return StructInfo{}
}

func parseNamedStructs(path string) (string, []StructInfo, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return "", nil, fmt.Errorf("parse Go source %s: %w", path, err)
	}
	var infos []StructInfo
	ast.Inspect(node, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return true
		}
		info := StructInfo{Name: ts.Name.Name, PkgName: node.Name.Name, FieldMap: make(map[string]Field)}
		for _, f := range st.Fields.List {
			if len(f.Names) == 0 {
				continue
			}
			for _, name := range f.Names {
				field := Field{Name: name.Name, Type: exprString(fset, f.Type)}
				if f.Tag != nil {
					if tag, err := strconv.Unquote(f.Tag.Value); err == nil {
						field.JSONName = strings.Split(reflect.StructTag(tag).Get("json"), ",")[0]
					}
				}
				info.Fields = append(info.Fields, field)
				info.FieldMap[field.Name] = field
			}
		}
		infos = append(infos, info)
		return true
	})
	return node.Name.Name, infos, nil
}

func exprString(fset *token.FileSet, expr ast.Expr) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, expr); err != nil {
		return fmt.Sprintf("%v", expr)
	}
	return buf.String()
}
