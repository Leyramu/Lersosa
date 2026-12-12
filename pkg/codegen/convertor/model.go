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

// Field 显式命名的结构体字段
type Field struct {
	Name     string
	Type     string
	JSONName string
}

// StructInfo 生成器解析出的结构体视图
type StructInfo struct {
	Name     string
	PkgName  string
	Fields   []Field
	FieldMap map[string]Field
}

// Mapping 源字段到目标字段的赋值
type Mapping struct {
	SrcField   string
	DstField   string
	Conversion string
}

// ConvertorFunc 单个生成的转换函数
type ConvertorFunc struct {
	FuncName         string
	Comment          string
	SrcTypeRef       string
	Parameters       string
	AdditionalParams string
	NormalizeNil     bool
	DstTypeRef       string
	Mappings         []Mapping
	Body             string
	Aggregate        bool
}

// CompositionSource 标识源参数及模块内的结构体声明；普通源必需且会自动匹配字段。
type CompositionSource struct {
	Parameter string
	File      string
	Type      string
	Slice     bool // 集合源逐项内联构造客户端字段；nil 集合转换为空集合。
	Optional  bool // 可选对象内联构造；nil 不阻断整体结果。
}

// StructComposition 声明多源组合；Fields 指定 parameter.Field 或内联构造匿名客户端字段的 parameter。
type StructComposition struct {
	FuncName   string
	Sources    []CompositionSource
	TargetFile string
	TargetType string
	Fields     map[string]string
}

// InfraData 共享转换器渲染输入
type InfraData struct {
	Package    string
	Imports    []string
	Convertors []ConvertorFunc
	ExtraCode  string
}

// MatchPolicy 服务专属字段与转换规则
type MatchPolicy struct {
	FindField  func(Field, StructInfo) *Field
	Compatible func(srcType, dstType string) bool
	Convert    func(srcField, dstField Field, srcVar string) string
}
