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
	v1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	pkgConvertor "github.com/leyramu/lersosa/pkg/utils/convertor"
)

// PageOssQry OSS分页查询。
type PageOssQry struct {
	OssIDs       []int64 `json:"oss_ids,omitempty"`
	PageNum      int32   `json:"page_num"`
	PageSize     int32   `json:"page_size"`
	ObjectKey    string  `json:"object_key,omitempty"`
	FileName     string  `json:"file_name,omitempty"`
	OriginalName string  `json:"original_name,omitempty"`
	FileSuffix   string  `json:"file_suffix,omitempty"`
	URL          string  `json:"url,omitempty"`
	ContentType  string  `json:"content_type,omitempty"`
	Service      string  `json:"service,omitempty"`
	IsEnable     *bool   `json:"is_enable,omitempty"`
}

// NewPageOssQry 构造OSS分页查询。
func NewPageOssQry(request *v1.OssPageRequest) *PageOssQry {
	ids := pkgConvertor.DedupInt64IDs(request.GetOssIds())
	return &PageOssQry{
		OssIDs:       ids,
		PageNum:      request.GetPageNum(),
		PageSize:     request.GetPageSize(),
		ObjectKey:    request.GetObjectKey(),
		FileName:     request.GetFileName(),
		OriginalName: request.GetOriginalName(),
		FileSuffix:   request.GetFileSuffix(),
		URL:          request.GetUrl(),
		ContentType:  request.GetContentType(),
		IsEnable:     request.IsEnable,
		Service:      request.GetService(),
	}
}
