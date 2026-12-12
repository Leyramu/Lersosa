package registrar

import (
	ossEvent "github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/event"
	ossConfigEvent "github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/event"
	pkgEvent "github.com/leyramu/lersosa/pkg/event"
)

// Registrars 聚合各领域事件订阅者，订阅者由适配器层 provider 注入依赖图。
type Registrars struct {
	Oss       *ossEvent.OssEventSubscriber
	OssConfig *ossConfigEvent.OssConfigEventSubscriber
}

// RegisterEvent 将聚合的订阅者注册进共享事件服务器。
func (r *Registrars) RegisterEvent(srv *pkgEvent.Server) {
	srv.Register(
		r.Oss,
		r.OssConfig,
	)
}

// NewRegistrars 构造事件订阅者聚合器。
func NewRegistrars(
	oss *ossEvent.OssEventSubscriber,
	ossConfig *ossConfigEvent.OssConfigEventSubscriber,
) *Registrars {
	return &Registrars{
		Oss:       oss,
		OssConfig: ossConfig,
	}
}
