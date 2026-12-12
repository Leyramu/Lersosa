package provider

import (
	"google.golang.org/grpc"

	candidateV1 "github.com/leyramu/lersosa/api/stellar/service/candidate/v1"
	knownV1 "github.com/leyramu/lersosa/api/stellar/service/known/v1"
	stellarTypeV1 "github.com/leyramu/lersosa/api/stellar/service/type/v1"
	"github.com/leyramu/lersosa/app/bff/web/internal/conf"
	pkgGrpcConn "github.com/leyramu/lersosa/pkg/grpcconn"
)

const stellarServiceClusterName = "stellar"

// StellarGrpcConn Stellar 服务 gRPC 连接接口。
type StellarGrpcConn struct {
	*grpc.ClientConn
}

// NewStellarClientConn 构造 Stellar 服务的 gRPC 连接。
func NewStellarClientConn(cfg *conf.Bootstrap_Client) (*StellarGrpcConn, func(), error) {
	conn, cleanup, err := pkgGrpcConn.NewClientConnFromMap(cfg.GetGrpc(), stellarServiceClusterName)
	if err != nil {
		return nil, cleanup, err
	}
	return &StellarGrpcConn{ClientConn: conn}, cleanup, nil
}

// ProvideCandidateServiceClient 构造候选聚合原始 gRPC 客户端。
func ProvideCandidateServiceClient(conn *StellarGrpcConn) candidateV1.CandidateClient {
	return candidateV1.NewCandidateClient(conn.ClientConn)
}

// ProvideTypeServiceClient 构造 Type 原始 gRPC 客户端。
func ProvideTypeServiceClient(conn *StellarGrpcConn) stellarTypeV1.TypeClient {
	return stellarTypeV1.NewTypeClient(conn.ClientConn)
}

// ProvideKnownServiceClient 构造 Known 原始 gRPC 客户端。
func ProvideKnownServiceClient(conn *StellarGrpcConn) knownV1.KnownClient {
	return knownV1.NewKnownClient(conn.ClientConn)
}
