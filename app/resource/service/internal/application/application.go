package application

import (
	"github.com/goforj/wire"

	ossService "github.com/leyramu/lersosa/app/resource/service/internal/application/oss/service"
	ossConfigService "github.com/leyramu/lersosa/app/resource/service/internal/application/ossconfig/service"
)

// OssProviderSet OSS 限界上下文应用层提供者。
var OssProviderSet = wire.NewSet(
	ossService.NewOssServiceImpl,
)

// OssConfigProviderSet OSS 配置限界上下文应用层提供者。
var OssConfigProviderSet = wire.NewSet(
	ossConfigService.NewOssConfigServiceImpl,
)

// ProviderSet 服务提供者。
var ProviderSet = wire.NewSet(
	OssProviderSet,
	OssConfigProviderSet,
)
