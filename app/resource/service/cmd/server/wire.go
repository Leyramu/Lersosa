//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v3"
	"github.com/goforj/wire"

	"github.com/leyramu/lersosa/app/resource/service/internal/adapter"
	"github.com/leyramu/lersosa/app/resource/service/internal/application"
	"github.com/leyramu/lersosa/app/resource/service/internal/conf"
	"github.com/leyramu/lersosa/app/resource/service/internal/domain"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure"
	"github.com/leyramu/lersosa/app/resource/service/internal/server"
	pkgLog "github.com/leyramu/lersosa/pkg/log"
)

// wireApp init kratos application.
func wireApp(*conf.Bootstrap_Server, *conf.Bootstrap_Infrastructure, pkgLog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		infrastructure.ProviderSet,
		domain.ProviderSet,
		application.ProviderSet,
		adapter.ProviderSet,
		server.ProviderSet,
		newApp,
	))
}
