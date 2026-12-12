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

// OssConfigE OSS配置领域实体。
type OssConfigE struct {
	ID           int64   `json:"id"`
	TenantID     int64   `json:"tenant_id"`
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
	Version      int64
	CreateDept   *int64    `json:"create_dept,omitempty"`
	CreateBy     *int64    `json:"create_by,omitempty"`
	CreateTime   time.Time `json:"create_time"`
	UpdateBy     *int64    `json:"update_by,omitempty"`
	UpdateTime   time.Time `json:"update_time"`
	Remark       *string   `json:"remark,omitempty"`
}

// Validate 校验OSS配置。
func (e *OssConfigE) Validate() error {
	if e == nil {
		return nil
	}
	if e.ID == 0 {
		return errors.New("OSS配置 ID不能为空")
	}
	if e.ConfigKey == "" {
		return errors.New("配置KEY不能为空")
	}
	if e.AccessKey == "" {
		return errors.New("accessKey不能为空")
	}
	if e.SecretKey == "" {
		return errors.New("secretKey不能为空")
	}
	if e.BucketName == "" {
		return errors.New("桶名称不能为空")
	}
	e.NormalizeDefaults()
	return nil
}

// NormalizeDefaults 归一化领域默认值。
func (e *OssConfigE) NormalizeDefaults() {
	if e == nil {
		return
	}
	if strings.TrimSpace(e.AccessPolicy) == "" {
		e.AccessPolicy = "public"
	}
}

// Clone 克隆OSS配置。
func (e *OssConfigE) Clone() *OssConfigE {
	if e == nil {
		return nil
	}
	return new(*e)
}
