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

// OssConfig 对象存储配置表实体结构定义.
type OssConfig struct {
	ent.Schema
}

// Fields 对象存储配置表字段定义.
func (OssConfig) Fields() []ent.Field {
	return append(
		base.MainFields(
			"oss_config_id",
			"对象存储配置ID",
		), append([]ent.Field{
			field.String("config_key").
				MaxLen(20).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("配置KEY"),

			field.String("access_key").
				MaxLen(255).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("accessKey"),

			field.String("secret_key").
				MaxLen(255).
				NotEmpty().
				Sensitive().
				Annotations(entsql.WithComments(true)).
				Comment("秘钥"),

			field.String("bucket_name").
				MaxLen(255).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("桶名称"),

			field.String("prefix").
				MaxLen(255).
				Optional().
				Nillable().
				Annotations(entsql.WithComments(true)).
				Comment("前缀"),

			field.String("endpoint").
				MaxLen(255).
				NotEmpty().
				Annotations(entsql.WithComments(true)).
				Comment("访问站点"),

			field.String("domain").
				MaxLen(255).
				Optional().
				Nillable().
				Annotations(entsql.WithComments(true)).
				Comment("自定义域名"),

			field.String("region").
				MaxLen(255).
				Optional().
				Nillable().
				Annotations(entsql.WithComments(true)).
				Comment("域"),

			field.String("access_policy").
				MaxLen(32).
				Default("public").
				Annotations(entsql.WithComments(true)).
				Comment("桶权限类型"),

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
				"is_https",
				false,
				"是否 HTTPS",
			),

			base.Flag(
				"is_default",
				false,
				"是否默认配置",
			),

			base.Flag(
				"is_enable",
				true,
				"是否启用",
			),

			base.Version(),
		}, base.AuditFields()...)...)
}

// Edges 对象存储配置表关联关系.
func (OssConfig) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).
			Ref("oss_configs").
			Field("tenant_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.WithComments(true)).
			Comment("所属租户"),
	}
}

// Indexes 对象存储配置表索引定义.
func (OssConfig) Indexes() []ent.Index {
	return []ent.Index{
		base.TrigramIndex("sys_oss_config", "bucket_name"),
		base.TrigramIndex("sys_oss_config", "config_key"),
		base.PageIndex("sys_oss_config", "id"),

		index.Fields("tenant_id", "config_key").
			Unique().
			StorageKey("uniq_oss_config_tenant_key").
			Annotations(entsql.WithComments(true)),

		index.Fields("tenant_id", "is_default").
			StorageKey("idx_oss_config_tenant_default").
			Annotations(entsql.WithComments(true)),

		index.Fields("tenant_id", "is_enable").
			StorageKey("idx_oss_config_tenant_status").
			Annotations(entsql.WithComments(true)),

		index.Fields("tenant_id", "service").
			StorageKey("idx_oss_config_tenant_service").
			Annotations(entsql.WithComments(true)),
	}
}

// Annotations 配置表名和其他 SQL 设置.
func (OssConfig) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:  "sys_oss_config",
			Schema: "resource_svc",
		},
		entsql.WithComments(true),
		schema.Comment("对象存储配置表"),
	}
}
