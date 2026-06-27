# Storage - 对象存储基础设施

本目录包含对象存储相关的基础设施代码，提供统一的 S3 兼容存储接口。

## 概述

`storage` 包提供了基于 S3 协议的对象存储抽象，支持多种存储后端：
- **本地文件系统**：开发环境使用，模拟 S3 行为
- **AWS S3**：生产环境使用 AWS S3
- **MinIO**：自建对象存储服务
- **阿里云 OSS**：阿里云对象存储
- **腾讯云 COS**：腾讯云对象存储

## 文件结构

```
internal/infra/storage/
├── storage.go        # StorageDriver 接口定义
├── types.go          # 通用数据类型
├── errors.go         # 错误定义
├── local.go          # 本地文件系统实现
└── s3.go             # S3 兼容实现（AWS/MinIO/OSS/COS）
```

## 接口定义

### StorageDriver

```go
type StorageDriver interface {
    // 基础对象操作
    PutObject(ctx context.Context, key string, data io.Reader, size int64, opts *PutOptions) (*PutResult, error)
    GetObject(ctx context.Context, key string) (io.ReadCloser, error)
    DeleteObject(ctx context.Context, key string) error
    HeadObject(ctx context.Context, key string) (*ObjectInfo, error)
    
    // Multipart Upload（大文件分片上传）
    CreateMultipartUpload(ctx context.Context, key string, opts *PutOptions) (*MultipartUpload, error)
    UploadPart(ctx context.Context, upload *MultipartUpload, partNumber int, data io.Reader, size int64) (*UploadedPart, error)
    CompleteMultipartUpload(ctx context.Context, upload *MultipartUpload, parts []*UploadedPart) (*PutResult, error)
    AbortMultipartUpload(ctx context.Context, upload *MultipartUpload) error
    ListParts(ctx context.Context, upload *MultipartUpload) ([]*UploadedPart, error)
}
```

## 实现

### 1. 本地文件系统实现 (LocalS3Driver)

**特点**：
- 在本地文件系统上模拟 S3 行为
- 支持文件去重（基于 hash）
- 支持引用计数（优化存储空间）
- 支持 Multipart Upload 流程

**目录结构**：
```
upload/
├── objects/           # 最终对象存储（按 hash 前2位分组）
│   ├── ab/
│   │   └── abc123...def
│   └── cd/
│       └── cde456...xyz
├── multipart/         # 分片上传临时目录
│   └── {uploadID}/
│       ├── 1          # 分片 1
│       ├── 2          # 分片 2
│       └── metadata.json
└── refs/              # 引用计数（优化存储）
    ├── ab/
    │   └── abc123...def.count
    └── cd/
        └── cde456...xyz.count
```

**使用**：
```go
driver, err := storage.NewLocalS3Driver("./upload", "http://localhost:8080/api/v1/uploads")
if err != nil {
    return err
}
```

### 2. S3 兼容实现 (S3Driver)

**特点**：
- 使用 AWS SDK v2
- 统一支持所有 S3 兼容服务
- 通过配置 endpoint 和 use_path_style 区分不同服务

**使用**：

```go
// AWS S3
cfg := &storage.S3Config{
    Provider:        "aws",
    Bucket:          "my-bucket",
    Region:          "us-east-1",
    AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
    SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
}

// MinIO
cfg := &storage.S3Config{
    Provider:        "minio",
    Bucket:          "my-bucket",
    Region:          "us-east-1",
    AccessKeyID:     "minioadmin",
    SecretAccessKey: "minioadmin",
    Endpoint:        "http://localhost:9000",
    UsePathStyle:    true,
}

// 阿里云 OSS
cfg := &storage.S3Config{
    Provider:        "aliyun",
    Bucket:          "my-bucket",
    Region:          "oss-cn-hangzhou",
    AccessKeyID:     "your-access-key",
    SecretAccessKey: "your-secret-key",
    Endpoint:        "https://oss-cn-hangzhou.aliyuncs.com",
}

driver, err := storage.NewS3Driver(cfg)
```

## 配置

在 `config/config.yaml` 中配置：

```yaml
upload:
  driver: local  # local, s3
  path: ./upload
  base_url: http://localhost:8080/api/v1/uploads
  
  # S3 配置（当 driver 为 s3 时需要）
  s3:
    provider: aws         # aws, minio, aliyun, tencent
    bucket: my-bucket
    region: us-east-1
    access_key_id: ${AWS_ACCESS_KEY_ID}
    secret_access_key: ${AWS_SECRET_ACCESS_KEY}
    endpoint: ""          # 可选，MinIO/OSS/COS 需要
    use_path_style: false # MinIO 通常为 true
```

## 使用示例

### 单文件上传

```go
// PutObject
result, err := driver.PutObject(ctx, "path/to/file.txt", file, fileSize, &storage.PutOptions{
    ContentType: "text/plain",
    Metadata: map[string]string{
        "user_id": "123",
    },
})
if err != nil {
    return err
}

fmt.Println("File uploaded:", result.URL)
```

### 获取文件

```go
// GetObject
reader, err := driver.GetObject(ctx, "path/to/file.txt")
if err != nil {
    return err
}
defer reader.Close()

// 读取内容
data, _ := io.ReadAll(reader)
```

### 删除文件

```go
// DeleteObject
err := driver.DeleteObject(ctx, "path/to/file.txt")
```

### 分片上传

```go
// 1. 初始化 Multipart Upload
upload, err := driver.CreateMultipartUpload(ctx, "path/to/large-file.bin", &storage.PutOptions{
    ContentType: "application/octet-stream",
})

// 2. 上传每个分片
var parts []*storage.UploadedPart
for i := 0; i < totalParts; i++ {
    part, err := driver.UploadPart(ctx, upload, i+1, chunkData, chunkSize)
    if err != nil {
        driver.AbortMultipartUpload(ctx, upload)
        return err
    }
    parts = append(parts, part)
}

// 3. 完成上传
result, err := driver.CompleteMultipartUpload(ctx, upload, parts)
if err != nil {
    return err
}

fmt.Println("Multipart upload completed:", result.URL)
```

## 设计原则

1. **协议标准化**：完全基于 S3 协议设计，易于理解和使用
2. **实现可替换**：通过统一接口，可以无缝切换存储后端
3. **职责单一**：只负责对象存储，不包含业务逻辑
4. **通用性**：可被任何需要文件存储的模块使用
5. **优化策略**：LocalS3Driver 的引用计数等优化是存储层的实现细节

## 与其他 Infra 组件对比

| 组件 | 职责 | 实现 |
|------|------|------|
| **Persistence** | 数据库访问 | MySQL, PostgreSQL, SQLite |
| **Cache** | 缓存服务 | Redis, Memcached, 本地内存 |
| **Storage** | 对象存储 | S3, MinIO, 本地文件系统 |
| **Client** | 外部 HTTP/gRPC | 各种第三方 API |

## 测试

运行测试脚本：

```bash
# 快速测试
./quick_test_upload.sh

# 完整测试
./test_s3_driver.sh
```

详见 `docs/S3_DRIVER_TEST.md`

## 扩展

添加新的存储后端：

1. 实现 `StorageDriver` 接口
2. 在配置中添加新的 driver 类型
3. 在 `upload/service/driver_provider.go` 中添加创建逻辑

## 参考文档

- [AWS S3 API文档](https://docs.aws.amazon.com/s3/index.html)
- [MinIO 文档](https://min.io/docs/)
- [测试指南](../../../docs/S3_DRIVER_TEST.md)
