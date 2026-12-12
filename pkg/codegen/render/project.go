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

// Project 是与数据库实现和传输协议无关的单目标生成快照。
type Project struct {
	Table     TableMetadata  `json:"table"`
	Target    TargetConfig   `json:"target"`
	Domain    DomainMapping  `json:"domain"`
	Fields    []FieldMapping `json:"fields"`
	Pages     []Page         `json:"pages"`
	Features  []Feature      `json:"features"`
	Templates []TemplateSpec `json:"templates"`
}

type TableMetadata struct {
	ID           int64            `json:"id,string"`
	DataName     string           `json:"data_name"`
	SchemaName   string           `json:"schema_name"`
	TableName    string           `json:"table_name"`
	TableComment string           `json:"table_comment"`
	Columns      []PhysicalColumn `json:"columns"`
}

type PhysicalColumn struct {
	ID                int64          `json:"id,string"`
	ColumnName        string         `json:"column_name"`
	ColumnComment     string         `json:"column_comment"`
	DBType            string         `json:"db_type"`
	IsPrimaryKey      bool           `json:"is_primary_key"`
	IsIdentity        bool           `json:"is_identity"`
	IsNullable        bool           `json:"is_nullable"`
	IsUnique          bool           `json:"is_unique"`
	DefaultExpression string         `json:"default_expression"`
	OrdinalPosition   int32          `json:"ordinal_position"`
	Metadata          map[string]any `json:"metadata"`
}

type TargetConfig struct {
	ID               int64          `json:"id,string"`
	TableID          int64          `json:"table_id,string"`
	TargetName       string         `json:"target_name"`
	Language         string         `json:"language"`
	LanguageVersion  string         `json:"language_version"`
	Framework        string         `json:"framework"`
	FrameworkVersion string         `json:"framework_version"`
	ORM              string         `json:"orm"`
	Architecture     string         `json:"architecture"`
	TemplateSet      string         `json:"template_set"`
	OutputMode       string         `json:"output_mode"`
	OutputPath       string         `json:"output_path"`
	Transport        []string       `json:"transport"`
	Config           map[string]any `json:"config"`
}

type DomainMapping struct {
	ID            int64          `json:"id,string"`
	TargetID      int64          `json:"target_id,string"`
	EntityName    string         `json:"entity_name"`
	EntityVar     string         `json:"entity_var"`
	DomainName    string         `json:"domain_name"`
	AggregateName string         `json:"aggregate_name"`
	ResourceName  string         `json:"resource_name"`
	DisplayName   string         `json:"display_name"`
	ServiceName   string         `json:"service_name"`
	Namespace     string         `json:"namespace"`
	PackagePath   string         `json:"package_path"`
	APIPackage    string         `json:"api_package"`
	ProtoPackage  string         `json:"proto_package"`
	Options       map[string]any `json:"options"`
}

type FieldMapping struct {
	ID                int64          `json:"id,string"`
	TargetID          int64          `json:"target_id,string"`
	ColumnID          int64          `json:"column_id,string"`
	FieldName         string         `json:"field_name"`
	TypeName          string         `json:"type_name"`
	IsOptional        bool           `json:"is_optional"`
	SerializationName string         `json:"serialization_name"`
	SerializationType string         `json:"serialization_type"`
	DefaultExpression string         `json:"default_expression"`
	ValidationRules   map[string]any `json:"validation_rules"`
	Options           map[string]any `json:"options"`
	Usages            []FieldUsage   `json:"usages"`
}

type FieldUsage struct {
	ID             int64          `json:"id,string"`
	FieldMappingID int64          `json:"field_mapping_id,string"`
	UsageContext   string         `json:"usage_context"`
	QueryOperator  string         `json:"query_operator"`
	DisplayOrder   int32          `json:"display_order"`
	UIComponent    string         `json:"ui_component"`
	DictType       string         `json:"dict_type"`
	Options        map[string]any `json:"options"`
	IsEnabled      bool           `json:"is_enabled"`
	IsRequired     bool           `json:"is_required"`
}

type Feature struct {
	ID           int64          `json:"id,string"`
	FeatureCode  string         `json:"feature_code"`
	IsEnabled    bool           `json:"is_enabled"`
	Dependencies []string       `json:"dependencies"`
	Config       map[string]any `json:"config"`
}

type TemplateSpec struct {
	FeatureCode  string         `json:"feature_code"`
	ID           int64          `json:"id,string"`
	FeatureID    int64          `json:"feature_id,string"`
	TemplateCode string         `json:"template_code"`
	TemplateName string         `json:"template_name"`
	Language     string         `json:"language"`
	Framework    string         `json:"framework"`
	ORM          string         `json:"orm"`
	Architecture string         `json:"architecture"`
	ModelVersion string         `json:"model_version"`
	Engine       string         `json:"engine"`
	SourcePath   string         `json:"source_path"`
	Checksum     string         `json:"checksum"`
	ConfigSchema map[string]any `json:"config_schema"`
}

type Page struct {
	ID         int64           `json:"id,string"`
	TargetID   int64           `json:"target_id,string"`
	PageCode   string          `json:"page_code"`
	PageType   string          `json:"page_type"`
	RoutePath  string          `json:"route_path"`
	Layout     string          `json:"layout"`
	Title      string          `json:"title"`
	Config     map[string]any  `json:"config"`
	Sort       int32           `json:"sort"`
	Components []PageComponent `json:"components"`
	Actions    []PageAction    `json:"actions"`
}

type PageComponent struct {
	ID            int64          `json:"id,string"`
	PageID        int64          `json:"page_id,string"`
	ParentID      *int64         `json:"parent_id,string,omitempty"`
	ComponentCode string         `json:"component_code"`
	ComponentType string         `json:"component_type"`
	Props         map[string]any `json:"props"`
	Sort          int32          `json:"sort"`
	Fields        []PageField    `json:"fields"`
}

type PageField struct {
	ID              int64          `json:"id,string"`
	ComponentID     int64          `json:"component_id,string"`
	FieldMappingID  int64          `json:"field_mapping_id,string"`
	IsVisible       bool           `json:"is_visible"`
	IsReadonly      bool           `json:"is_readonly"`
	IsRequired      bool           `json:"is_required"`
	ValidationRules map[string]any `json:"validation_rules"`
	Config          map[string]any `json:"config"`
}

type PageAction struct {
	ID             int64          `json:"id,string"`
	PageID         int64          `json:"page_id,string"`
	ActionCode     string         `json:"action_code"`
	APIOperation   string         `json:"api_operation"`
	PermissionCode string         `json:"permission_code"`
	Config         map[string]any `json:"config"`
	Sort           int32          `json:"sort"`
}
