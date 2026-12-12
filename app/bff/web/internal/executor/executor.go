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

package executor

import (
	"github.com/goforj/wire"

	runexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/hatchet/run"

	chatexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/ai/chat"
	documentexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/ai/document"
	knowledgeexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/ai/knowledge"
	genfeatureexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/feature"
	genpageexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/page"
	gentableexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/table"
	gentargetexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/target"
	gentemplateexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/gen/template"
	ossexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/resource/oss"
	ossconfigexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/resource/ossconfig"
	candidateexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/candidate"
	knownexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/known"
	typeexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/stellar/type"
	clientexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/client"
	configexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/config"
	deptexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/dept"
	dictdataexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/dictdata"
	dicttypeexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/dicttype"
	logininforexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/logininfor"
	menuexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/menu"
	noticeexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/notice"
	operlogexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/operlog"
	postexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/post"
	roleexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/role"
	socialexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/social"
	tenantexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/tenant"
	tenantpackageexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/tenantpackage"
	userexecutor "github.com/leyramu/lersosa/app/bff/web/internal/executor/system/user"
)

// ProviderSet 执行器提供者。
var ProviderSet = wire.NewSet(
	runexecutor.NewExecutor,
	chatexecutor.NewExecutor,
	documentexecutor.NewExecutor,
	knowledgeexecutor.NewExecutor,
	ossexecutor.NewExecutor,
	candidateexecutor.NewExecutor,
	ossconfigexecutor.NewExecutor,
	knownexecutor.NewExecutor,
	typeexecutor.NewExecutor,
	clientexecutor.NewExecutor,
	configexecutor.NewExecutor,
	deptexecutor.NewExecutor,
	dictdataexecutor.NewExecutor,
	dicttypeexecutor.NewExecutor,
	menuexecutor.NewExecutor,
	logininforexecutor.NewExecutor,
	noticeexecutor.NewExecutor,
	operlogexecutor.NewExecutor,
	postexecutor.NewExecutor,
	roleexecutor.NewExecutor,
	socialexecutor.NewExecutor,
	tenantexecutor.NewExecutor,
	tenantpackageexecutor.NewExecutor,
	userexecutor.NewExecutor,
	gentableexecutor.NewExecutor,
	gentargetexecutor.NewExecutor,
	genfeatureexecutor.NewExecutor,
	gentemplateexecutor.NewExecutor,
	genpageexecutor.NewExecutor,
)
