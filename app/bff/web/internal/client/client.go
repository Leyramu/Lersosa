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

package client

import (
	"github.com/goforj/wire"

	hatchetClient "github.com/leyramu/lersosa/app/bff/web/internal/client/hatchet"
	hatchetProvider "github.com/leyramu/lersosa/app/bff/web/internal/client/hatchet/provider"
	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
	pkgRegistry "github.com/leyramu/lersosa/pkg/registry"

	aiClient "github.com/leyramu/lersosa/app/bff/web/internal/client/ai"
	aiProvider "github.com/leyramu/lersosa/app/bff/web/internal/client/ai/provider"
	genClient "github.com/leyramu/lersosa/app/bff/web/internal/client/gen"
	genProvider "github.com/leyramu/lersosa/app/bff/web/internal/client/gen/provider"
	resourceClient "github.com/leyramu/lersosa/app/bff/web/internal/client/resource"
	resourceProvider "github.com/leyramu/lersosa/app/bff/web/internal/client/resource/provider"
	stellarClient "github.com/leyramu/lersosa/app/bff/web/internal/client/stellar"
	stellarProvider "github.com/leyramu/lersosa/app/bff/web/internal/client/stellar/provider"
	systemClient "github.com/leyramu/lersosa/app/bff/web/internal/client/system"
	systemProvider "github.com/leyramu/lersosa/app/bff/web/internal/client/system/provider"
)

// SystemyOriginalProviderSet System 下游原始客户端提供者。
var SystemyOriginalProviderSet = wire.NewSet(
	systemProvider.NewSystemClientConn,
	systemProvider.ProvideClientServiceClient,
	systemProvider.ProvideConfigServiceClient,
	systemProvider.ProvideDeptServiceClient,
	systemProvider.ProvideDictDataServiceClient,
	systemProvider.ProvideDictTypeServiceClient,
	systemProvider.ProvideMenuServiceClient,
	systemProvider.ProvideLoginInforServiceClient,
	systemProvider.ProvideNoticeServiceClient,
	systemProvider.ProvideOperLogServiceClient,
	systemProvider.ProvidePostServiceClient,
	systemProvider.ProvideRoleServiceClient,
	systemProvider.ProvideSocialServiceClient,
	systemProvider.ProvideTenantServiceClient,
	systemProvider.ProvideTenantPackageServiceClient,
	systemProvider.ProvideUserServiceClient,
)

// SystemClientProviderSet System 下游客户端提供者。
var SystemClientProviderSet = wire.NewSet(
	systemClient.NewClientClient,
	systemClient.NewConfigClient,
	systemClient.NewDeptClient,
	systemClient.NewDictDataClient,
	systemClient.NewDictTypeClient,
	systemClient.NewMenuClient,
	systemClient.NewLoginInforClient,
	systemClient.NewNoticeClient,
	systemClient.NewOperLogClient,
	systemClient.NewPostClient,
	systemClient.NewRoleClient,
	systemClient.NewSocialClient,
	systemClient.NewTenantClient,
	systemClient.NewTenantPackageClient,
	systemClient.NewUserClient,
)

// AIOriginalProviderSet AI 下游原始客户端提供者。
var AIOriginalProviderSet = wire.NewSet(
	aiProvider.NewAiClientConn,
	aiProvider.ProvideChatServiceClient,
	aiProvider.ProvideDocumentServiceClient,
	aiProvider.ProvideKnowledgeServiceClient,
)

// AIClientProviderSet AI 下游客户端提供者。
var AIClientProviderSet = wire.NewSet(
	aiClient.NewChatClient,
	aiClient.NewDocumentClient,
	aiClient.NewKnowledgeClient,
)

// ResourceOriginalProviderSet Resource 下游原始客户端提供者。
var ResourceOriginalProviderSet = wire.NewSet(
	resourceProvider.NewResourceClientConn,
	resourceProvider.ProvideOssServiceClient,
	resourceProvider.ProvideOssConfigServiceClient,
)

// ResourceClientProviderSet Resource 下游客户端提供者。
var ResourceClientProviderSet = wire.NewSet(
	resourceClient.NewOssClient,
	resourceClient.NewOssConfigClient,
)

// StellarOriginalProviderSet Stellar 下游原始客户端提供者。
var StellarOriginalProviderSet = wire.NewSet(
	stellarProvider.NewStellarClientConn,
	stellarProvider.ProvideCandidateServiceClient,
	stellarProvider.ProvideKnownServiceClient,
	stellarProvider.ProvideTypeServiceClient,
)

// StellarClientProviderSet Stellar 下游客户端提供者。
var StellarClientProviderSet = wire.NewSet(
	stellarClient.NewCandidateClient,
	stellarClient.NewKnownClient,
	stellarClient.NewTypeClient,
)

// GenOriginalProviderSet Gen 下游原始客户端提供者。
var GenOriginalProviderSet = wire.NewSet(
	genProvider.NewGenClientConn,
	genProvider.ProvideTableServiceClient,
	genProvider.ProvideTargetServiceClient,
	genProvider.ProvideFeatureServiceClient,
	genProvider.ProvideTemplateServiceClient,
	genProvider.ProvidePageServiceClient,
)

// GenClientProviderSet Gen 下游客户端提供者。
var GenClientProviderSet = wire.NewSet(
	genClient.NewClient,
)

// ProviderSet 下游客户端提供者。
var ProviderSet = wire.NewSet(
	wire.FieldsOf(new(*conf.Bootstrap_Client), "Registry"),
	wire.Bind(new(pkgRegistry.Config), new(*conf.Bootstrap_Client_Registry)),
	pkgRegistry.New,
	hatchetProvider.NewHatchetClientConn,
	hatchetProvider.ProvideRunServiceClient,
	hatchetClient.NewRunClient,
	SystemyOriginalProviderSet,
	SystemClientProviderSet,
	AIOriginalProviderSet,
	AIClientProviderSet,
	ResourceOriginalProviderSet,
	ResourceClientProviderSet,
	StellarOriginalProviderSet,
	StellarClientProviderSet,
	GenOriginalProviderSet,
	GenClientProviderSet,
)
