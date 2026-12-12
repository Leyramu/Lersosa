package template

import (
	"strings"
	"testing"
	"time"

	"github.com/leyramu/lersosa/pkg/oss/entity"
)

func TestStorageTemplateUsesExplicitType(t *testing.T) {
	storage := NewStorageTemplate()
	file, err := entity.NewFileInfo(1, "candidate.bin", "bin", "application/octet-stream", strings.NewReader("x"))
	if err != nil {
		t.Fatal(err)
	}
	// An invalid endpoint fails client construction without making any network requests.
	operations := map[string]func(*entity.OssInfo) error{
		"upload": func(info *entity.OssInfo) error { _, err := storage.Upload(file, info); return err },
		"download": func(info *entity.OssInfo) error {
			reader, err := storage.Download("candidate.bin", info)
			if reader != nil {
				_ = reader.Close()
			}
			return err
		},
		"delete": func(info *entity.OssInfo) error { return storage.Delete("candidate.bin", info) },
		"presigned URL": func(info *entity.OssInfo) error {
			_, err := storage.PresignedURL("candidate.bin", time.Minute, info)
			return err
		},
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			info := &entity.OssInfo{ConfigKey: "candidate-files", Type: entity.TypeRustFS, Endpoint: "https://invalid/path"}
			err := operation(info)
			if err == nil || !strings.Contains(err.Error(), "创建 RustFS 客户端失败") {
				t.Fatalf("got %v; want RustFS client construction error", err)
			}
		})
	}
}
