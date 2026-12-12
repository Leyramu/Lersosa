package resource

import (
	"context"
	"io"

	ossconfigV1 "github.com/leyramu/lersosa/api/resource/service/ossconfig/v1"
)

// OssConfigClient Resource OssConfig gRPC 客户端封装。
type OssConfigClient struct {
	client ossconfigV1.OssConfigClient
}

// NewOssConfigClient 构造 Resource OssConfig 客户端。
func NewOssConfigClient(client ossconfigV1.OssConfigClient) *OssConfigClient {
	return &OssConfigClient{client: client}
}

// PageOssConfig 调用 Resource OssConfig 服务。
func (client *OssConfigClient) PageOssConfig(ctx context.Context, request *ossconfigV1.OssConfigPageRequest) (*ossconfigV1.OssConfigPageReply, error) {
	return client.client.PageOssConfig(ctx, request)
}

// GetOssConfig 调用 Resource OssConfig 服务。
func (client *OssConfigClient) GetOssConfig(ctx context.Context, request *ossconfigV1.OssConfigGetRequest) (*ossconfigV1.OssConfigGetReply, error) {
	return client.client.GetOssConfig(ctx, request)
}

// SaveOssConfig 调用 Resource OssConfig 服务。
func (client *OssConfigClient) SaveOssConfig(ctx context.Context, request *ossconfigV1.OssConfigSaveRequest) (*ossconfigV1.OssConfigSaveReply, error) {
	return client.client.SaveOssConfig(ctx, request)
}

// ImportOssConfig 发送模板文件流。
func (client *OssConfigClient) ImportOssConfig(ctx context.Context, request *ossconfigV1.OssConfigImportRequest, file io.Reader) (*ossconfigV1.OssConfigImportReply, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := client.client.ImportOssConfig(ctx)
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
			if err := stream.Send(&ossconfigV1.OssConfigImportRequest{Payload: &ossconfigV1.OssConfigImportRequest_Content{Content: buffer[:n]}}); err != nil {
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

// ModifyOssConfig 调用 Resource OssConfig 服务。
func (client *OssConfigClient) ModifyOssConfig(ctx context.Context, request *ossconfigV1.OssConfigModifyRequest) (*ossconfigV1.OssConfigModifyReply, error) {
	return client.client.ModifyOssConfig(ctx, request)
}

// RemoveOssConfig 调用 Resource OssConfig 服务。
func (client *OssConfigClient) RemoveOssConfig(ctx context.Context, request *ossconfigV1.OssConfigRemoveRequest) (*ossconfigV1.OssConfigRemoveReply, error) {
	return client.client.RemoveOssConfig(ctx, request)
}

// GetDefaultOssConfig 调用 Resource OssConfig 服务。
func (client *OssConfigClient) GetDefaultOssConfig(ctx context.Context, request *ossconfigV1.OssConfigGetDefaultRequest) (*ossconfigV1.OssConfigGetDefaultReply, error) {
	return client.client.GetDefaultOssConfig(ctx, request)
}
