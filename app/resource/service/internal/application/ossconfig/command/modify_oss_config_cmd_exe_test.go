package command

import (
	"testing"

	"github.com/leyramu/lersosa/app/resource/service/internal/domain/ossconfig/model"
	"github.com/leyramu/lersosa/app/resource/service/internal/infrastructure/ossconfig/gatewayimpl/database/dataobject"
)

func TestPreserveOssConfigSecretUsesCurrentValueWhenOmitted(t *testing.T) {
	entity := &model.OssConfigE{ID: 2100437977727770601}
	current := &dataobject.OssConfigDo{ID: entity.ID, SecretKey: "existing-secret"}

	if err := preserveOssConfigSecret(entity, current); err != nil {
		t.Fatalf("preserveOssConfigSecret() error = %v", err)
	}
	if entity.SecretKey != "existing-secret" {
		t.Fatalf("secret = %q, want existing secret", entity.SecretKey)
	}
}

func TestPreserveOssConfigSecretKeepsExplicitValue(t *testing.T) {
	entity := &model.OssConfigE{ID: 2100437977727770601, SecretKey: "replacement-secret"}

	if err := preserveOssConfigSecret(entity, nil); err != nil {
		t.Fatalf("preserveOssConfigSecret() error = %v", err)
	}
	if entity.SecretKey != "replacement-secret" {
		t.Fatalf("secret = %q, want replacement secret", entity.SecretKey)
	}
}

func TestPreserveOssConfigSecretRejectsMissingConfiguration(t *testing.T) {
	entity := &model.OssConfigE{ID: 2100437977727770601}

	if err := preserveOssConfigSecret(entity, nil); err == nil {
		t.Fatal("preserveOssConfigSecret() error = nil, want missing configuration error")
	}
}
