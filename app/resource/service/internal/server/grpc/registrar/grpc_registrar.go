package registrar

import (
	"github.com/go-kratos/kratos/v3/transport/grpc"

	ossV1 "github.com/leyramu/lersosa/api/resource/service/oss/v1"
	ossConfigV1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"
	ossRpc "github.com/leyramu/lersosa/app/resource/service/internal/adapter/oss/rpc"
	ossConfigRpc "github.com/leyramu/lersosa/app/resource/service/internal/adapter/ossconfig/rpc"
)

// Registrars 资源服务 gRPC 注册器集合。
type Registrars struct {
	Oss       *ossRpc.OssAdapter
	OssConfig *ossConfigRpc.OssConfigAdapter
}

// RegisterGRPC 注册资源服务 gRPC 接口。
func (registrars *Registrars) RegisterGRPC(srv *grpc.Server) {
	ossV1.RegisterOssServer(srv, registrars.Oss)
	ossConfigV1.RegisterOssConfigServer(srv, registrars.OssConfig)
}

// NewRegistrars 构造资源服务 gRPC 注册器集合。
func NewRegistrars(
	oss *ossRpc.OssAdapter,
	ossConfig *ossConfigRpc.OssConfigAdapter,
) *Registrars {
	return &Registrars{Oss: oss, OssConfig: ossConfig}
}
