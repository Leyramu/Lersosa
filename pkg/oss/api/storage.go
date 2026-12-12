package api

import (
	"io"
	"time"

	"github.com/leyramu/lersosa/pkg/oss/entity"
)

// Storage 存储接口.
type Storage interface {
	// Upload 上传文件.
	Upload() (*Result, error)
	// Download 下载文件，返回 ReadCloser，调用方负责关闭.
	Download(objectKey string) (io.ReadCloser, error)
	// Delete 删除文件.
	Delete(objectKey string) error
	// PresignedURL 生成预签名访问 URL.
	PresignedURL(objectKey string, expiry time.Duration) (string, error)
}

// BaseStorage 存储基础字段.
type BaseStorage struct {
	FileInfo *entity.FileInfo
	OssInfo  *entity.OssInfo
}

// Result 存储结果.
type Result struct {
	ObjectKey    string `json:"object_key"`
	OriginalName string `json:"original_name"`
	FileName     string `json:"file_name"`
	FileSuffix   string `json:"file_suffix"`
	URL          string `json:"url"`
	FileSize     int64  `json:"file_size"`
	ContentType  string `json:"content_type"`
	Service      string `json:"service"`
}
