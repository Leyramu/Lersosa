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

package stellar

import (
	"github.com/go-kratos/kratos/v3/transport/http"

	candidatev1 "github.com/leyramu/lersosa/api/bff/web/stellar/candidate/v1"
	knownv1 "github.com/leyramu/lersosa/api/bff/web/stellar/known/v1"
	typev1 "github.com/leyramu/lersosa/api/bff/web/stellar/type/v1"
	candidatecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/candidate"
	knowncontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/known"
	typecontroller "github.com/leyramu/lersosa/app/bff/web/internal/controller/web/stellar/type"
)

// Controllers 聚合 Stellar 需求领域 Web 控制器。
type Controllers struct {
	Candidate *candidatecontroller.Controller
	Type      *typecontroller.Controller
	Known     *knowncontroller.Controller
}

// NewControllers 构造 Stellar 控制器聚合。
func NewControllers(
	candidate *candidatecontroller.Controller,
	stellarType *typecontroller.Controller,
	known *knowncontroller.Controller,
) *Controllers {
	return &Controllers{
		Candidate: candidate,
		Type:      stellarType,
		Known:     known,
	}
}

// RegisterHTTP 注册 Stellar HTTP 路由。
func (c *Controllers) RegisterHTTP(srv *http.Server) {
	if c == nil {
		return
	}
	candidatev1.RegisterCandidateHTTPServer(srv, c.Candidate)
	typev1.RegisterTypeHTTPServer(srv, c.Type)
	knownv1.RegisterKnownHTTPServer(srv, c.Known)
}
