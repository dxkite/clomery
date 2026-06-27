# 分片上传详细设计文档

本文档详细说明分片上传（Chunk Upload / Multipart Upload）的实现细节。

**主文档**: 请参考 [UPLOAD_MODULE.md](./UPLOAD_MODULE.md) 了解整体架构。

## 概述

分片上传用于处理大文件（≥ 5MB），将大文件分割成多个小片段逐个上传，最后在服务端合并。

## 核心优势

1. **断点续传**: 上传中断后可以继续上传未完成的分片
2. **并发上传**: 多个分片可以并发上传，提高速度
3. **秒传功能**: 相同 hash 的文件无需重复上传
4. **可靠性**: 单个分片失败不影响其他分片
5. **用户体验**: 可显示详细的上传进度

## 基于 S3 Multipart Upload

本实现完全基于 S3 Multipart Upload 协议：

```
Client                Service                 Storage Infra
  |                      |                          |
  |-- InitChunkUpload -->|                          |
  |                      |-- CreateMultipartUpload ->|
  |                      |<-- UploadID -------------|
  |<-- UploadID ---------|                          |
  |                      |                          |
  |-- UploadPart 1 ----->|                          |
  |                      |-- UploadPart ----------->|
  |                      |<-- ETag -----------------|
  |<-- Success ----------|                          |
  |                      |                          |
  |-- UploadPart 2 ----->|                          |
  |                      |-- UploadPart ----------->|
  |                      |<-- ETag -----------------|
  |<-- Success ----------|                          |
  |                      |                          |
  |-- UploadPart N ----->|                          |
  |                      |-- UploadPart ----------->|
  |                      |<-- ETag -----------------|
  |<-- Success ----------|                          |
  |                      |                          |
  |-- CompleteUpload --->|                          |
  |                      |-- CompleteMultipartUpload ->|
  |                      |<-- FileInfo -------------|
  |<-- FileInfo ---------|                          |
```

## 数据库设计

### chunk_upload_sessions (上传会话表)

```sql
CREATE TABLE chunk_upload_sessions (
    id VARCHAR(20) PRIMARY KEY,
    file_hash VARCHAR(64) NOT NULL UNIQUE,  -- SHA256，用于秒传
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100),
    chunk_size INT NOT NULL,                -- 分片大小
    total_chunks INT NOT NULL,              -- 总分片数
    status VARCHAR(20) NOT NULL,            -- pending, uploading, completed, failed
    upload_id VARCHAR(255),                 -- S3 Multipart UploadID
    driver VARCHAR(50),                     -- 存储驱动 (local, s3)
    user_id VARCHAR(20),
    expires_at DATETIME,                    -- 会话过期时间
    created_at DATETIME,
    updated_at DATETIME,
    INDEX idx_file_hash (file_hash),
    INDEX idx_user_id (user_id),
    INDEX idx_expires_at (expires_at)
);
```

### chunk_upload_parts (分片记录表)

```sql
CREATE TABLE chunk_upload_parts (
    id VARCHAR(20) PRIMARY KEY,
    session_id VARCHAR(20) NOT NULL,
    chunk_index INT NOT NULL,               -- 分片索引（从 0 开始）
    chunk_size INT NOT NULL,
    chunk_hash VARCHAR(64),                 -- 分片 SHA256（可选）
    etag VARCHAR(255),                      -- S3 Part ETag
    part_number INT,                        -- S3 Part Number（从 1 开始）
    created_at DATETIME,
    UNIQUE KEY uk_session_index (session_id, chunk_index),
    INDEX idx_session_id (session_id)
);
```

**关键字段说明**:

- `upload_id`: S3 Multipart Upload 的会话ID
- `etag`: S3 返回的分片 ETag，用于完成上传时验证
- `part_number`: S3 的分片编号（从 1 开始），与 chunk_index 区别是 +1
- `chunk_index`: 客户端的分片索引（从 0 开始）

## API 流程

### 1. 初始化上传

**请求**:
```http
POST /api/v1/uploads/chunks/init
Content-Type: application/json

{
  "file_hash": "abc123...",      // SHA256 hash
  "file_name": "large_file.zip",
  "file_size": 10485760,         // 字节
  "mime_type": "application/zip",
  "chunk_size": 1048576,         // 1MB
  "total_chunks": 10
}
```

**处理流程**:
1. 检查 `file_hash` 是否已存在（秒传检查）
2. 如果存在，直接返回文件信息
3. 如果不存在，调用 `Storage.CreateMultipartUpload` 创建会话
4. 保存会话信息到数据库，状态为 `pending`
5. 返回 `upload_id`

**响应（新上传）**:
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

**响应（秒传）**:
```json
{
  "code": "success",
  "data": {
    "uploaded": true,
    "file_info": {
      "id": "existing_id",
      "url": "http://..."
    }
  }
}
```

### 2. 上传分片

**请求**:
```http
POST /api/v1/uploads/chunks/:uploadId/parts
Content-Type: multipart/form-data

chunk: <二进制数据>
upload_id: GJE3a9vgBqA
chunk_index: 0
chunk_size: 1048576
chunk_hash: def456...     (可选)
```

**处理流程**:
1. 验证 `upload_id` 和会话状态
2. 检查分片是否已上传（断点续传支持）
3. 调用 `Storage.UploadPart(partNumber = chunk_index + 1)`
4. 保存分片信息（ETag, PartNumber）到数据库
5. 原子递增上传计数
6. 检查是否所有分片已上传，如果是则更新会话状态为 `completed`
7. 返回响应（不包含文件信息）

**响应（进行中）**:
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

**响应（所有分片已上传）**:
```json
{
  "code": "success",
  "data": {
    "chunk_index": 9,
    "uploaded": true,
    "uploaded_chunks": 10,
    "total_chunks": 10,
    "completed": true
  }
}
```

**注意**: 所有分片上传完成后，`completed` 为 `true`，但不再返回 `file_info`。客户端需要调用完成接口（见下文）进行合并。

### 3. 完成分片上传（合并）

**请求**:
```http
POST /api/v1/uploads/chunks/:uploadId/complete
```

**处理流程**:
1. 验证会话状态（必须是 `completed` 状态）
2. 使用 CAS 模式更新状态，防止并发重复合并
3. 获取所有分片信息
4. 调用 `Storage.CompleteMultipartUpload` 合并分片
5. 创建文件记录，更新会话状态为 `merged`
6. 清理分片记录
7. 返回文件信息

**响应**:
```json
{
  "code": "success",
  "data": {
    "upload_id": "GJE3a9vgBqA",
    "completed": true,
    "file_info": {
      "id": "GJE3a9vgBqA",
      "driver": "local",
      "name": "large_file.zip",
      "size": 10485760,
      "url": "http://localhost:8080/api/v1/uploads/ab/abc123...def"
    }
  }
}
```

### 4. 查询进度

**请求**:
```http
GET /api/v1/uploads/chunks/:uploadId/progress
```

**响应**:
```json
{
  "code": "success",
  "data": {
    "upload_id": "GJE3a9vgBqA",
    "status": "uploading",
    "total_chunks": 10,
    "uploaded_chunks": [0, 1, 2, 5, 7],
    "file_hash": "abc123...",
    "file_name": "large_file.zip",
    "file_size": 10485760
  }
}
```

### 5. 取消上传

**请求**:
```http
DELETE /api/v1/uploads/chunks/:uploadId
```

**处理流程**:
1. 调用 `Storage.AbortMultipartUpload` 清理存储
2. 删除会话和分片记录
3. 返回成功

## Storage Infra 接口

### CreateMultipartUpload

```go
func (d *LocalS3Driver) CreateMultipartUpload(
    ctx context.Context,
    key string,
    opts *PutOptions,
) (*MultipartUpload, error)
```

**功能**: 创建 Multipart Upload 会话

**LocalS3Driver 实现**:
- 生成唯一的 UploadID (UUID)
- 创建临时目录 `multipart/{uploadID}/`
- 创建元数据文件 `metadata.json`

**S3Driver 实现**:
- 直接调用 S3 API `CreateMultipartUpload`
- 返回 S3 生成的 UploadID

### UploadPart

```go
func (d *LocalS3Driver) UploadPart(
    ctx context.Context,
    upload *MultipartUpload,
    partNumber int,
    data io.Reader,
    size int64,
) (*UploadedPart, error)
```

**功能**: 上传单个分片

**LocalS3Driver 实现**:
- 保存分片到 `multipart/{uploadID}/{partNumber}`
- 计算分片的 ETag (MD5)
- 更新 `metadata.json`

**S3Driver 实现**:
- 调用 S3 API `UploadPart`
- 返回 S3 生成的 ETag

### CompleteMultipartUpload

```go
func (d *LocalS3Driver) CompleteMultipartUpload(
    ctx context.Context,
    upload *MultipartUpload,
    parts []*UploadedPart,
) (*PutResult, error)
```

**功能**: 完成上传，合并所有分片

**LocalS3Driver 实现**:
1. 验证所有分片的 ETag
2. 按 PartNumber 顺序读取分片
3. 合并到最终位置 `objects/{hash[0:2]}/{hash}`
4. 计算最终文件的 ETag
5. 初始化引用计数
6. 清理临时目录

**S3Driver 实现**:
- 调用 S3 API `CompleteMultipartUpload`
- S3 自动合并分片

### AbortMultipartUpload

```go
func (d *LocalS3Driver) AbortMultipartUpload(
    ctx context.Context,
    upload *MultipartUpload,
) error
```

**功能**: 取消上传，清理资源

**LocalS3Driver 实现**:
- 删除临时目录 `multipart/{uploadID}/`

**S3Driver 实现**:
- 调用 S3 API `AbortMultipartUpload`

## 手动合并机制

**重要变更**: 从当前版本开始，分片上传采用手动合并机制。

### 工作流程

1. **上传分片**: 客户端逐个或并发上传所有分片
2. **检测完成**: 当最后一个分片上传成功时，服务端返回 `completed: true`
3. **手动合并**: 客户端检测到 `completed: true` 后，主动调用完成接口进行合并
4. **获取结果**: 合并成功后返回文件信息

### 状态流转

```
uploading -> completed -> merged
                ↑           |
                |-- 失败 ---|
```

- `uploading`: 分片上传中
- `completed`: 所有分片已上传，等待合并
- `merged`: 已完成合并

### 客户端实现示例

```javascript
// 上传所有分片
for (let i = 0; i < totalChunks; i++) {
    const resp = await uploadChunk(uploadId, i, chunkData);
    
    // 检测是否所有分片已上传
    if (resp.completed) {
        console.log('所有分片已上传，开始合并...');
        
        // 调用合并接口
        const completeResp = await fetch(
            `/api/v1/uploads/chunks/${uploadId}/complete`,
            { method: 'POST' }
        );
        
        const result = await completeResp.json();
        console.log('文件上传完成:', result.file_info);
        break;
    }
}
```

### 优点

- **更灵活**: 客户端可以自主决定何时合并
- **更可控**: 支持批量上传后统一合并
- **更安全**: 避免并发上传时的竞态条件
- **易调试**: 合并逻辑独立，便于排查问题

### 注意事项

1. **并发合并**: 使用 CAS 机制防止并发重复合并，只有第一个请求会执行合并
2. **幂等性**: 可以重复调用合并接口，已合并的会话直接返回文件信息
3. **失败重试**: 合并失败后状态回滚到 `completed`，可以重新调用合并接口
4. **会话过期**: 未及时合并的会话会被定时任务清理

## 断点续传

**实现原理**:

1. 客户端查询上传进度，获取已上传的分片列表
2. 只上传缺失的分片
3. 服务端检测到重复上传时直接返回成功

**查询进度并继续上传**:
```javascript
const progress = await fetch(`/api/v1/uploads/chunks/${uploadId}/progress`);
const data = await progress.json();
const uploadedChunks = data.data.uploaded_chunks; // [0, 1, 2, 5]

// 只上传未完成的分片
for (let i = 0; i < totalChunks; i++) {
    if (!uploadedChunks.includes(i)) {
        await uploadChunk(uploadId, i, chunkData);
    }
}

// 检查是否所有分片已上传
if (data.data.status === 'completed') {
    // 调用合并接口
    await fetch(`/api/v1/uploads/chunks/${uploadId}/complete`, {
        method: 'POST'
    });
}
```

## 秒传实现

**原理**: 基于文件 SHA256 hash 判断文件是否已存在

**流程**:
1. 客户端计算文件 hash
2. 调用初始化接口时传入 `file_hash`
3. 服务端查询是否存在相同 hash 的文件
4. 如果存在，直接创建新的文件记录指向同一物理文件
5. 返回 `uploaded: true` 和文件信息

**LocalS3Driver 的实现**:
- 多个文件记录可以指向同一个物理文件
- 通过引用计数管理物理文件的生命周期

## 会话过期清理

**定时任务**:
```go
func (s *chunkUploadService) CleanupExpiredSessions(ctx context.Context) error {
    expiredSessions, err := s.chunkRepo.ListExpiredSessions(ctx)
    if err != nil {
        return err
    }
    
    for _, session := range expiredSessions {
        // 清理存储
        upload := &storage.MultipartUpload{
            UploadID: session.UploadID,
            Key:      session.FileHash,
        }
        _ = s.driver.AbortMultipartUpload(ctx, upload)
        
        // 删除数据库记录
        _ = s.chunkRepo.DeleteSession(ctx, session.ID)
    }
    
    return nil
}
```

**建议**:
- 每小时执行一次清理
- 默认过期时间 24 小时
- 可配置过期时间 `chunk_expire_hours`

## 错误处理

### 常见错误场景

1. **会话不存在**
   - 原因：UploadID 错误或已过期
   - 处理：提示用户重新初始化

2. **分片索引无效**
   - 原因：chunk_index 超出范围
   - 处理：客户端校验分片索引

3. **文件 hash 不匹配**
   - 原因：合并后文件 hash 与预期不符
   - 处理：删除文件，提示重新上传

4. **存储空间不足**
   - 原因：磁盘空间不足
   - 处理：返回 507 错误，提示管理员

5. **网络中断**
   - 原因：上传过程中网络断开
   - 处理：客户端重试，利用断点续传

## 性能优化

### 并发上传

**客户端实现**:
```javascript
const MAX_CONCURRENT = 3; // 最多3个并发

async function uploadAllChunks(chunks, uploadId) {
    const queue = [...chunks];
    const workers = [];
    
    for (let i = 0; i < MAX_CONCURRENT; i++) {
        workers.push(uploadWorker(queue, uploadId));
    }
    
    await Promise.all(workers);
}

async function uploadWorker(queue, uploadId) {
    while (queue.length > 0) {
        const chunkIndex = queue.shift();
        await uploadChunk(chunkIndex, uploadId);
    }
}
```

### 分片大小选择

| 文件大小 | 推荐分片大小 | 分片数量 |
|---------|------------|---------|
| 5-50MB | 1MB | 5-50 |
| 50-500MB | 5MB | 10-100 |
| 500MB-5GB | 10MB | 50-500 |
| > 5GB | 20MB | > 250 |

**注意**: S3 最多支持 10,000 个分片

### LocalS3Driver 优化

1. **引用计数**: 避免重复存储相同文件
2. **分片缓冲**: 使用 `io.Copy` 流式合并，避免内存占用
3. **并发安全**: 使用 `sync.RWMutex` 保护引用计数操作

## 最佳实践

### 客户端

1. **计算文件 hash**: 支持秒传和完整性校验
2. **显示进度**: 实时显示上传进度百分比
3. **错误重试**: 单个分片失败时重试 3 次
4. **并发控制**: 限制并发数避免占用过多连接
5. **断点续传**: 利用进度查询实现断点续传
6. **主动合并**: 所有分片上传完成后调用合并接口

### 服务端

1. **会话过期**: 定时清理过期会话释放资源
2. **限流**: 限制单个用户的并发上传数
3. **监控**: 监控上传成功率、平均速度
4. **日志**: 记录关键步骤便于排查问题

## 测试

### 测试脚本

```bash
# 使用测试脚本测试分片上传
./test_s3_driver.sh
```

### 测试场景

1. ✅ 正常流程：初始化 → 上传分片 → 手动合并
2. ✅ 断点续传：中断后继续上传
3. ✅ 秒传：相同 hash 的文件
4. ✅ 并发上传：多个分片并发
5. ✅ 并发合并：多个请求同时调用合并接口
6. ✅ 错误处理：无效索引、会话过期
7. ✅ 取消上传：中途取消并清理资源

## 监控指标

建议监控以下指标：

- 上传成功率
- 平均上传速度
- 分片平均大小
- 秒传命中率
- 活跃会话数
- 过期会话清理数量
- 存储空间使用率

## 参考资料

- [AWS S3 Multipart Upload](https://docs.aws.amazon.com/AmazonS3/latest/userguide/mpuoverview.html)
- [主文档](./UPLOAD_MODULE.md)
- [测试文档](./S3_DRIVER_TEST.md)
- [Storage Infra](../internal/infra/storage/README.md)
