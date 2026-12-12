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

package co

import (
	"time"

	v1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	pkgTime "github.com/leyramu/lersosa/pkg/utils/time"

	pkgConvertor "github.com/leyramu/lersosa/pkg/utils/convertor"
)

// OssPageCo OSS分页客户端模型。
type OssPageCo struct {
	OssID        int64     `json:"oss_id"`
	ObjectKey    string    `json:"object_key"`
	FileName     string    `json:"file_name"`
	OriginalName string    `json:"original_name"`
	FileSuffix   string    `json:"file_suffix"`
	URL          string    `json:"url"`
	FileSize     int64     `json:"file_size"`
	ContentType  *string   `json:"content_type,omitempty"`
	Service      string    `json:"service"`
	IsEnable     bool      `json:"is_enable"`
	CreateDept   *int64    `json:"create_dept,omitempty"`
	CreateBy     *int64    `json:"create_by,omitempty"`
	CreateTime   time.Time `json:"create_time"`
	UpdateBy     *int64    `json:"update_by,omitempty"`
	UpdateTime   time.Time `json:"update_time"`
}

// OssGetCo OSS详情客户端模型。
type OssGetCo struct {
	OssID        int64   `json:"oss_id"`
	ObjectKey    string  `json:"object_key"`
	FileName     string  `json:"file_name"`
	OriginalName string  `json:"original_name"`
	FileSuffix   string  `json:"file_suffix"`
	URL          string  `json:"url"`
	FileSize     int64   `json:"file_size"`
	ContentType  *string `json:"content_type,omitempty"`
	Service      string  `json:"service"`
	IsEnable     bool    `json:"is_enable"`
}

// NewPageOssReply 构造OSS分页协议响应。
func NewPageOssReply(rows []*OssPageCo, total int32) *v1.OssPageReply {
	return &v1.OssPageReply{
		Total: total,
		Rows: pkgConvertor.MapSliceWithFilter(rows, func(data *OssPageCo) *v1.OssPageReply_Oss {
			return &v1.OssPageReply_Oss{
				OssId:        data.OssID,
				ObjectKey:    data.ObjectKey,
				FileName:     data.FileName,
				OriginalName: data.OriginalName,
				FileSuffix:   data.FileSuffix,
				Url:          data.URL,
				FileSize:     data.FileSize,
				ContentType:  data.ContentType,
				IsEnable:     data.IsEnable,
				Service:      data.Service,
				CreateDept:   data.CreateDept,
				CreateBy:     data.CreateBy,
				CreateTime:   pkgTime.ToTimestamp(&data.CreateTime),
				UpdateBy:     data.UpdateBy,
				UpdateTime:   pkgTime.ToTimestamp(&data.UpdateTime),
			}
		}),
	}
}

// NewGetOssReply 构造OSS详情协议响应。
func NewGetOssReply(data *OssGetCo) *v1.OssGetReply {
	if data == nil {
		return &v1.OssGetReply{}
	}
	return &v1.OssGetReply{
		OssId:        data.OssID,
		ObjectKey:    data.ObjectKey,
		FileName:     data.FileName,
		OriginalName: data.OriginalName,
		FileSuffix:   data.FileSuffix,
		Url:          data.URL,
		FileSize:     data.FileSize,
		ContentType:  data.ContentType,
		IsEnable:     data.IsEnable,
		Service:      data.Service,
	}
}

// NewSaveOssReply 构造OSS保存协议响应。
func NewSaveOssReply() *v1.OssSaveReply {
	return &v1.OssSaveReply{}
}

// NewModifyOssReply 构造OSS修改协议响应。
func NewModifyOssReply() *v1.OssModifyReply {
	return &v1.OssModifyReply{}
}

// NewRemoveOssReply 构造OSS删除协议响应。
func NewRemoveOssReply() *v1.OssRemoveReply {
	return &v1.OssRemoveReply{}
}
