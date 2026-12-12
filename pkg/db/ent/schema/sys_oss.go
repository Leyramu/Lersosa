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

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/leyramu/lersosa/pkg/db/ent/schema/base"
)

// Oss OSS对象存储表实体结构定义.
type Oss struct {
	ent.Schema
}

// Fields OSS对象存储表字段定义.
func (Oss) Fields() []ent.Field {
	return append(
		base.MainFields(
			"oss_id",
			"对象存储ID",
		), append([]ent.Field{
			field.String("object_key").
				Immutable().
				Annotations(entsql.WithComments(true)).
				Comment("对象存储 Key"),

			field.String("file_name").
				MaxLen(255).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("文件名"),

			field.String("original_name").
				MaxLen(255).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("原名"),

			field.String("file_suffix").
				MaxLen(10).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("文件后缀名"),

			field.String("url").
				MaxLen(500).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("URL地址"),

			field.Int64("file_size").
				Default(0).
				NonNegative().
				Annotations(entsql.WithComments(true)).
				Comment("文件大小，单位字节"),

			field.String("content_type").
				MaxLen(100).
				Optional().
				Nillable().
				Annotations(entsql.WithComments(true)).
				Comment("文件 MIME 类型"),

			field.String("service").
				MaxLen(32).
				Default("ceph").
				Annotations(entsql.WithComments(true)).
				Comment("服务商"),

			field.String("ext1").
				MaxLen(255).
				Default("").
				Annotations(entsql.WithComments(true)).
				Comment("扩展字段"),

			base.Flag(
				"is_enable",
				true,
				"是否启用",
			),

			base.Version(),
		}, base.AuditFields()...)...)
}

// Edges OSS对象存储表关联关系.
func (Oss) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).
			Ref("osses").
			Field("tenant_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.WithComments(true)).
			Comment("所属租户"),

		edge.To("stellar_status", Status.Type).
			Unique().
			Annotations(entsql.WithComments(true)).
			Comment("关联的天体状态"),
	}
}

// Indexes OSS对象存储表索引定义.
func (Oss) Indexes() []ent.Index {
	return []ent.Index{
		base.TrigramIndex("sys_oss", "content_type"),
		base.TrigramIndex("sys_oss", "file_name"),
		base.TrigramIndex("sys_oss", "object_key"),
		base.TrigramIndex("sys_oss", "original_name"),
		base.TrigramIndex("sys_oss", "url"),
		base.PageIndex("sys_oss", "id"),

		index.Fields("tenant_id", "create_time").
			StorageKey("idx_oss_tenant_time").
			Annotations(entsql.WithComments(true)),

		index.Fields("tenant_id", "object_key").
			Unique().
			StorageKey("uniq_oss_tenant_object_key").
			Annotations(entsql.WithComments(true)),

		index.Fields("tenant_id", "service").
			StorageKey("idx_oss_tenant_service").
			Annotations(entsql.WithComments(true)),

		index.Fields("tenant_id", "is_enable").
			StorageKey("idx_oss_tenant_status").
			Annotations(entsql.WithComments(true)),
	}
}

// Annotations 配置表名和其他 SQL 设置.
func (Oss) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:  "sys_oss",
			Schema: "resource_svc",
		},
		entsql.WithComments(true),
		schema.Comment("OSS对象存储表"),
	}
}
