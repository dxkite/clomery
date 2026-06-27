package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Config S3 配置
type S3Config struct {
	Provider        string // 可选：aws, minio, aliyun, tencent（仅用于日志）
	Bucket          string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	Endpoint        string // 可选，用于 MinIO 等自建服务
	UsePathStyle    bool   // 是否使用路径风格（MinIO 通常为 true）
	BaseURL         string // 基础 URL
}

// s3Driver S3 兼容驱动（支持 AWS S3、MinIO、OSS、COS 等）
type s3Driver struct {
	client  *s3.Client
	bucket  string
	baseURL string
}

// NewS3Driver 创建 S3 驱动
func NewS3Driver(cfg *S3Config) (StorageDriver, error) {
	if cfg == nil {
		return nil, fmt.Errorf("S3 配置不能为空")
	}
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("S3 Bucket 不能为空")
	}

	// 构建 AWS 配置
	awsCfg := aws.Config{
		Region: cfg.Region,
		Credentials: credentials.NewStaticCredentialsProvider(
			cfg.AccessKeyID,
			cfg.SecretAccessKey,
			"",
		),
	}

	// 配置选项
	opts := []func(*s3.Options){
		func(o *s3.Options) {
			o.UsePathStyle = cfg.UsePathStyle
		},
	}

	// 如果指定了 endpoint，使用自定义 endpoint（用于 MinIO 等）
	if cfg.Endpoint != "" {
		opts = append(opts, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		})
	}

	// 创建 S3 客户端
	client := s3.NewFromConfig(awsCfg, opts...)

	return &s3Driver{
		client:  client,
		bucket:  cfg.Bucket,
		baseURL: cfg.BaseURL,
	}, nil
}

// PutObject 上传对象
func (d *s3Driver) PutObject(ctx context.Context, key string, data io.Reader, size int64, opts *PutOptions) (*PutResult, error) {
	input := &s3.PutObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(key),
		Body:   data,
	}

	// 设置 ContentLength，避免 SDK 将不可寻址的流全量缓冲到内存
	if size > 0 {
		input.ContentLength = aws.Int64(size)
	}

	if opts != nil {
		if opts.ContentType != "" {
			input.ContentType = aws.String(opts.ContentType)
		}
		if len(opts.Metadata) > 0 {
			input.Metadata = opts.Metadata
		}
	}

	output, err := d.client.PutObject(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("上传对象失败: %w", err)
	}

	etag := ""
	if output.ETag != nil {
		etag = *output.ETag
	}

	return &PutResult{
		Key:  key,
		ETag: etag,
		URI:  fmt.Sprintf("s3://%s/%s", d.bucket, key),
		URL:  fmt.Sprintf("%s/%s", d.baseURL, key),
	}, nil
}

// GetObject 获取对象
func (d *s3Driver) GetObject(ctx context.Context, key string) (*GetObjectResult, error) {
	output, err := d.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("获取对象失败: %w", err)
	}

	// 提取 SHA256（如果可用）
	sha256Hash := ""
	if output.ChecksumSHA256 != nil {
		sha256Hash = *output.ChecksumSHA256
	}

	// 提取 ContentType
	contentType := ""
	if output.ContentType != nil {
		contentType = *output.ContentType
	}

	// 提取 ContentLength
	contentLength := int64(0)
	if output.ContentLength != nil {
		contentLength = *output.ContentLength
	}

	return &GetObjectResult{
		SHA256:        sha256Hash,
		ContentType:   contentType,
		Body:          output.Body,
		ContentLength: contentLength,
	}, nil
}

// DeleteObject 删除对象
func (d *s3Driver) DeleteObject(ctx context.Context, key string) error {
	_, err := d.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("删除对象失败: %w", err)
	}
	return nil
}

// HeadObject 获取对象信息
func (d *s3Driver) HeadObject(ctx context.Context, key string) (*ObjectInfo, error) {
	output, err := d.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("获取对象信息失败: %w", err)
	}

	info := &ObjectInfo{
		Key:  key,
		Size: aws.ToInt64(output.ContentLength),
	}

	if output.ETag != nil {
		info.ETag = *output.ETag
	}
	if output.LastModified != nil {
		info.LastModified = *output.LastModified
	}
	if output.ContentType != nil {
		info.ContentType = *output.ContentType
	}

	return info, nil
}

// CreateMultipartUpload 创建 Multipart Upload
func (d *s3Driver) CreateMultipartUpload(ctx context.Context, key string, opts *PutOptions) (*MultipartUpload, error) {
	input := &s3.CreateMultipartUploadInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(key),
	}

	if opts != nil {
		if opts.ContentType != "" {
			input.ContentType = aws.String(opts.ContentType)
		}
		if len(opts.Metadata) > 0 {
			input.Metadata = opts.Metadata
		}
	}

	output, err := d.client.CreateMultipartUpload(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("创建 Multipart Upload 失败: %w", err)
	}

	return &MultipartUpload{
		UploadID: aws.ToString(output.UploadId),
		Key:      key,
	}, nil
}

// UploadPart 上传分片
func (d *s3Driver) UploadPart(ctx context.Context, upload *MultipartUpload, partNumber int, data io.Reader, size int64) (*UploadedPart, error) {
	if partNumber < 1 {
		return nil, ErrInvalidPartNumber
	}

	output, err := d.client.UploadPart(ctx, &s3.UploadPartInput{
		Bucket:     aws.String(d.bucket),
		Key:        aws.String(upload.Key),
		UploadId:   aws.String(upload.UploadID),
		PartNumber: aws.Int32(int32(partNumber)),
		Body:       data,
	})
	if err != nil {
		return nil, fmt.Errorf("上传分片 %d 失败: %w", partNumber, err)
	}

	return &UploadedPart{
		PartNumber: partNumber,
		ETag:       aws.ToString(output.ETag),
		Size:       size,
	}, nil
}

// CompleteMultipartUpload 完成 Multipart Upload
func (d *s3Driver) CompleteMultipartUpload(ctx context.Context, upload *MultipartUpload, parts []*UploadedPart) (*PutResult, error) {
	if len(parts) == 0 {
		return nil, ErrPartsMismatch
	}

	// 构建 CompletedParts
	completedParts := make([]types.CompletedPart, len(parts))
	for i, part := range parts {
		completedParts[i] = types.CompletedPart{
			PartNumber: aws.Int32(int32(part.PartNumber)),
			ETag:       aws.String(part.ETag),
		}
	}

	output, err := d.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(d.bucket),
		Key:      aws.String(upload.Key),
		UploadId: aws.String(upload.UploadID),
		MultipartUpload: &types.CompletedMultipartUpload{
			Parts: completedParts,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("完成 Multipart Upload 失败: %w", err)
	}

	return &PutResult{
		Key:  upload.Key,
		ETag: aws.ToString(output.ETag),
		URI:  fmt.Sprintf("s3://%s/%s", d.bucket, upload.Key),
		URL:  fmt.Sprintf("%s/%s", d.baseURL, upload.Key),
	}, nil
}

// AbortMultipartUpload 取消 Multipart Upload
func (d *s3Driver) AbortMultipartUpload(ctx context.Context, upload *MultipartUpload) error {
	_, err := d.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
		Bucket:   aws.String(d.bucket),
		Key:      aws.String(upload.Key),
		UploadId: aws.String(upload.UploadID),
	})
	if err != nil {
		return fmt.Errorf("取消 Multipart Upload 失败: %w", err)
	}
	return nil
}

// ListParts 列出已上传的分片
func (d *s3Driver) ListParts(ctx context.Context, upload *MultipartUpload) ([]*UploadedPart, error) {
	output, err := d.client.ListParts(ctx, &s3.ListPartsInput{
		Bucket:   aws.String(d.bucket),
		Key:      aws.String(upload.Key),
		UploadId: aws.String(upload.UploadID),
	})
	if err != nil {
		return nil, fmt.Errorf("列出分片失败: %w", err)
	}

	parts := make([]*UploadedPart, 0, len(output.Parts))
	for _, part := range output.Parts {
		parts = append(parts, &UploadedPart{
			PartNumber: int(aws.ToInt32(part.PartNumber)),
			ETag:       aws.ToString(part.ETag),
			Size:       aws.ToInt64(part.Size),
		})
	}

	return parts, nil
}
