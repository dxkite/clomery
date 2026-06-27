package storage

import (
	"io"
	"time"
)

// PutOptions 上传对象选项
type PutOptions struct {
	ContentType string            // MIME 类型
	Metadata    map[string]string // 自定义元数据
}

// PutResult 上传对象结果
type PutResult struct {
	Key  string // 对象 key
	ETag string // 对象 ETag（MD5 或其他哈希）
	URL  string // 访问 URL
	URI  string // 对象 URI
}

// GetObjectResult 获取对象结果
type GetObjectResult struct {
	SHA256        string        // 对象的 SHA256 哈希值
	ETag          string        // 对象 ETag（MD5 或其他哈希）
	ContentType   string        // MIME 类型
	Body          io.ReadCloser // 对象内容
	ContentLength int64         // 对象大小
}

// ObjectInfo 对象信息
type ObjectInfo struct {
	SHA256       string // 对象的 SHA256 哈希值
	Key          string
	Size         int64
	ETag         string
	LastModified time.Time
	ContentType  string
}

// MultipartUpload Multipart Upload 会话
type MultipartUpload struct {
	UploadID string // 上传会话 ID
	Key      string // 对象 key
}

// UploadedPart 已上传的分片
type UploadedPart struct {
	PartNumber int    // 分片编号（从 1 开始）
	ETag       string // 分片 ETag
	Size       int64  // 分片大小
}
