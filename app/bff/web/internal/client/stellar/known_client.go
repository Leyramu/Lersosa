package stellar

import (
	"context"
	"io"

	knownV1 "github.com/leyramu/lersosa/api/stellar/service/known/v1"
)

// KnownClient Stellar Known gRPC 客户端封装。
type KnownClient struct {
	client knownV1.KnownClient
}

// NewKnownClient 构造 Stellar Known 客户端。
func NewKnownClient(client knownV1.KnownClient) *KnownClient {
	return &KnownClient{client: client}
}

// PageKnown 调用 Stellar Known 服务。
func (client *KnownClient) PageKnown(ctx context.Context, request *knownV1.KnownPageRequest) (*knownV1.KnownPageReply, error) {
	return client.client.PageKnown(ctx, request)
}

// GetKnown 调用 Stellar Known 服务。
func (client *KnownClient) GetKnown(ctx context.Context, request *knownV1.KnownGetRequest) (*knownV1.KnownGetReply, error) {
	return client.client.GetKnown(ctx, request)
}

// SaveKnown 调用 Stellar Known 服务。
func (client *KnownClient) SaveKnown(ctx context.Context, request *knownV1.KnownSaveRequest) (*knownV1.KnownSaveReply, error) {
	return client.client.SaveKnown(ctx, request)
}

// ImportKnown 发送模板文件流。
func (client *KnownClient) ImportKnown(ctx context.Context, request *knownV1.KnownImportRequest, file io.Reader) (*knownV1.KnownImportReply, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := client.client.ImportKnown(ctx)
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
			if err := stream.Send(&knownV1.KnownImportRequest{Payload: &knownV1.KnownImportRequest_Content{Content: buffer[:n]}}); err != nil {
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

// ModifyKnown 调用 Stellar Known 服务。
func (client *KnownClient) ModifyKnown(ctx context.Context, request *knownV1.KnownModifyRequest) (*knownV1.KnownModifyReply, error) {
	return client.client.ModifyKnown(ctx, request)
}

// RemoveKnown 调用 Stellar Known 服务。
func (client *KnownClient) RemoveKnown(ctx context.Context, request *knownV1.KnownRemoveRequest) (*knownV1.KnownRemoveReply, error) {
	return client.client.RemoveKnown(ctx, request)
}
