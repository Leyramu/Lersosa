package stellar

import (
	"context"

	v1 "github.com/leyramu/lersosa/api/stellar/service/candidate/v1"
)

// CandidateClient 候选聚合服务的 gRPC 客户端封装。
type CandidateClient struct {
	client v1.CandidateClient
}

func NewCandidateClient(client v1.CandidateClient) *CandidateClient {
	return &CandidateClient{client: client}
}

func (c *CandidateClient) GetCandidate(ctx context.Context, request *v1.CandidateGetRequest) (*v1.CandidateGetReply, error) {
	return c.client.GetCandidate(ctx, request)
}

func (c *CandidateClient) PageCandidate(ctx context.Context, request *v1.CandidatePageRequest) (*v1.CandidatePageReply, error) {
	return c.client.PageCandidate(ctx, request)
}

func (c *CandidateClient) SaveCandidate(ctx context.Context, request *v1.CandidateSaveRequest) (*v1.CandidateSaveReply, error) {
	return c.client.SaveCandidate(ctx, request)
}

func (c *CandidateClient) ModifyCandidate(ctx context.Context, request *v1.CandidateModifyRequest) (*v1.CandidateModifyReply, error) {
	return c.client.ModifyCandidate(ctx, request)
}

func (c *CandidateClient) RemoveCandidate(ctx context.Context, request *v1.CandidateRemoveRequest) (*v1.CandidateRemoveReply, error) {
	return c.client.RemoveCandidate(ctx, request)
}
