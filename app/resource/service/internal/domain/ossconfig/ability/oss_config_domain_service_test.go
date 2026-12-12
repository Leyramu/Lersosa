package ability

import (
	"context"
	"testing"

	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/model"
	"github.com/leyramu/lersosa/pkg/log"
)

type ossConfigGatewayStub struct {
	current  *model.OssConfigE
	modified *model.OssConfigE
	getCalls int
}

func (stub *ossConfigGatewayStub) Get(context.Context, int64) (*model.OssConfigE, error) {
	stub.getCalls++
	return stub.current, nil
}

func (stub *ossConfigGatewayStub) Save(context.Context, *model.OssConfigE) error { return nil }

func (stub *ossConfigGatewayStub) Modify(_ context.Context, entity *model.OssConfigE) error {
	stub.modified = entity
	return nil
}

func (stub *ossConfigGatewayStub) Remove(context.Context, []*int64) error { return nil }

func TestModifyOssConfigWritesValidatedEntityWithoutQuerying(t *testing.T) {
	stub := &ossConfigGatewayStub{}
	service := NewOssConfigDomainService(stub, log.DefaultLogger)

	err := service.ModifyOssConfig(context.Background(), &model.OssConfigE{
		ID:         2100437977727770601,
		ConfigKey:  "private-bucket",
		AccessKey:  "access-key",
		SecretKey:  "preserved-secret",
		BucketName: "bucket",
		Endpoint:   "http://localhost:9000",
	})
	if err != nil {
		t.Fatalf("ModifyOssConfig() error = %v", err)
	}
	if stub.getCalls != 0 {
		t.Fatalf("domain service queried current state %d times", stub.getCalls)
	}
	if stub.modified == nil || stub.modified.SecretKey != "preserved-secret" {
		t.Fatalf("modified secret = %q, want provided secret", stub.modified.SecretKey)
	}
}
