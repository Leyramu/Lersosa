package api

import (
	"context"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto"
	"github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/dto/co"
)

// OssConfigServiceI OSS配置业务接口。
type OssConfigServiceI interface {
	PageOssConfig(context.Context, *dto.PageOssConfigQry) ([]*co.OssConfigPageCo, int32, error)
	GetOssConfig(context.Context, *dto.GetOssConfigQry) (*co.OssConfigGetCo, error)
	GetDefaultOssConfig(context.Context, *dto.GetDefaultOssConfigQry) (*co.OssConfigGetCo, error)
	SaveOssConfig(context.Context, *dto.SaveOssConfigCmd) error
	ModifyOssConfig(context.Context, *dto.ModifyOssConfigCmd) error
	RemoveOssConfig(context.Context, *dto.RemoveOssConfigCmd) error
}
