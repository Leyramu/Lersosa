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

// Package query 提供跨实体复用的 ent 查询条件收集器 将 mapper 中重复的“字段命中才追加谓词”判断收敛到公共层
package query

import (
	"strings"
	"time"

	entsql "entgo.io/ent/dialect/sql"
)

// Pred 约束 ent 生成的实体谓词类型 其底层均为 func(*entsql.Selector)
type Pred interface {
	~func(*entsql.Selector)
}

// Cond 按字段增量收集谓词 仅在查询值有效时追加对应条件
type Cond[P Pred] struct {
	preds []P
}

// New 创建空的条件收集器
func New[P Pred]() *Cond[P] {
	return &Cond[P]{}
}

// IDs 非空 ID 集合时追加主键 IN 谓词
func (c *Cond[P]) IDs(field string, ids []int64) *Cond[P] {
	return c.In(field, ids)
}

// In 非空整型集合时追加指定字段的 IN 谓词
func (c *Cond[P]) In(field string, ids []int64) *Cond[P] {
	if len(ids) > 0 {
		c.add(entsql.FieldIn(field, ids...))
	}
	return c
}

// Text 非空文本时追加忽略大小写包含谓词
func (c *Cond[P]) Text(field, value string) *Cond[P] {
	value = NormalizeText(value)
	if value != "" {
		c.add(entsql.FieldContainsFold(field, value))
	}
	return c
}

// StrEq 非空文本时追加相等谓词
func (c *Cond[P]) StrEq(field, value string) *Cond[P] {
	value = NormalizeText(value)
	if value != "" {
		c.add(entsql.FieldEQ(field, value))
	}
	return c
}

// NormalizeText normalizes search input before predicates or dependent lookups.
func NormalizeText(value string) string {
	return strings.TrimSpace(value)
}

// OptText 指针文本非空且非零值时追加忽略大小写包含谓词
func (c *Cond[P]) OptText(field string, value *string) *Cond[P] {
	if value != nil {
		return c.Text(field, *value)
	}
	return c
}

// OptStrEq 指针文本非空且非零值时追加相等谓词
func (c *Cond[P]) OptStrEq(field string, value *string) *Cond[P] {
	if value != nil {
		return c.StrEq(field, *value)
	}
	return c
}

// OptBool 指针布尔非空时追加相等谓词
func (c *Cond[P]) OptBool(field string, value *bool) *Cond[P] {
	if value != nil {
		c.add(entsql.FieldEQ(field, *value))
	}
	return c
}

// OptInt64Eq 指针整型非空时追加相等谓词
func (c *Cond[P]) OptInt64Eq(field string, value *int64) *Cond[P] {
	if value != nil {
		c.add(entsql.FieldEQ(field, *value))
	}
	return c
}

// OptInt64NonZeroEq 指针整型非空且非零值时追加相等谓词
func (c *Cond[P]) OptInt64NonZeroEq(field string, value *int64) *Cond[P] {
	if value != nil && *value != 0 {
		c.add(entsql.FieldEQ(field, *value))
	}
	return c
}

// TimeRange 起止时间非零时追加区间谓词
func (c *Cond[P]) TimeRange(field string, beginTime, endTime time.Time) *Cond[P] {
	if !beginTime.IsZero() {
		c.add(entsql.FieldGTE(field, beginTime))
	}
	if !endTime.IsZero() {
		c.add(entsql.FieldLTE(field, endTime))
	}
	return c
}

// Preds 返回收集到的谓词 供 query.Where 展开
func (c *Cond[P]) Preds() []P {
	return c.preds
}

// When 条件对象为 nil 表示无模糊筛选 跳过其字段谓词 仅保留主键与时间范围等非条件项
func When[C any, P Pred](c *Cond[P], condition *C, apply func(*Cond[P], *C)) *Cond[P] {
	if condition == nil {
		return c
	}
	apply(c, condition)
	return c
}

// add 将底层 sql 谓词函数转换为实体谓词后追加
func (c *Cond[P]) add(f func(*entsql.Selector)) {
	c.preds = append(c.preds, P(f))
}
