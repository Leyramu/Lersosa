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

package dto

import (
	v1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"
)

// PageOssConfigQry OSS配置分页查询。
type PageOssConfigQry struct {
	IDs        []int64 `json:"ids,omitempty"`
	PageNum    int64   `json:"page_num"`
	PageSize   int64   `json:"page_size"`
	ConfigKey  string  `json:"config_key"`
	BucketName string  `json:"bucket_name"`
	Service    string  `json:"service"`
	IsDefault  *bool   `json:"is_default,omitempty"`
	IsEnable   *bool   `json:"is_enable"`
}

// NewPageOssConfigQry 构造OSS配置分页查询。
func NewPageOssConfigQry(request *v1.OssConfigPageRequest) *PageOssConfigQry {
	return &PageOssConfigQry{
		IDs: request.GetIds(),

		PageNum:    request.GetPageNum(),
		PageSize:   request.GetPageSize(),
		ConfigKey:  request.GetConfigKey(),
		BucketName: request.GetBucketName(),
		IsEnable:   request.IsEnable,
		Service:    request.GetService(),
		IsDefault:  request.IsDefault,
	}
}
