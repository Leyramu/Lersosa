package template

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/leyramu/lersosa/pkg/oss/api"
	"github.com/leyramu/lersosa/pkg/oss/entity"
	"github.com/leyramu/lersosa/pkg/oss/factory"
)

// StorageTemplate 模板模式.
type StorageTemplate struct{}

// NewStorageTemplate 创建 StorageTemplate 实例.
func NewStorageTemplate() *StorageTemplate {
	return &StorageTemplate{}
}

// Upload 上传文件.
func (t *StorageTemplate) Upload(fileInfo *entity.FileInfo, ossInfo *entity.OssInfo) (*api.Result, error) {
	if fileInfo == nil {
		return nil, errors.New("fileInfo不能为空")
	}
	if ossInfo == nil {
		return nil, errors.New("ossInfo不能为空")
	}
	parsedType, err := entity.ParseType(string(ossInfo.Type))
	if err != nil {
		return nil, fmt.Errorf("无效的OSS存储类型 '%s': %w", ossInfo.Type, err)
	}

	ossInfo.Type = parsedType

	storage, err := factory.GetStorage(fileInfo, ossInfo)
	if err != nil {
		return nil, fmt.Errorf("创建存储实例失败: %w", err)
	}

	return storage.Upload()
}

// Download 下载文件.
func (t *StorageTemplate) Download(objectKey string, ossInfo *entity.OssInfo) (io.ReadCloser, error) {
	if ossInfo == nil {
		return nil, errors.New("ossInfo不能为空")
	}
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return nil, errors.New("对象键为空")
	}
	parsedType, err := entity.ParseType(string(ossInfo.Type))
	if err != nil {
		return nil, fmt.Errorf("无效的OSS存储类型 '%s': %w", ossInfo.Type, err)
	}
	ossInfo.Type = parsedType

	storage, err := factory.GetStorage(nil, ossInfo)
	if err != nil {
		return nil, fmt.Errorf("创建存储实例失败: %w", err)
	}

	return storage.Download(objectKey)
}

// Delete 删除文件.
func (t *StorageTemplate) Delete(objectKey string, ossInfo *entity.OssInfo) error {
	if ossInfo == nil {
		return errors.New("ossInfo不能为空")
	}
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return errors.New("对象键为空")
	}
	parsedType, err := entity.ParseType(string(ossInfo.Type))
	if err != nil {
		return fmt.Errorf("无效的OSS存储类型 '%s': %w", ossInfo.Type, err)
	}
	ossInfo.Type = parsedType

	storage, err := factory.GetStorage(nil, ossInfo)
	if err != nil {
		return fmt.Errorf("创建存储实例失败: %w", err)
	}

	return storage.Delete(objectKey)
}

// PresignedURL 生成预签名访问 URL.
func (t *StorageTemplate) PresignedURL(objectKey string, expiry time.Duration, ossInfo *entity.OssInfo) (string, error) {
	if ossInfo == nil {
		return "", errors.New("ossInfo不能为空")
	}
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return "", errors.New("对象键为空")
	}
	parsedType, err := entity.ParseType(string(ossInfo.Type))
	if err != nil {
		return "", fmt.Errorf("无效的OSS存储类型 '%s': %w", ossInfo.Type, err)
	}
	ossInfo.Type = parsedType

	storage, err := factory.GetStorage(nil, ossInfo)
	if err != nil {
		return "", fmt.Errorf("创建存储实例失败: %w", err)
	}

	return storage.PresignedURL(objectKey, expiry)
}
