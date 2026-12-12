package ent

import (
	"context"

	pkgEnt "github.com/leyramu/lersosa/pkg/db/ent"
	pkgOss "github.com/leyramu/lersosa/pkg/db/ent/oss"
	pkgTx "github.com/leyramu/lersosa/pkg/tx"
)

// OssStore OSS数据存储层。
type OssStore struct {
	database *pkgEnt.Client
}

// NewOssStore 创建OSS存储实例。
func NewOssStore(database *pkgEnt.Client) *OssStore {
	return &OssStore{database: database}
}

func (store *OssStore) client(ctx context.Context) *pkgEnt.Client {
	return pkgTx.Client(ctx, store.database)
}

// Query 构建OSS查询对象。
func (store *OssStore) Query(ctx context.Context) *pkgEnt.OssQuery {
	return store.client(ctx).Oss.Query()
}

// Get 根据ID获取OSS。
func (store *OssStore) Get(ctx context.Context, id int64) (*pkgEnt.Oss, error) {
	return store.client(ctx).Oss.Get(ctx, id)
}

// Create 构建OSS创建对象。
func (store *OssStore) Create(ctx context.Context) *pkgEnt.OssCreate {
	return store.client(ctx).Oss.Create()
}

// UpdateOneID 根据ID构建OSS更新对象。
func (store *OssStore) UpdateOneID(ctx context.Context, id int64) *pkgEnt.OssUpdateOne {
	return store.client(ctx).Oss.UpdateOneID(id)
}

// DeleteByIDs 批量删除OSS。
func (store *OssStore) DeleteByIDs(ctx context.Context, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return store.client(ctx).Oss.Delete().Where(pkgOss.IDIn(ids...)).Exec(ctx)
}
