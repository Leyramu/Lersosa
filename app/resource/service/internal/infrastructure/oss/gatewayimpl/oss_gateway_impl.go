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

package gatewayimpl

import (
	"context"
	"errors"
	"fmt"

	"github.com/leyramu/lersosa/pkg/log"

	"github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/gateway"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/model"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database"
	pkgOssEntity "github.com/leyramu/lersosa/pkg/oss/entity"
	pkgOssTemplate "github.com/leyramu/lersosa/pkg/oss/template"
	pkgPtr "github.com/leyramu/lersosa/pkg/utils/ptrutil"
)

var _ gateway.OssGateway = (*OssGatewayImpl)(nil)

// OssGatewayImpl OSS网关实现。
type OssGatewayImpl struct {
	mapper  *database.OssMapper
	storage *pkgOssTemplate.StorageTemplate
	log     *log.Helper
}

// NewOssGatewayImpl 创建OSS网关实现。
func NewOssGatewayImpl(
	mapper *database.OssMapper,
	storage *pkgOssTemplate.StorageTemplate,
	logger log.Logger,
) gateway.OssGateway {
	return &OssGatewayImpl{
		mapper:  mapper,
		storage: storage,
		log:     log.NewHelper(logger),
	}
}

func (impl *OssGatewayImpl) Save(ctx context.Context, aggregate *model.OssA) error {
	entity := aggregate.OssEntity
	content := aggregate.UploadContent
	storage := aggregate.StorageConfig
	switch {
	case entity == nil:
	case content.Present():
		if !storage.Specified() {
			return errors.New("未找到可用的OSS配置")
		}
		fileInfo, err := pkgOssEntity.NewFileInfo(entity.FileSize, entity.UploadFileName(), entity.FileSuffix, entity.UploadContentType(), content.Reader())
		if err != nil {
			return err
		}
		result, err := impl.storage.Upload(fileInfo, &pkgOssEntity.OssInfo{
			Type:         pkgOssEntity.Type(storage.Service),
			ConfigKey:    storage.ConfigKey,
			AccessKey:    storage.AccessKey,
			SecretKey:    storage.SecretKey,
			BucketName:   storage.BucketName,
			Prefix:       pkgPtr.From(storage.Prefix),
			Endpoint:     storage.Endpoint,
			Domain:       pkgPtr.From(storage.Domain),
			IsHTTPS:      storage.IsHTTPS,
			Region:       pkgPtr.From(storage.Region),
			AccessPolicy: storage.AccessPolicy,
		})
		if err != nil {
			return fmt.Errorf("上传OSS文件失败: %w", err)
		}
		entity.ApplyUploadResult(model.UploadResult{
			ObjectKey:    result.ObjectKey,
			FileName:     result.FileName,
			OriginalName: result.OriginalName,
			FileSuffix:   result.FileSuffix,
			URL:          result.URL,
			FileSize:     result.FileSize,
			ContentType:  result.ContentType,
			Service:      result.Service,
		})
	case !entity.AllowsEmptyContent():
		return errors.New("文件内容不能为空")
	}
	return impl.mapper.Save(ctx, convertor.ToOssDo(entity))
}

func (impl *OssGatewayImpl) Modify(ctx context.Context, entity *model.OssE) error {
	return impl.mapper.Modify(ctx, convertor.ToOssDo(entity))
}

// Remove 删除OSS记录
func (impl *OssGatewayImpl) Remove(ctx context.Context, ids []*int64, keys map[string][]string, configs map[string]model.OssStorageConfigV) error {
	for service, objectKeys := range keys {
		config, ok := configs[service]
		if !ok || !config.Specified() {
			continue
		}
		info := &pkgOssEntity.OssInfo{Type: pkgOssEntity.Type(config.Service), ConfigKey: config.ConfigKey, AccessKey: config.AccessKey, SecretKey: config.SecretKey,
			BucketName: config.BucketName, Prefix: pkgPtr.From(config.Prefix), Endpoint: config.Endpoint, Domain: pkgPtr.From(config.Domain), Region: pkgPtr.From(config.Region), AccessPolicy: config.AccessPolicy, IsHTTPS: config.IsHTTPS}
		for _, key := range objectKeys {
			if err := impl.storage.Delete(key, info); err != nil {
				impl.log.WithContext(ctx).Warnf("删除 OSS 文件失败 (key=%s): %v", key, err)
			}
		}
	}
	return impl.mapper.Remove(ctx, ids)
}
