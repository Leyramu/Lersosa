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
)

// OssStorageConfigV 对象存储配置值对象 由 OSS 配置领域回答后供上传下载消费
type OssStorageConfigV struct {
	Service      string
	ConfigKey    string
	AccessKey    string
	SecretKey    string
	BucketName   string
	Prefix       *string
	Endpoint     string
	Domain       *string
	Region       *string
	AccessPolicy string
	IsHTTPS      bool
}

// Specified 报告配置是否已表态 零值表示未取到可用配置
func (value OssStorageConfigV) Specified() bool {
	return value != OssStorageConfigV{}
}

// Validate 校验已表态的配置足以支撑存储访问
func (value OssStorageConfigV) Validate() error {
	if !value.Specified() {
		return nil
	}
	if strings.TrimSpace(value.AccessKey) == "" || strings.TrimSpace(value.SecretKey) == "" {
		return errors.New("OSS配置缺少访问凭证")
	}
	if strings.TrimSpace(value.BucketName) == "" {
		return errors.New("OSS配置缺少存储桶")
	}
	if strings.TrimSpace(value.Endpoint) == "" {
		return errors.New("OSS配置缺少访问地址")
	}
	return nil
}
