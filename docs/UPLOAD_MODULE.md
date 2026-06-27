# Upload 模块文档

## 概述

Upload 模块提供文件上传功能，支持单文件上传和大文件分片上传。基于 S3 协议设计，通过 `internal/infra/storage` 提供统一的对象存储抽象。

## 架构设计

### 分层结构

```
┌─────────────────────────────────────────┐
│         API Handler Layer               │  api/upload/v1/
│  (HTTP 请求处理、参数校验、响应封装)        │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│         Service Layer                   │  internal/modules/upload/service/
│  (业务逻辑、文件处理、事务管理)              │
└──────┬───────────────────┬──────────────┘
       │                   │
       │                   │
┌──────▼──────────┐   ┌────▼─────────────┐
│   Repository    │   │  Storage Infra   │
│   (数据库操作)    │   │  (对象存储)       │
└─────────────────┘   └──────────────────┘
   internal/modules/      internal/infra/
   upload/repository/     storage/
```

### 核心组件

1. **API Layer** (`api/upload/v1/`)
   - `upload_handler.go`: 单文件上传 Handler
   - `chunk_handler.go`: 分片上传 Handler
   - `upload_service.go`: Service 接口定义

2. **Service Layer** (`internal/modules/upload/service/`)
   - `upload_service.go`: 单文件上传业务逻辑
   - `chunk_service.go`: 分片上传业务逻辑
   - `driver_provider.go`: Storage Driver 创建工厂

3. **Repository Layer** (`internal/modules/upload/repository/`)
   - `upload_repository.go`: 文件记录 CRUD
   - `chunk_repository.go`: 分片记录 CRUD

4. **Model Layer** (`internal/modules/upload/model/`)
   - `upload.go`: 文件上传记录
   - `chunk_session.go`: 分片上传会话
   - `chunk_part.go`: 分片记录

5. **Storage Infra** (`internal/infra/storage/`)
   - `storage.go`: StorageDriver 接口定义
   - `local.go`: 本地文件系统实现
   - `s3.go`: S3 兼容实现

## 功能特性

### 1. 单文件上传

**适用场景**: 小文件（< 5MB）

**流程**:
```
Client → Handler → Service → Storage.PutObject → Repository.Create
```

**特点**:
- 一次性上传完成
- 自动计算文件 hash（SHA256）
- 基于 hash 的文件去重
- 自动生成访问 URL

### 2. 分片上传（Multipart Upload）

**适用场景**: 大文件（≥ 5MB）

**流程**:
```
1. InitChunkUpload → Storage.CreateMultipartUpload → 返回 UploadID
2. UploadChunkPart → Storage.UploadPart → 保存分片信息
3. (重复步骤2，上传所有分片)
4. 最后一个分片上传后 → Storage.CompleteMultipartUpload → 自动合并
```

**特点**:
- 支持断点续传
- 支持并发上传分片
- 自动文件完整性校验
- 秒传功能（相同 hash 的文件）
- 最后一个分片自动触发合并

### 3. 存储抽象（Storage Infra）

**设计理念**:
- Storage 是通用的基础设施，不包含业务逻辑
- 基于 S3 协议设计，易于切换存储后端
- LocalStorage 的优化（引用计数、去重）是存储层的实现细节

**支持的存储后端**:
- **本地文件系统** (LocalS3Driver)：开发环境、小规模部署
- **AWS S3**: 生产环境、云部署
- **MinIO**: 自建对象存储
- **阿里云 OSS**: 阿里云部署
- **腾讯云 COS**: 腾讯云部署

## API 接口

### 单文件上传

```http
POST /api/v1/uploads
Content-Type: multipart/form-data

file: <文件>
```

**响应**:
```json
{
  "code": "success",
  "data": {
    "id": "GJE3a8XUbOg",
    "driver": "local",
    "name": "example.jpg",
    "mime_type": "image/jpeg",
    "size": 102400,
    "url": "http://localhost:8080/api/v1/uploads/ab/abc123...def"
  }
}
```

### 获取文件

```http
GET /api/v1/uploads/:id
```

### 删除文件

```http
DELETE /api/v1/uploads/:id
```

### 初始化分片上传

```http
POST /api/v1/uploads/chunks/init
Content-Type: application/json

{
  "file_hash": "abc123...",
  "file_name": "large_file.zip",
  "file_size": 10485760,
  "mime_type": "application/zip",
  "chunk_size": 1048576,
  "total_chunks": 10
}
```

**响应**:
```json
{
  "code": "success",
  "data": {
    "uploaded": false,
    "upload_id": "GJE3a9vgBqA",
    "uploaded_chunks": []
  }
}
```

**秒传响应** (文件已存在):
```json
{
  "code": "success",
  "data": {
    "uploaded": true,
    "file_info": {
      "id": "existing_file_id",
      "url": "..."
    }
  }
}
```

### 上传分片

```http
POST /api/v1/uploads/chunks/:uploadId/parts
Content-Type: multipart/form-data

chunk: <分片数据>
upload_id: <UploadID>
chunk_index: 0
chunk_size: 1048576
```

**响应**:
```json
{
  "code": "success",
  "data": {
    "chunk_index": 0,
    "uploaded": true,
    "uploaded_chunks": 1,
    "total_chunks": 10,
    "completed": false
  }
}
```

**最后一个分片响应**:
```json
{
  "code": "success",
  "data": {
    "chunk_index": 9,
    "uploaded": true,
    "uploaded_chunks": 10,
    "total_chunks": 10,
    "completed": true,
    "file_info": {
      "id": "GJE3a9vgBqA",
      "url": "http://localhost:8080/api/v1/uploads/ab/abc123...def"
    }
  }
}
```

### 查询上传进度

```http
GET /api/v1/uploads/chunks/:uploadId/progress
```

### 取消上传

```http
DELETE /api/v1/uploads/chunks/:uploadId
```

## 配置

### 配置文件 (config/config.yaml)

```yaml
upload:
  # 存储驱动: local, s3
  driver: local
  
  # 本地存储配置
  path: ./upload
  base_url: http://localhost:8080/api/v1/uploads
  
  # 文件大小限制
  limit_size: 5242880        # 5MB，超过此大小需要使用分片上传
  chunk_max_size: 10485760   # 10MB，单个分片最大大小
  chunk_expire_hours: 24     # 分片会话过期时间（小时）
  
  # S3 配置（当 driver 为 s3 时需要）
  s3:
    provider: aws              # aws, minio, aliyun, tencent
    bucket: my-bucket
    region: us-east-1
    access_key_id: ${AWS_ACCESS_KEY_ID}
    secret_access_key: ${AWS_SECRET_ACCESS_KEY}
    endpoint: ""               # 可选，MinIO/OSS/COS 需要指定
    use_path_style: false      # MinIO 通常为 true
```

### 环境变量

```bash
# AWS S3 认证（推荐使用环境变量）
export AWS_ACCESS_KEY_ID=your_access_key
export AWS_SECRET_ACCESS_KEY=your_secret_key
```

## 数据库结构

### uploads 表

```sql
CREATE TABLE uploads (
    id VARCHAR(20) PRIMARY KEY,
    driver VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(100),
    path VARCHAR(500) NOT NULL,
    size BIGINT NOT NULL,
    hash VARCHAR(64),
    user_id VARCHAR(20),
    created_at DATETIME,
    updated_at DATETIME
);
```

### chunk_upload_sessions 表

```sql
CREATE TABLE chunk_upload_sessions (
    id VARCHAR(20) PRIMARY KEY,
    file_hash VARCHAR(64) NOT NULL UNIQUE,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100),
    chunk_size INT NOT NULL,
    total_chunks INT NOT NULL,
    status VARCHAR(20) NOT NULL,
    upload_id VARCHAR(255),      -- S3 Multipart UploadID
    driver VARCHAR(50),           -- 存储驱动类型
    user_id VARCHAR(20),
    expires_at DATETIME,
    created_at DATETIME,
    updated_at DATETIME
);
```

### chunk_upload_parts 表

```sql
CREATE TABLE chunk_upload_parts (
    id VARCHAR(20) PRIMARY KEY,
    session_id VARCHAR(20) NOT NULL,
    chunk_index INT NOT NULL,
    chunk_size INT NOT NULL,
    chunk_hash VARCHAR(64),
    etag VARCHAR(255),            -- S3 Part ETag
    part_number INT,              -- S3 Part Number（从 1 开始）
    created_at DATETIME,
    UNIQUE KEY uk_session_index (session_id, chunk_index)
);
```

## Storage Infra 详解

### 接口定义

```go
type StorageDriver interface {
    // 基础对象操作
    PutObject(ctx context.Context, key string, data io.Reader, size int64, opts *PutOptions) (*PutResult, error)
    GetObject(ctx context.Context, key string) (io.ReadCloser, error)
    DeleteObject(ctx context.Context, key string) error
    HeadObject(ctx context.Context, key string) (*ObjectInfo, error)
    
    // Multipart Upload
    CreateMultipartUpload(ctx context.Context, key string, opts *PutOptions) (*MultipartUpload, error)
    UploadPart(ctx context.Context, upload *MultipartUpload, partNumber int, data io.Reader, size int64) (*UploadedPart, error)
    CompleteMultipartUpload(ctx context.Context, upload *MultipartUpload, parts []*UploadedPart) (*PutResult, error)
    AbortMultipartUpload(ctx context.Context, upload *MultipartUpload) error
    ListParts(ctx context.Context, upload *MultipartUpload) ([]*UploadedPart, error)
}
```

### LocalS3Driver

**目录结构**:
```
upload/
├── objects/           # 最终对象存储
│   ├── ab/           # 按 hash 前2位分组
│   │   └── abc123...def
│   └── cd/
│       └── cde456...xyz
├── multipart/         # 分片上传临时目录
│   └── {uploadID}/
│       ├── 1         # 分片 1
│       ├── 2         # 分片 2
│       └── metadata.json
└── refs/              # 引用计数（存储优化）
    ├── ab/
    │   └── abc123...def.count
    └── cd/
        └── cde456...xyz.count
```

**特性**:
- 文件去重：相同 hash 的文件共享同一物理文件
- 引用计数：记录文件被引用的次数，引用为 0 时删除
- 分片管理：临时存储分片，完成后自动清理
- ETag 生成：每个对象和分片都有唯一的 ETag

### S3Driver

**特性**:
- 使用 AWS SDK v2
- 统一支持所有 S3 兼容服务
- 通过配置 endpoint 和 use_path_style 适配不同服务
- 直接映射到 S3 API

**配置示例**:

```go
// AWS S3
cfg := &storage.S3Config{
    Provider: "aws",
    Bucket: "my-bucket",
    Region: "us-east-1",
    AccessKeyID: "AKIAIOSFODNN7EXAMPLE",
    SecretAccessKey: "wJalr...",
}

// MinIO
cfg := &storage.S3Config{
    Provider: "minio",
    Bucket: "my-bucket",
    Region: "us-east-1",
    AccessKeyID: "minioadmin",
    SecretAccessKey: "minioadmin",
    Endpoint: "http://localhost:9000",
    UsePathStyle: true,
}
```

## 测试

### 快速测试

```bash
./quick_test_upload.sh
```

测试内容：
- 单文件上传（小文件）
- 文件下载和内容验证
- 分片上传（500KB，3个分片）

### 完整测试

```bash
./test_s3_driver.sh
```

测试内容：
- 单文件上传
- 文件下载
- 分片上传（2MB，5个分片）
- 文件删除
- 存储结构验证

详见 `docs/S3_DRIVER_TEST.md`

## 使用示例

### 客户端：单文件上传

```javascript
async function uploadFile(file) {
    const formData = new FormData();
    formData.append('file', file);
    
    const response = await fetch('/api/v1/uploads', {
        method: 'POST',
        body: formData
    });
    
    const result = await response.json();
    console.log('File uploaded:', result.data.url);
}
```

### 客户端：分片上传

```javascript
async function uploadLargeFile(file) {
    const fileHash = await calculateSHA256(file);
    const chunkSize = 1024 * 1024; // 1MB
    const totalChunks = Math.ceil(file.size / chunkSize);
    
    // 1. 初始化
    const initRes = await fetch('/api/v1/uploads/chunks/init', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            file_hash: fileHash,
            file_name: file.name,
            file_size: file.size,
            mime_type: file.type,
            chunk_size: chunkSize,
            total_chunks: totalChunks
        })
    });
    
    const initData = await initRes.json();
    
    // 秒传检查
    if (initData.data.uploaded) {
        console.log('File already exists:', initData.data.file_info.url);
        return;
    }
    
    const uploadId = initData.data.upload_id;
    
    // 2. 上传分片
    for (let i = 0; i < totalChunks; i++) {
        const start = i * chunkSize;
        const end = Math.min(start + chunkSize, file.size);
        const chunk = file.slice(start, end);
        
        const formData = new FormData();
        formData.append('chunk', chunk);
        formData.append('upload_id', uploadId);
        formData.append('chunk_index', i);
        formData.append('chunk_size', chunk.size);
        
        const partRes = await fetch(`/api/v1/uploads/chunks/${uploadId}/parts`, {
            method: 'POST',
            body: formData
        });
        
        const partData = await partRes.json();
        
        // 最后一个分片会自动完成
        if (partData.data.completed) {
            console.log('Upload completed:', partData.data.file_info.url);
            return;
        }
        
        console.log(`Uploaded chunk ${i + 1}/${totalChunks}`);
    }
}
```

## 性能优化

### 文件去重
- 基于 SHA256 hash 识别重复文件
- 多个记录可以指向同一个物理文件
- 减少存储空间占用

### 引用计数（LocalS3Driver）
- 每个物理文件维护引用计数
- 删除记录时引用计数 -1
- 引用计数为 0 时删除物理文件

### 分片并发上传
- 客户端可以并发上传多个分片
- 提高大文件上传速度
- 服务端无状态设计，易于水平扩展

### 断点续传
- 查询已上传的分片列表
- 只上传缺失的分片
- 减少重复传输

## 错误处理

### 常见错误

| 错误代码 | 说明 | 解决方案 |
|---------|------|---------|
| `FILE_SIZE_EXCEED` | 文件大小超过限制 | 使用分片上传 |
| `INVALID_FILE_HASH` | 文件 hash 不匹配 | 重新计算 hash |
| `CHUNK_INDEX_INVALID` | 分片索引无效 | 检查分片索引范围 |
| `UPLOAD_SESSION_EXPIRED` | 上传会话已过期 | 重新初始化上传 |
| `UPLOAD_SESSION_NOT_FOUND` | 上传会话不存在 | 检查 UploadID |
| `FILE_NOT_FOUND` | 文件不存在 | 检查文件 ID |

## 最佳实践

### 1. 文件大小选择

- **< 5MB**: 使用单文件上传
- **≥ 5MB**: 使用分片上传
- **分片大小**: 建议 1-5MB

### 2. Hash 计算

- 客户端计算文件 SHA256 hash
- 用于文件去重和秒传
- 大文件建议使用 Web Worker 计算

### 3. 错误重试

- 网络错误：重试上传失败的分片
- 会话过期：重新初始化上传
- 服务端错误：记录日志，通知用户

### 4. 用户体验

- 显示上传进度
- 支持取消上传
- 大文件使用分片上传并显示百分比

### 5. 安全考虑

- 文件类型校验（MIME type）
- 文件大小限制
- 用户认证和授权
- 敏感文件加密存储

## 扩展方向

### 1. 图片处理
- 缩略图生成
- 格式转换
- 水印添加

### 2. 视频处理
- 视频转码
- 截图生成
- HLS 切片

### 3. 访问控制
- 签名 URL（临时访问）
- 私有文件访问控制
- CDN 集成

### 4. 存储优化
- 冷热数据分层
- 过期文件自动清理
- 存储用量统计

## 参考资料

- [S3 API 文档](https://docs.aws.amazon.com/s3/)
- [MinIO 文档](https://min.io/docs/)
- [AWS SDK for Go v2](https://aws.github.io/aws-sdk-go-v2/)
- [测试文档](./S3_DRIVER_TEST.md)
- [Storage Infra README](../internal/infra/storage/README.md)
