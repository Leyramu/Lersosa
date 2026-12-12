package domain

import (
	"github.com/goforj/wire"

	ossAbility "github.com/leyramu/lersosa/app/resource/service/internal/domain/oss/ability"
	ossConfigAbility "github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/ability"
)

// ProviderSet 领域提供者。
var ProviderSet = wire.NewSet(
	ossAbility.NewOssDomainService,
	ossConfigAbility.NewOssConfigDomainService,
)
