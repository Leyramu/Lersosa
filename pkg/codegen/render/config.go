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

// TableConfig 表配置渲染输入
type TableConfig struct {
	EntityName     string
	EntityVar      string
	DomainName     string
	ResourceName   string
	ServiceName    string
	GoPackage      string
	APIPackage     string
	ProtoPackage   string
	TableName      string
	DisplayName    string
	Author         string
	TemplateType   string
	Architecture   string
	OutputMode     string
	OutputPath     string
	GenEntSchema   bool
	GenDomain      bool
	GenRepository  bool
	GenUsecase     bool
	GenCommand     bool
	GenQuery       bool
	GenHandler     bool
	GenProto       bool
	GenHTTP        bool
	GenGrpc        bool
	TreeCode       string
	TreeParentCode string
	TreeName       string
}

// IsTree 是否树表模板
func (cfg TableConfig) IsTree() bool { return cfg.TemplateType == TemplateTree }

// IsZipOutput 是否走 zip 输出
func (cfg TableConfig) IsZipOutput() bool { return cfg.OutputMode == OutputModeZip }

// PermissionPrefix 返回权限前缀
func (cfg TableConfig) PermissionPrefix() string { return cfg.ServiceName + ":" + cfg.DomainName }

// ColumnConfig 列配置渲染输入
type ColumnConfig struct {
	ColumnName    string
	ColumnComment string
	GoFieldName   string
	GoFieldType   string
	JSONName      string
	ProtoName     string
	ProtoType     string
	ProtoNumber   int32
	DbType        string
	ConverterExp  string
	IsPk          bool
	IsUnique      bool
	IsIncrement   bool
	IsRequired    bool
	IsNillable    bool
	IsCreate      bool
	IsUpdate      bool
	IsList        bool
	IsDetail      bool
	IsQuery       bool
	IsSensitive   bool
	QueryType     string
	FormType      string
	DictType      string
	DefaultValue  string
	Sort          int32
}

// IsIdentityColumn 是否自增主键列
func (cfg ColumnConfig) IsIdentityColumn() bool { return cfg.IsPk && cfg.IsIncrement }

// 模板类型词汇表
const (
	TemplateCrud         = "crud"
	TemplateTree         = "tree"
	TemplateMasterDetail = "master_detail"
)

// 架构类型词汇表
const (
	ArchitectureDDD     = "ddd"
	ArchitectureCQRS    = "cqrs"
	ArchitectureDDDCQRS = "ddd_cqrs"
)

// 输出方式词汇表
const (
	OutputModeZip  = "zip"
	OutputModeFile = "file"
)
