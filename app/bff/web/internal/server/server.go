package server

import (
	"github.com/goforj/wire"

	"github.com/leyramu/lersosa/app/bff/web/internal/server/http"
	"github.com/leyramu/lersosa/app/bff/web/internal/server/http/interceptor"
)

// ProviderSet 服务器提供者。
var ProviderSet = wire.NewSet(
	interceptor.ProviderSet,
	http.NewHTTPServer,
)
