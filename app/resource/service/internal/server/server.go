package server

import (
	"github.com/goforj/wire"

	"github.com/leyramu/lersosa/app/resource/service/internal/server/event"
	eventRegistrar "github.com/leyramu/lersosa/app/resource/service/internal/server/event/registrar"
	"github.com/leyramu/lersosa/app/resource/service/internal/server/grpc"
	"github.com/leyramu/lersosa/app/resource/service/internal/server/grpc/registrar"
)

// GrpcProviderSet grpc 服务提供者。
var GrpcProviderSet = wire.NewSet(
	registrar.NewRegistrars,
	grpc.NewGRPCServer,
)

// EventProviderSet 事件服务器提供者。
var EventProviderSet = wire.NewSet(
	eventRegistrar.NewRegistrars,
	event.NewEventServer,
)

// ProviderSet 服务器提供商。
var ProviderSet = wire.NewSet(
	GrpcProviderSet,
	EventProviderSet,
)
