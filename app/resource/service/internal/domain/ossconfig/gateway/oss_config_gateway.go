package gateway

import (
	"context"

	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/model"
)

// OssConfigGateway OSS配置仓储网关。
type OssConfigGateway interface {
	Get(context.Context, int64) (*model.OssConfigE, error)
	Save(context.Context, *model.OssConfigE) error
	Import(context.Context, []*model.OssConfigE) error
	Modify(context.Context, *model.OssConfigE) error
	Remove(context.Context, []*int64) error
}
