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

package model

import (
	"errors"
	"strings"
	"time"
)

// OssE OSS对象领域实体。
type OssE struct {
	ID           int64   `json:"id"`
	TenantID     int64   `json:"tenant_id"`
	ObjectKey    string  `json:"object_key"`
	FileName     string  `json:"file_name"`
	OriginalName string  `json:"original_name"`
	FileSuffix   string  `json:"file_suffix"`
	URL          string  `json:"url"`
	FileSize     int64   `json:"file_size"`
	ContentType  *string `json:"content_type,omitempty"`
	Service      string  `json:"service"`
	IsEnable     bool    `json:"is_enable"`
	Version      int64
	CreateDept   *int64    `json:"create_dept,omitempty"`
	CreateBy     *int64    `json:"create_by,omitempty"`
	CreateTime   time.Time `json:"create_time"`
	UpdateBy     *int64    `json:"update_by,omitempty"`
	UpdateTime   time.Time `json:"update_time"`
	Remark       *string
}

// UploadResult 表示对象存储上传后的领域结果。
type UploadResult struct {
	ObjectKey    string
	FileName     string
	OriginalName string
	FileSuffix   string
	URL          string
	FileSize     int64
	ContentType  string
	Service      string
}

// Validate 校验OSS对象。
func (e *OssE) Validate() error {
	if e == nil {
		return nil
	}
	if e.ID == 0 {
		return errors.New("OSS ID不能为空")
	}
	return nil
}

// AllowsEmptyContent 判断是否允许不携带文件内容保存。
func (e *OssE) AllowsEmptyContent() bool {
	if e == nil {
		return true
	}
	return strings.TrimSpace(e.URL) != ""
}

// UploadFileName 返回上传使用的文件名。
func (e *OssE) UploadFileName() string {
	if e == nil {
		return ""
	}
	fileName := strings.TrimSpace(e.OriginalName)
	if fileName == "" {
		fileName = strings.TrimSpace(e.FileName)
	}
	return fileName
}

// UploadContentType 返回上传使用的内容类型。
func (e *OssE) UploadContentType() string {
	if e != nil && e.ContentType != nil {
		if value := strings.TrimSpace(*e.ContentType); value != "" {
			return value
		}
	}
	return "application/octet-stream"
}

// ApplyUploadResult 回填对象存储上传结果。
func (e *OssE) ApplyUploadResult(result UploadResult) {
	if e == nil {
		return
	}
	e.ObjectKey = result.ObjectKey
	e.FileName = result.FileName
	e.OriginalName = result.OriginalName
	e.FileSuffix = result.FileSuffix
	e.URL = result.URL
	e.FileSize = result.FileSize
	if result.ContentType != "" {
		e.ContentType = &result.ContentType
	}
	e.Service = result.Service
}

// Clone 克隆OSS对象。
func (e *OssE) Clone() *OssE {
	if e == nil {
		return nil
	}
	return new(*e)
}
