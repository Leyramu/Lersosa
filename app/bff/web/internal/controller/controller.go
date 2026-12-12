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

package controller

import (
	gencontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen"
	genfeaturecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/feature"
	genpagecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/page"
	gentablecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/table"
	gentargetcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/target"
	gentemplatecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/template"

	"github.com/goforj/wire"

	gengenerationcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/gen/generation"

	aicontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai"
	aichatcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai/chat"
	aidocumentcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai/document"
	aiknowledgecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/ai/knowledge"
	resourcecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource"
	resourceosscontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource/oss"
	resourceossconfigcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/resource/ossconfig"
	stellarcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar"
	stellarcandidatecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/candidate"
	stellarknowncontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/known"
	stellartypecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/type"
	systemcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system"
	systemclientcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/client"
	systemconfigcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/config"
	systemdeptcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/dept"
	systemdictdatacontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/dictdata"
	systemdicttypecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/dicttype"
	systemlogininforcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/logininfor"
	systemmenucontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/menu"
	systemnoticecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/notice"
	systemoperlogcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/operlog"
	systempostcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/post"
	systemrolecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/role"
	systemsocialcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/social"
	systemtenantcontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/tenant"
	systemtenantpackagecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/tenantpackage"
	systemusercontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/system/user"
)

// ProviderSet 控制器提供者。
var ProviderSet = wire.NewSet(
	gengenerationcontroller.NewController,
	aichatcontroller.NewController,
	aidocumentcontroller.NewController,
	aiknowledgecontroller.NewController,
	resourceosscontroller.NewController,
	resourceossconfigcontroller.NewController,
	stellarcandidatecontroller.NewController,
	stellarknowncontroller.NewController,
	stellartypecontroller.NewController,
	systemclientcontroller.NewController,
	systemconfigcontroller.NewController,
	systemdeptcontroller.NewController,
	systemdictdatacontroller.NewController,
	systemdicttypecontroller.NewController,
	systemlogininforcontroller.NewController,
	systemmenucontroller.NewController,
	systemnoticecontroller.NewController,
	systemoperlogcontroller.NewController,
	systempostcontroller.NewController,
	systemrolecontroller.NewController,
	systemsocialcontroller.NewController,
	systemtenantcontroller.NewController,
	systemtenantpackagecontroller.NewController,
	systemusercontroller.NewController,

	aicontroller.NewControllers,
	resourcecontroller.NewControllers,
	stellarcontroller.NewControllers,
	systemcontroller.NewControllers,
	gencontroller.NewControllers,
	gentablecontroller.NewController,
	gentargetcontroller.NewController,
	genfeaturecontroller.NewController,
	gentemplatecontroller.NewController,
	genpagecontroller.NewController,
)
