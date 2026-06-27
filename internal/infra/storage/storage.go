package storage

import (
	"context"
	"io"
)

// StorageDriver 存储驱动接口（基于 S3 协议设计）
type StorageDriver interface {
	// 基础对象操作
	PutObject(ctx context.Context, key string, data io.Reader, size int64, opts *PutOptions) (*PutResult, error)
	GetObject(ctx context.Context, key string) (*GetObjectResult, error)
	DeleteObject(ctx context.Context, key string) error
	HeadObject(ctx context.Context, key string) (*ObjectInfo, error)

	// Multipart Upload（大文件分片上传）
	CreateMultipartUpload(ctx context.Context, key string, opts *PutOptions) (*MultipartUpload, error)
	UploadPart(ctx context.Context, upload *MultipartUpload, partNumber int, data io.Reader, size int64) (*UploadedPart, error)
	CompleteMultipartUpload(ctx context.Context, upload *MultipartUpload, parts []*UploadedPart) (*PutResult, error)
	AbortMultipartUpload(ctx context.Context, upload *MultipartUpload) error
	ListParts(ctx context.Context, upload *MultipartUpload) ([]*UploadedPart, error)
}
