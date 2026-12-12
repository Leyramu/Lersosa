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

package database

import (
	"context"
	"errors"
	pkgException "github.com/leyramu/lersosa/pkg/exception/app"
	"time"

	ossmodel "github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/model"
	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database/dataobject"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database/ent"
	pkgCache "github.com/leyramu/lersosa/pkg/cache"
	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	pkgOssConfig "github.com/leyramu/lersosa/pkg/db/ent/ossconfig"
	"github.com/leyramu/lersosa/pkg/db/ent/predicate"
	pkgQuery "github.com/leyramu/lersosa/pkg/db/query"
	pkgConvertor "github.com/leyramu/lersosa/pkg/utils/convertor"
)

// OssConfigMapper OSS配置数据映射层。
type OssConfigMapper struct {
	store *ent.OssConfigStore
	cache *pkgCache.Region
	log   *log.Helper
}

// NewOssConfigMapper 创建OSS配置数据映射层实例。
func NewOssConfigMapper(
	store *ent.OssConfigStore,
	cacheManager *pkgCache.Manager,
	logger log.Logger,
) *OssConfigMapper {
	return &OssConfigMapper{
		store: store,
		cache: pkgCache.NewRegion(cacheManager, "resource:oss-config"),
		log:   log.NewHelper(logger),
	}
}

// List 获取OSS配置列表。
func (mapper *OssConfigMapper) ReadStorageConfig(ctx context.Context, service string) (ossmodel.OssStorageConfigV, error) {
	query := mapper.store.Query(ctx).Where(pkgOssConfig.IsEnableEQ(true), pkgOssConfig.IsDefaultEQ(true))
	if service != "" {
		query = query.Where(pkgOssConfig.ServiceEQ(service))
	}
	row, err := query.Select(pkgOssConfig.FieldService, pkgOssConfig.FieldConfigKey, pkgOssConfig.FieldAccessKey, pkgOssConfig.FieldSecretKey,
		pkgOssConfig.FieldBucketName, pkgOssConfig.FieldPrefix, pkgOssConfig.FieldEndpoint, pkgOssConfig.FieldDomain, pkgOssConfig.FieldRegion,
		pkgOssConfig.FieldAccessPolicy, pkgOssConfig.FieldIsHTTPS).Order(pkgOssConfig.ByID()).First(ctx)
	if pkgEnt.IsNotFound(err) {
		return ossmodel.OssStorageConfigV{}, nil
	}
	if err != nil {
		return ossmodel.OssStorageConfigV{}, err
	}
	return ossmodel.OssStorageConfigV{Service: row.Service, ConfigKey: row.ConfigKey, AccessKey: row.AccessKey, SecretKey: row.SecretKey,
		BucketName: row.BucketName, Prefix: row.Prefix, Endpoint: row.Endpoint, Domain: row.Domain, Region: row.Region, AccessPolicy: row.AccessPolicy, IsHTTPS: row.IsHTTPS}, nil
}

func (mapper *OssConfigMapper) List(ctx context.Context, condition *dataobject.OssConfigDo, ids ...int64) (_result0 []*dataobject.OssConfigDo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return pkgCache.LoadReadList(ctx, mapper.cache, pkgCache.StandardReadPolicy("List"), []any{[]any{condition}, ids}, func(ctx context.Context) ([]*dataobject.OssConfigDo, error) {
		query := mapper.applyConditions(mapper.store.Query(ctx), condition)
		if len(ids) > 0 {
			query = query.Where(pkgOssConfig.IDIn(ids...))
		}

		rows, err := query.Order(pkgOssConfig.ByID()).All(ctx)
		if err != nil {
			return nil, err
		}
		return pkgConvertor.MapSlice(rows, convertor.ToOssConfigDoFromEnt), nil
	})
}

// Get 获取单个OSS配置。
func (mapper *OssConfigMapper) Get(ctx context.Context, id int64) (_result0 *dataobject.OssConfigDo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return pkgCache.LoadReadModel(ctx, mapper.cache, pkgCache.StandardReadPolicy("Get"), id, func(ctx context.Context) (*dataobject.OssConfigDo, error) {
		row, err := mapper.store.Get(ctx, id)
		if err != nil {
			if pkgEnt.IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		return convertor.ToOssConfigDoFromEnt(row), nil
	})
}

func (mapper *OssConfigMapper) applyConditions(query *pkgEnt.OssConfigQuery, condition *dataobject.OssConfigDo) *pkgEnt.OssConfigQuery {
	if condition == nil {
		condition = &dataobject.OssConfigDo{}
	}
	query = query.Where(pkgQuery.New[predicate.OssConfig]().
		Text(pkgOssConfig.FieldConfigKey, condition.ConfigKey).
		Text(pkgOssConfig.FieldBucketName, condition.BucketName).
		Preds()...)

	if condition.IsEnableFilter != nil {
		query = query.Where(pkgOssConfig.IsEnableEQ(*condition.IsEnableFilter))
	}
	if condition.Service != "" {
		query = query.Where(pkgOssConfig.ServiceEQ(condition.Service))
	}
	if condition.IsDefault {
		query = query.Where(pkgOssConfig.IsDefaultEQ(true))
	}
	return query
}

// GetDefault 获取默认OSS配置。
func (mapper *OssConfigMapper) GetDefault(ctx context.Context) (_result0 *dataobject.OssConfigDo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return pkgCache.LoadReadModel(ctx, mapper.cache, pkgCache.StandardReadPolicy("GetDefault"), "default", func(ctx context.Context) (*dataobject.OssConfigDo, error) {
		row, err := mapper.store.Query(ctx).
			Where(
				pkgOssConfig.IsEnableEQ(true),
				pkgOssConfig.IsDefaultEQ(true),
			).
			First(ctx)
		if err != nil {
			if pkgEnt.IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		return convertor.ToOssConfigDoFromEnt(row), nil
	})
}

// GetByConfigKey 根据配置Key获取OSS配置。
func (mapper *OssConfigMapper) GetByConfigKey(ctx context.Context, configKey string) (_result0 *dataobject.OssConfigDo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if configKey == "" {
		return nil, nil
	}
	return pkgCache.LoadReadModel(ctx, mapper.cache, pkgCache.StandardReadPolicy("GetByConfigKey"), []any{configKey}, func(ctx context.Context) (*dataobject.OssConfigDo, error) {
		row, err := mapper.store.Query(ctx).Where(pkgOssConfig.ConfigKeyEQ(configKey)).First(ctx)
		if err != nil {
			if pkgEnt.IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		return convertor.ToOssConfigDoFromEnt(row), nil
	})
}

// Save 保存OSS配置。
func (mapper *OssConfigMapper) Save(ctx context.Context, data *dataobject.OssConfigDo) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	if data == nil {
		return nil
	}
	defer mapper.cache.Evict(ctx, data.ID, "default")
	create := mapper.store.Create(ctx)
	applyOssConfigDoOnCreate(create, data)
	_, err := create.Save(ctx)
	return err
}

// Import 独立批量新增OSS配置。
func (mapper *OssConfigMapper) Import(ctx context.Context, rows []*dataobject.OssConfigDo) (_result0 error) {
	ctx, operation := observability.StartOperation(ctx)
	defer operation.End(&_result0)
	creates := pkgConvertor.MapSlice(rows, func(row *dataobject.OssConfigDo) *pkgEnt.OssConfigCreate {
		create := mapper.store.Create(ctx)
		applyOssConfigDoOnCreate(create, row)
		return create
	})
	defer func() {
		for _, row := range rows {
			mapper.cache.Evict(ctx, row.ID, "default")
		}
	}()
	err := mapper.store.CreateBulk(ctx, creates...).Exec(ctx)
	var state interface{ SQLState() string }
	if errors.As(err, &state) && state.SQLState() == "23505" {
		return pkgException.Conflict("导入OSS配置已存在")
	}
	return err
}

// Modify 修改OSS配置。
func (mapper *OssConfigMapper) Modify(ctx context.Context, data *dataobject.OssConfigDo) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	if data == nil || data.ID == 0 {
		return nil
	}
	defer mapper.cache.Evict(ctx, data.ID, "default")
	update := mapper.store.UpdateOneID(ctx, data.ID)
	applyOssConfigDoOnUpdate(update, data)
	_, err := update.Save(ctx)
	return err
}

// Remove 删除OSS配置。
func (mapper *OssConfigMapper) Remove(ctx context.Context, ids []*int64) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	keys := []any{"default"}
	for _, id := range ids {
		if id != nil && *id != 0 {
			keys = append(keys, *id)
		}
	}
	var err error
	defer mapper.cache.Evict(ctx, keys...)
	_, err = mapper.store.DeleteByIDs(ctx, pkgConvertor.CompactInt64IDs(ids))
	return err
}

func applyOssConfigDoOnCreate(create *pkgEnt.OssConfigCreate, data *dataobject.OssConfigDo) {
	if create == nil || data == nil {
		return
	}
	create.SetID(data.ID)
	create.SetVersion(data.Version)
	create.SetConfigKey(data.ConfigKey)
	create.SetAccessKey(data.AccessKey)
	create.SetSecretKey(data.SecretKey)
	create.SetBucketName(data.BucketName)
	create.SetNillablePrefix(data.Prefix)
	create.SetEndpoint(data.Endpoint)
	create.SetNillableDomain(data.Domain)
	create.SetNillableRegion(data.Region)
	create.SetAccessPolicy(data.AccessPolicy)
	create.SetIsHTTPS(data.IsHTTPS)
	create.SetIsDefault(data.IsDefault)
	create.SetIsEnable(data.IsEnable)
	create.SetService(data.Service)
	create.SetNillableCreateDept(data.CreateDept)
	create.SetNillableRemark(data.Remark)
	create.SetNillableCreateBy(data.CreateBy)
	create.SetCreateTime(time.Now())
	create.SetNillableRemark(data.Remark)
}

func applyOssConfigDoOnUpdate(update *pkgEnt.OssConfigUpdateOne, data *dataobject.OssConfigDo) {
	if update == nil || data == nil {
		return
	}
	update.SetConfigKey(data.ConfigKey)
	update.SetAccessKey(data.AccessKey)
	update.SetSecretKey(data.SecretKey)
	update.SetBucketName(data.BucketName)
	update.SetNillablePrefix(data.Prefix)
	update.SetEndpoint(data.Endpoint)
	update.SetNillableDomain(data.Domain)
	update.SetNillableRegion(data.Region)
	update.SetAccessPolicy(data.AccessPolicy)
	update.SetIsHTTPS(data.IsHTTPS)
	update.SetIsDefault(data.IsDefault)
	update.SetIsEnable(data.IsEnable)
	update.SetService(data.Service)
	update.SetNillableUpdateBy(data.UpdateBy)
	update.SetUpdateTime(time.Now())
	update.SetNillableRemark(data.Remark)
}
