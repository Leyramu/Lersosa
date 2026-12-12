package stellar

import (
	"context"
	"io"

	stellarTypeV1 "github.com/leyramu/lersosa/api/stellar/service/type/v1"
)

// TypeClient Stellar Type gRPC 客户端封装。
type TypeClient struct {
	client stellarTypeV1.TypeClient
}

// NewTypeClient 构造 Stellar Type 客户端。
func NewTypeClient(client stellarTypeV1.TypeClient) *TypeClient {
	return &TypeClient{client: client}
}

// PageType 调用 Stellar Type 服务。
func (client *TypeClient) PageType(ctx context.Context, request *stellarTypeV1.TypePageRequest) (*stellarTypeV1.TypePageReply, error) {
	return client.client.PageType(ctx, request)
}

// GetType 调用 Stellar Type 服务。
func (client *TypeClient) GetType(ctx context.Context, request *stellarTypeV1.TypeGetRequest) (*stellarTypeV1.TypeGetReply, error) {
	return client.client.GetType(ctx, request)
}

// SaveType 调用 Stellar Type 服务。
func (client *TypeClient) SaveType(ctx context.Context, request *stellarTypeV1.TypeSaveRequest) (*stellarTypeV1.TypeSaveReply, error) {
	return client.client.SaveType(ctx, request)
}

// ImportType 发送模板文件流。
func (client *TypeClient) ImportType(ctx context.Context, request *stellarTypeV1.TypeImportRequest, file io.Reader) (*stellarTypeV1.TypeImportReply, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := client.client.ImportType(ctx)
	if err != nil {
		return nil, err
	}
	if err := stream.Send(request); err != nil {
		return nil, err
	}
	buffer := make([]byte, 256*1024)
	for {
		n, readErr := file.Read(buffer)
		if n > 0 {
			if err := stream.Send(&stellarTypeV1.TypeImportRequest{Payload: &stellarTypeV1.TypeImportRequest_Content{Content: buffer[:n]}}); err != nil {
				return nil, err
			}
		}
		if readErr == io.EOF {
			return stream.CloseAndRecv()
		}
		if readErr != nil {
			return nil, readErr
		}
	}
}

// ModifyType 调用 Stellar Type 服务。
func (client *TypeClient) ModifyType(ctx context.Context, request *stellarTypeV1.TypeModifyRequest) (*stellarTypeV1.TypeModifyReply, error) {
	return client.client.ModifyType(ctx, request)
}

// RemoveType 调用 Stellar Type 服务。
func (client *TypeClient) RemoveType(ctx context.Context, request *stellarTypeV1.TypeRemoveRequest) (*stellarTypeV1.TypeRemoveReply, error) {
	return client.client.RemoveType(ctx, request)
}
