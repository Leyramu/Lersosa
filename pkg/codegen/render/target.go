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

// RenderTarget 渲染制品目标
type RenderTarget struct {
	Template string
	Path     string
}

// Targets 由渲染上下文推导制品清单
func (data *RenderData) Targets() []RenderTarget {
	domain := data.DomainName
	entity := data.SnakEntity()
	internalRoot := "app/" + data.ServiceName + "/service/internal/"
	domainDir := internalRoot + "domain/" + domain + "/"
	infraDir := internalRoot + "infrastructure/" + domain
	adapterDir := internalRoot + "adapter/" + domain
	appDir := internalRoot + "application/" + domain
	protoRoot := "api/" + data.ServiceName + "/service/" + data.ResourceName + "/v1/proto/" + data.ResourceName

	candidates := []struct {
		target  RenderTarget
		enabled bool
	}{
		{target: RenderTarget{Template: "ent_schema.tmpl", Path: "pkg/db/ent/schema/" + entity + ".go"}, enabled: data.Snapshot.GenEntSchema},
		{target: RenderTarget{Template: "entity.tmpl", Path: domainDir + "model/" + entity + "_entity.go"}, enabled: data.Snapshot.GenDomain},
		{target: RenderTarget{Template: "gateway.tmpl", Path: domainDir + "gateway/" + entity + "_gateway.go"}, enabled: data.Snapshot.GenDomain},
		{target: RenderTarget{Template: "ability.tmpl", Path: domainDir + "ability/" + entity + "_domain_service.go"}, enabled: data.Snapshot.GenDomain},
		{target: RenderTarget{Template: "dataobject.tmpl", Path: infraDir + "/gatewayimpl/database/dataobject/" + entity + "_do.go"}, enabled: data.Snapshot.GenRepository},
		{target: RenderTarget{Template: "store.tmpl", Path: infraDir + "/gatewayimpl/database/ent/" + entity + "_store.go"}, enabled: data.Snapshot.GenRepository},
		{target: RenderTarget{Template: "mapper.tmpl", Path: infraDir + "/gatewayimpl/database/" + entity + "_mapper.go"}, enabled: data.Snapshot.GenRepository},
		{target: RenderTarget{Template: "convertor.tmpl", Path: infraDir + "/convertor/" + entity + "_convertor.go"}, enabled: data.Snapshot.GenRepository},
		{target: RenderTarget{Template: "gatewayimpl.tmpl", Path: infraDir + "/gatewayimpl/" + entity + "_gateway_impl.go"}, enabled: data.Snapshot.GenRepository},
		{target: RenderTarget{Template: "api.tmpl", Path: adapterDir + "/api/" + entity + "_service_i.go"}, enabled: data.Snapshot.GenUsecase},
		{target: RenderTarget{Template: "co.tmpl", Path: adapterDir + "/dto/co/" + entity + "_co.go"}, enabled: data.Snapshot.GenUsecase || data.Snapshot.GenQuery},
		{target: RenderTarget{Template: "usecase.tmpl", Path: appDir + "/service/" + entity + "_service_impl.go"}, enabled: data.Snapshot.GenUsecase},
		{target: RenderTarget{Template: "proto.tmpl", Path: protoRoot + ".proto"}, enabled: data.Snapshot.GenProto},
		{target: RenderTarget{Template: "proto_type.tmpl", Path: protoRoot + "_type.proto"}, enabled: data.Snapshot.GenProto},
		{target: RenderTarget{Template: "proto_save.tmpl", Path: protoRoot + "_save.proto"}, enabled: data.Snapshot.GenProto},
		{target: RenderTarget{Template: "proto_modify.tmpl", Path: protoRoot + "_modify.proto"}, enabled: data.Snapshot.GenProto},
		{target: RenderTarget{Template: "proto_remove.tmpl", Path: protoRoot + "_remove.proto"}, enabled: data.Snapshot.GenProto},
		{target: RenderTarget{Template: "proto_get.tmpl", Path: protoRoot + "_get.proto"}, enabled: data.Snapshot.GenProto},
		{target: RenderTarget{Template: "proto_page.tmpl", Path: protoRoot + "_page.proto"}, enabled: data.Snapshot.GenProto},
		{target: RenderTarget{Template: "rpc.tmpl", Path: adapterDir + "/rpc/" + entity + "_adapter_v1.go"}, enabled: data.Snapshot.GenHandler && data.Snapshot.GenGrpc},
		{target: RenderTarget{Template: "cmd_save.tmpl", Path: appDir + "/command/save_" + entity + "_cmd_exe.go"}, enabled: data.Snapshot.GenCommand},
		{target: RenderTarget{Template: "cmd_modify.tmpl", Path: appDir + "/command/modify_" + entity + "_cmd_exe.go"}, enabled: data.Snapshot.GenCommand},
		{target: RenderTarget{Template: "cmd_remove.tmpl", Path: appDir + "/command/remove_" + entity + "_cmd_exe.go"}, enabled: data.Snapshot.GenCommand},
		{target: RenderTarget{Template: "qry_get.tmpl", Path: appDir + "/command/query/get_" + entity + "_qry_exe.go"}, enabled: data.Snapshot.GenQuery},
		{target: RenderTarget{Template: "qry_list.tmpl", Path: appDir + "/command/query/list_" + entity + "_qry_exe.go"}, enabled: data.Snapshot.GenQuery},
		{target: RenderTarget{Template: "dto_save.tmpl", Path: adapterDir + "/dto/save_" + entity + "_cmd.go"}, enabled: data.Snapshot.GenCommand},
		{target: RenderTarget{Template: "dto_modify.tmpl", Path: adapterDir + "/dto/modify_" + entity + "_cmd.go"}, enabled: data.Snapshot.GenCommand},
		{target: RenderTarget{Template: "dto_remove.tmpl", Path: adapterDir + "/dto/remove_" + entity + "_cmd.go"}, enabled: data.Snapshot.GenCommand},
		{target: RenderTarget{Template: "dto_get.tmpl", Path: adapterDir + "/dto/get_" + entity + "_qry.go"}, enabled: data.Snapshot.GenQuery},
		{target: RenderTarget{Template: "dto_list.tmpl", Path: adapterDir + "/dto/list_" + entity + "_qry.go"}, enabled: data.Snapshot.GenQuery},
		{target: RenderTarget{Template: "menu_sql.tmpl", Path: "docs/sql/" + entity + "_menu.sql"}, enabled: true},
	}

	targets := make([]RenderTarget, 0, len(candidates))
	for _, candidate := range candidates {
		if !candidate.enabled {
			continue
		}
		targets = append(targets, candidate.target)
	}
	return targets
}

// ValidateTargets 校验制品清单可用
func (data *RenderData) ValidateTargets(targets []RenderTarget) error {
	if len(targets) == 0 {
		return ErrEmptyRenderTarget
	}
	for _, target := range targets {
		if target.Template == "" || target.Path == "" {
			return ErrIncompleteRenderTarget
		}
	}
	return nil
}
