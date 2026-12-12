package event

import (
	"github.com/leyramu/lersosa/app/resource/service/internal/server/event/registrar"
	pkgEvent "github.com/leyramu/lersosa/pkg/event"
)

// NewEventServer 创建共享事件服务器并注册适配器层注入的订阅者聚合器。
func NewEventServer(registrars *registrar.Registrars) *pkgEvent.Server {
	srv := pkgEvent.NewServer()
	registrars.RegisterEvent(srv)
	return srv
}
