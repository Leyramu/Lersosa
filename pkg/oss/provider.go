package oss

import (
	"github.com/goforj/wire"

	"github.com/leyramu/lersosa/pkg/oss/template"
)

// ProviderSet OSS 通用服务提供者。
var ProviderSet = wire.NewSet(template.NewStorageTemplate)
