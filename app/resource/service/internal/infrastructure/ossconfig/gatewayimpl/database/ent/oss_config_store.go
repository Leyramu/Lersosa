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

package ent

import (
	"context"

	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	pkgOssConfig "github.com/leyramu/lersosa/pkg/db/ent/ossconfig"
	pkgTx "github.com/leyramu/lersosa/pkg/tx"
)

// OssConfigStore OSS配置数据存储层。
type OssConfigStore struct {
	database *pkgEnt.Client
}

// NewOssConfigStore 创建OSS配置存储实例。
func NewOssConfigStore(database *pkgEnt.Client) *OssConfigStore {
	return &OssConfigStore{database: database}
}

// client 获取数据库客户端。
func (store *OssConfigStore) client(ctx context.Context) *pkgEnt.Client {
	return pkgTx.Client(ctx, store.database)
}

// Query 构建OSS配置查询对象。
func (store *OssConfigStore) Query(ctx context.Context) *pkgEnt.OssConfigQuery {
	return store.client(ctx).OssConfig.Query()
}

// Get 根据ID获取OSS配置。
func (store *OssConfigStore) Get(ctx context.Context, id int64) (*pkgEnt.OssConfig, error) {
	return store.client(ctx).OssConfig.Get(ctx, id)
}

// Create 构建OSS配置创建对象。
func (store *OssConfigStore) Create(ctx context.Context) *pkgEnt.OssConfigCreate {
	return store.client(ctx).OssConfig.Create()
}

// CreateBulk 构建事务内批量新增。
func (store *OssConfigStore) CreateBulk(ctx context.Context, creates ...*pkgEnt.OssConfigCreate) *pkgEnt.OssConfigCreateBulk {
	return store.client(ctx).OssConfig.CreateBulk(creates...)
}

// UpdateOneID 根据ID构建OSS配置更新对象。
func (store *OssConfigStore) UpdateOneID(ctx context.Context, id int64) *pkgEnt.OssConfigUpdateOne {
	return store.client(ctx).OssConfig.UpdateOneID(id)
}

// DeleteByIDs 批量删除OSS配置。
func (store *OssConfigStore) DeleteByIDs(ctx context.Context, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return store.client(ctx).OssConfig.Delete().Where(pkgOssConfig.IDIn(ids...)).Exec(ctx)
}
