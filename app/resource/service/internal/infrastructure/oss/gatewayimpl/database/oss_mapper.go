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
	"strings"
	"time"

	"github.com/leyramu/lersosa/pkg/log"
	"github.com/leyramu/lersosa/pkg/observability"

	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/convertor"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database/dataobject"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/oss/gatewayimpl/database/ent"
	pkgCache "github.com/leyramu/lersosa/pkg/cache"
	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	pkgOss "github.com/leyramu/lersosa/pkg/db/ent/oss"
	"github.com/leyramu/lersosa/pkg/db/ent/predicate"
	pkgQuery "github.com/leyramu/lersosa/pkg/db/query"
	pkgConvertor "github.com/leyramu/lersosa/pkg/utils/convertor"
)

// OssMapper OSS数据映射层。
type OssMapper struct {
	store *ent.OssStore
	cache *pkgCache.Region
	log   *log.Helper
}

// NewOssMapper 创建OSS数据映射层实例。
func NewOssMapper(store *ent.OssStore, cacheManager *pkgCache.Manager, logger log.Logger) *OssMapper {
	return &OssMapper{
		store: store,
		cache: pkgCache.NewRegion(cacheManager, "resource:oss"),
		log:   log.NewHelper(logger),
	}
}

// List 获取OSS列表。
func (mapper *OssMapper) List(ctx context.Context, condition *dataobject.OssDo, ids []int64) (_result0 []*dataobject.OssDo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return pkgCache.LoadReadList(ctx, mapper.cache, pkgCache.StandardReadPolicy("List"), []any{condition, ids}, func(ctx context.Context) ([]*dataobject.OssDo, error) {
		query := mapper.applyConditions(mapper.store.Query(ctx), condition)
		if len(ids) > 0 {
			query.Where(pkgOss.IDIn(ids...))
		}
		rows, err := query.Order(pkgOss.ByID()).All(ctx)
		if err != nil {
			return nil, err
		}
		return pkgConvertor.MapSlice(rows, convertor.ToOssDoFromEnt), nil
	})
}

// Get 获取单个OSS。
func (mapper *OssMapper) Get(ctx context.Context, id int64) (_result0 *dataobject.OssDo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	return pkgCache.LoadReadModel(ctx, mapper.cache, pkgCache.StandardReadPolicy("Get"), id, func(ctx context.Context) (*dataobject.OssDo, error) {
		if id == 0 {
			return nil, nil
		}
		row, err := mapper.store.Get(ctx, id)
		if err != nil {
			if pkgEnt.IsNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		return convertor.ToOssDoFromEnt(row), nil
	})
}

// ListByIDs 根据 ID 列表批量查询 OSS 记录。
func (mapper *OssMapper) ListByIDs(ctx context.Context, ids []int64) (_result0 []*dataobject.OssDo, _result1 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result1)

	if len(ids) == 0 {
		return nil, nil
	}
	return pkgCache.LoadReadList(ctx, mapper.cache, pkgCache.StandardReadPolicy("ListByIDs"), []any{ids}, func(ctx context.Context) ([]*dataobject.OssDo, error) {
		rows, err := mapper.store.Query(ctx).Where(pkgOss.IDIn(ids...)).All(ctx)
		if err != nil {
			return nil, err
		}
		return pkgConvertor.MapSlice(rows, convertor.ToOssDoFromEnt), nil
	})
}

func (mapper *OssMapper) applyConditions(query *pkgEnt.OssQuery, condition *dataobject.OssDo) *pkgEnt.OssQuery {
	if condition == nil {
		condition = &dataobject.OssDo{}
	}
	if condition.Service != "" {
		query = query.Where(pkgOss.ServiceEQ(normalizeService(condition.Service)))
	}
	query = query.Where(pkgQuery.New[predicate.Oss]().
		Text(pkgOss.FieldObjectKey, condition.ObjectKey).
		Text(pkgOss.FieldFileName, condition.FileName).
		Text(pkgOss.FieldOriginalName, condition.OriginalName).
		Text(pkgOss.FieldURL, condition.URL).
		OptText(pkgOss.FieldContentType, condition.ContentType).
		Preds()...)

	if condition.FileSuffix != "" {
		query = query.Where(pkgOss.FileSuffixEQ(condition.FileSuffix))
	}

	if condition.IsEnableFilter != nil {
		query = query.Where(pkgOss.IsEnableEQ(*condition.IsEnableFilter))
	}
	return query
}

// Save 保存OSS。
func (mapper *OssMapper) Save(ctx context.Context, data *dataobject.OssDo) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	if data == nil {
		return nil
	}
	defer mapper.cache.Evict(ctx, data.ID)
	create := mapper.store.Create(ctx)
	applyOssDoOnCreate(create, data)
	_, err := create.Save(ctx)
	return err
}

// Modify 修改OSS。
func (mapper *OssMapper) Modify(ctx context.Context, data *dataobject.OssDo) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	if data == nil || data.ID == 0 {
		return nil
	}
	defer mapper.cache.Evict(ctx, data.ID)
	update := mapper.store.UpdateOneID(ctx, data.ID)
	applyOssDoOnUpdate(update, data)
	_, err := update.Save(ctx)
	return err
}

// Remove 删除OSS。
func (mapper *OssMapper) Remove(ctx context.Context, ids []*int64) (_result0 error) {
	ctx, _operation := observability.StartOperation(ctx)
	defer _operation.End(&_result0)

	defer mapper.cache.EvictInt64Pointers(ctx, ids...)
	_, err := mapper.store.DeleteByIDs(ctx, pkgConvertor.CompactInt64IDs(ids))
	return err
}

func applyOssDoOnCreate(create *pkgEnt.OssCreate, data *dataobject.OssDo) {
	if create == nil || data == nil {
		return
	}
	create.SetID(data.ID)
	create.SetVersion(data.Version)
	create.SetObjectKey(data.ObjectKey)
	create.SetFileName(data.FileName)
	create.SetOriginalName(data.OriginalName)
	create.SetFileSuffix(data.FileSuffix)
	create.SetURL(data.URL)
	create.SetFileSize(data.FileSize)
	create.SetNillableContentType(data.ContentType)
	create.SetIsEnable(data.IsEnable)
	create.SetNillableCreateDept(data.CreateDept)
	create.SetNillableRemark(data.Remark)
	create.SetNillableCreateBy(data.CreateBy)
	create.SetCreateTime(time.Now())
	if service := normalizeService(data.Service); service != "" {
		create.SetService(service)
	}
}

func applyOssDoOnUpdate(update *pkgEnt.OssUpdateOne, data *dataobject.OssDo) {
	if update == nil || data == nil {
		return
	}
	if data.FileName != "" {
		update.SetFileName(data.FileName)
	}
	if data.OriginalName != "" {
		update.SetOriginalName(data.OriginalName)
	}
	if data.FileSuffix != "" {
		update.SetFileSuffix(data.FileSuffix)
	}
	if data.URL != "" {
		update.SetURL(data.URL)
	}
	if data.FileSize > 0 {
		update.SetFileSize(data.FileSize)
	}
	update.SetNillableContentType(data.ContentType)
	update.SetIsEnable(data.IsEnable)
	if service := normalizeService(data.Service); service != "" {
		update.SetService(service)
	}
	update.SetNillableRemark(data.Remark)
	update.SetNillableUpdateBy(data.UpdateBy)
	update.SetUpdateTime(time.Now())
}

func normalizeService(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	return value
}
