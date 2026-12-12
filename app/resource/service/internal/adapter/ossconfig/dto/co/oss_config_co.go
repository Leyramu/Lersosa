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

	v1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"
	pkgTime "github.com/leyramu/lersosa/pkg/utils/time"

	pkgConvertor "github.com/leyramu/lersosa/pkg/utils/convertor"
)

// OssConfigPageCo OSS配置分页客户端模型。
type OssConfigPageCo struct {
	OssConfigID  int64     `json:"oss_config_id"`
	ConfigKey    string    `json:"config_key"`
	AccessKey    string    `json:"access_key"`
	SecretKey    string    `json:"secret_key"`
	BucketName   string    `json:"bucket_name"`
	Prefix       *string   `json:"prefix,omitempty"`
	Endpoint     string    `json:"endpoint"`
	Domain       *string   `json:"domain,omitempty"`
	Region       *string   `json:"region,omitempty"`
	AccessPolicy string    `json:"access_policy"`
	Service      string    `json:"service"`
	IsHTTPS      bool      `json:"is_https"`
	IsDefault    bool      `json:"is_default"`
	IsEnable     bool      `json:"is_enable"`
	CreateDept   *int64    `json:"create_dept,omitempty"`
	CreateBy     *int64    `json:"create_by,omitempty"`
	CreateTime   time.Time `json:"create_time"`
	UpdateBy     *int64    `json:"update_by,omitempty"`
	UpdateTime   time.Time `json:"update_time"`
	Remark       *string   `json:"remark,omitempty"`
}

// OssConfigGetCo OSS配置详情客户端模型。
type OssConfigGetCo struct {
	OssConfigID  int64   `json:"oss_config_id"`
	ConfigKey    string  `json:"config_key"`
	AccessKey    string  `json:"access_key"`
	SecretKey    string  `json:"secret_key"`
	BucketName   string  `json:"bucket_name"`
	Prefix       *string `json:"prefix,omitempty"`
	Endpoint     string  `json:"endpoint"`
	Domain       *string `json:"domain,omitempty"`
	Region       *string `json:"region,omitempty"`
	AccessPolicy string  `json:"access_policy"`
	Service      string  `json:"service"`
	IsHTTPS      bool    `json:"is_https"`
	IsDefault    bool    `json:"is_default"`
	IsEnable     bool    `json:"is_enable"`
	Remark       *string `json:"remark,omitempty"`
}

// NewPageOssConfigReply 构造OSS配置分页协议响应。
func NewPageOssConfigReply(rows []*OssConfigPageCo, total int32) *v1.OssConfigPageReply {
	return &v1.OssConfigPageReply{
		Total: total,
		Rows: pkgConvertor.MapSliceWithFilter(rows, func(data *OssConfigPageCo) *v1.OssConfigPageReply_OssConfig {
			return &v1.OssConfigPageReply_OssConfig{
				OssConfigId:  data.OssConfigID,
				ConfigKey:    data.ConfigKey,
				AccessKey:    data.AccessKey,
				BucketName:   data.BucketName,
				Prefix:       data.Prefix,
				Endpoint:     data.Endpoint,
				Domain:       data.Domain,
				Region:       data.Region,
				AccessPolicy: data.AccessPolicy,
				IsHttps:      data.IsHTTPS,
				IsDefault:    data.IsDefault,
				IsEnable:     data.IsEnable,
				Service:      data.Service,
				CreateDept:   data.CreateDept,
				CreateBy:     data.CreateBy,
				CreateTime:   pkgTime.ToTimestamp(&data.CreateTime),
				UpdateBy:     data.UpdateBy,
				UpdateTime:   pkgTime.ToTimestamp(&data.UpdateTime),
				Remark:       data.Remark,
			}
		}),
	}
}

// NewGetOssConfigReply 构造OSS配置详情协议响应。
func NewGetOssConfigReply(data *OssConfigGetCo) *v1.OssConfigGetReply {
	if data == nil {
		return &v1.OssConfigGetReply{}
	}
	return &v1.OssConfigGetReply{
		OssConfigId:  data.OssConfigID,
		ConfigKey:    data.ConfigKey,
		AccessKey:    data.AccessKey,
		SecretKey:    data.SecretKey,
		BucketName:   data.BucketName,
		Prefix:       data.Prefix,
		Endpoint:     data.Endpoint,
		Domain:       data.Domain,
		Region:       data.Region,
		AccessPolicy: data.AccessPolicy,
		IsHttps:      data.IsHTTPS,
		IsDefault:    data.IsDefault,
		IsEnable:     data.IsEnable,
		Service:      data.Service,
		Remark:       data.Remark,
	}
}

// NewGetDefaultOssConfigReply 构造默认OSS配置协议响应。
func NewGetDefaultOssConfigReply(data *OssConfigGetCo) *v1.OssConfigGetDefaultReply {
	if data == nil {
		return &v1.OssConfigGetDefaultReply{}
	}
	return &v1.OssConfigGetDefaultReply{
		OssConfigId:  data.OssConfigID,
		ConfigKey:    data.ConfigKey,
		AccessKey:    data.AccessKey,
		BucketName:   data.BucketName,
		Prefix:       data.Prefix,
		Endpoint:     data.Endpoint,
		Domain:       data.Domain,
		Region:       data.Region,
		AccessPolicy: data.AccessPolicy,
		IsHttps:      data.IsHTTPS,
		IsDefault:    data.IsDefault,
		IsEnable:     data.IsEnable,
		Service:      data.Service,
		Remark:       data.Remark,
	}
}

// NewSaveOssConfigReply 构造OSS配置保存协议响应。
func NewSaveOssConfigReply() *v1.OssConfigSaveReply {
	return &v1.OssConfigSaveReply{}
}

// NewModifyOssConfigReply 构造OSS配置修改协议响应。
func NewModifyOssConfigReply() *v1.OssConfigModifyReply {
	return &v1.OssConfigModifyReply{}
}

// NewRemoveOssConfigReply 构造OSS配置删除协议响应。
func NewRemoveOssConfigReply() *v1.OssConfigRemoveReply {
	return &v1.OssConfigRemoveReply{}
}
