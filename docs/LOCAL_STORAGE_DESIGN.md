# Local Storage 整体设计文档

## 1. 概述

`localS3Driver` 是一个在本地文件系统上模拟 AWS S3 协议行为的对象存储实现，专为开发环境设计。它完整实现了 `StorageDriver` 接口，支持基础对象操作和分片上传（Multipart Upload）功能。

### 1.1 核心特性

- **S3 协议兼容**：完全遵循 S3 API 设计规范
- **内容寻址存储**：基于 SHA256 哈希进行对象去重
- **引用计数管理**：自动管理对象生命周期，避免重复存储
- **分片上传支持**：完整实现 Multipart Upload 流程
- **线程安全**：通过读写锁保护关键操作
- **原子性保证**：使用临时文件和重命名保证写入原子性

## 2. 架构设计

### 2.1 核心组件

```
localS3Driver
├── root (string)              # 存储根目录路径
├── baseURL (string)           # 访问URL前缀
└── mu (sync.RWMutex)          # 并发保护锁
```

### 2.2 数据模型

#### 2.2.1 Key Metadata（键元数据）

存储用户可见的 key 到实际对象的映射关系。

```go
type keyMetadata struct {
    Key         string            // 用户指定的对象键名
    SHA256      string            // 指向的对象哈希
    ContentType string            // MIME类型
    Metadata    map[string]string // 自定义元数据
    CreatedAt   time.Time         // 创建时间
}
```

**特点：**
- 多个 key 可以指向同一个对象（通过 SHA256）
- 使用 MD5(key) 作为文件名，避免路径冲突

#### 2.2.2 Object Metadata（对象元数据）

存储实际对象的物理信息和引用计数。

```go
type objectMetadata struct {
    SHA256    string    // 对象内容的SHA256哈希
    Size      int64     // 对象大小（字节）
    RefCount  int       // 引用计数
    CreatedAt time.Time // 首次创建时间
}
```

**特点：**
- 使用 SHA256 作为对象唯一标识
- RefCount 为 0 时自动删除物理文件

#### 2.2.3 Multipart Metadata（分片上传元数据）

管理分片上传会话的状态信息。

```go
type multipartMetadata struct {
    UploadID  string            // 唯一的上传会话ID
    Key       string            // 目标对象键名
    CreatedAt time.Time         // 创建时间
    Parts     map[int]*partInfo // 已上传的分片信息
}

type partInfo struct {
    PartNumber int    // 分片编号（从1开始）
    ETag       string // 分片MD5哈希
    Size       int64  // 分片大小
}
```

## 3. 目录结构

```
{root}/
├── keys/                    # Key元数据目录
│   └── {md5(key)}.json     # 每个key的元数据文件
├── objects/                 # 对象存储目录（内容寻址）
│   └── {sha256[:2]}/       # 按哈希前2位分组
│       └── {sha256}.bin    # 实际对象文件
├── metadata/                # 对象元数据目录
│   └── {sha256[:2]}/       # 按哈希前2位分组
│       └── {sha256}.json   # 对象元数据（含引用计数）
└── multipart/               # 分片上传临时目录
    └── {uploadID}/          # 每个上传会话一个目录
        ├── metadata.json    # 会话元数据
        ├── 1                # 分片1
        ├── 2                # 分片2
        └── ...              # 更多分片
```

### 3.1 目录设计说明

#### Keys 目录
- **路径格式**: `keys/{md5(key)}.json`
- **作用**: 存储用户可见的 key 到对象的映射
- **优点**: 
  - 支持任意 key 命名（包含特殊字符）
  - 避免文件系统路径长度限制

#### Objects 目录
- **路径格式**: `objects/{sha256[:2]}/{sha256}.bin`
- **作用**: 存储实际的对象数据
- **优点**:
  - 按哈希前缀分组，避免单目录文件过多
  - 内容寻址，自动去重
  - 文件名即内容哈希，便于校验

#### Metadata 目录
- **路径格式**: `metadata/{sha256[:2]}/{sha256}.json`
- **作用**: 存储对象元数据和引用计数
- **优点**:
  - 与对象文件分离，便于快速查询
  - 引用计数管理，支持自动清理

#### Multipart 目录
- **路径格式**: `multipart/{uploadID}/`
- **作用**: 临时存储分片和会话信息
- **生命周期**: 完成或中止后自动清理

## 4. 核心功能实现

### 4.1 PutObject（单文件上传）

**流程图：**

```
[开始] 
  ↓
[读取数据并计算SHA256]
  ↓
[加锁]
  ↓
[检查对象是否存在] ──是──→ [跳过写入]
  │                          ↓
  否                    [增加引用计数]
  ↓                          ↓
[写入临时文件]          [保存Key元数据]
  ↓                          ↓
[重命名为最终文件]      [返回结果]
  ↓
[增加引用计数]
  ↓
[保存Key元数据]
  ↓
[解锁]
  ↓
[返回结果]
```

**关键点：**

1. **内容去重**：相同内容只存储一次
2. **原子性**：使用临时文件 + 重命名保证原子性
3. **事务性**：任何步骤失败都会回滚（删除临时文件、减少引用计数）
4. **并发安全**：整个过程持有互斥锁

**代码示例：**

```95:189:internal/infra/storage/local.go
// PutObject 上传对象
func (d *localS3Driver) PutObject(ctx context.Context, key string, data io.Reader, size int64, opts *PutOptions) (*PutResult, error) {
	// 读取数据并计算 SHA256
	dataBytes, err := io.ReadAll(data)
	if err != nil {
		return nil, err
	}

	// 计算 SHA256
	sha256Hasher := sha256.New()
	sha256Hasher.Write(dataBytes)
	sha256Hash := hex.EncodeToString(sha256Hasher.Sum(nil))

	// 构建对象路径
	objPath := d.getObjectPath(sha256Hash)
	objectsPath := fmt.Sprintf("objects/%s/%s.bin", sha256Hash[0:2], sha256Hash)

	// 加锁处理对象存储和引用计数
	d.mu.Lock()
	defer d.mu.Unlock()

	// 检查对象是否已存在
	objectAlreadyExists := d.objectExists(sha256Hash)

	// 如果对象不存在，保存对象文件
	if !objectAlreadyExists {
		// 确保目录存在
		if err := os.MkdirAll(filepath.Dir(objPath), 0755); err != nil {
			return nil, err
		}

		// 创建临时文件
		tmpPath := objPath + ".tmp"
		tmpFile, err := os.Create(tmpPath)
		if err != nil {
			return nil, err
		}

		// 写入数据
		_, err = tmpFile.Write(dataBytes)
		tmpFile.Close()
		if err != nil {
			os.Remove(tmpPath)
			return nil, err
		}

		// 重命名为最终文件
		if err := os.Rename(tmpPath, objPath); err != nil {
			os.Remove(tmpPath)
			return nil, err
		}
	}

	// 增加对象引用计数
	if err := d.increaseRefCount(sha256Hash, int64(len(dataBytes))); err != nil {
		// 如果是新创建的对象且引用计数更新失败，删除对象文件
		if !objectAlreadyExists {
			os.Remove(objPath)
		}
		return nil, err
	}

	// 准备 key 元数据
	contentType := ""
	metadata := make(map[string]string)
	if opts != nil {
		contentType = opts.ContentType
		if opts.Metadata != nil {
			metadata = opts.Metadata
		}
	}

	// 保存 key 元数据
	keyMeta := &keyMetadata{
		Key:         key,
		SHA256:      sha256Hash,
		ContentType: contentType,
		Metadata:    metadata,
		CreatedAt:   time.Now(),
	}

	if err := d.saveKeyMetadata(key, keyMeta); err != nil {
		// key 元数据保存失败，需要减少引用计数
		shouldDelete, _ := d.decreaseRefCount(sha256Hash)
		if shouldDelete && !objectAlreadyExists {
			os.Remove(objPath)
		}
		return nil, err
	}

	return &PutResult{
		Key:  key,
		ETag: sha256Hash,
		URI:  fmt.Sprintf("local://%s", objectsPath),
		URL:  fmt.Sprintf("%s/%s", d.baseURL, key),
	}, nil
}
```


### 4.2 GetObject（获取对象）

**流程：**

```
[开始]
  ↓
[加载Key元数据]
  ↓
[加载Object元数据] ──不存在──→ [返回NotFound错误]
  ↓
[打开对象文件]
  ↓
[返回ReadCloser]
```

**关键点：**
- 无需加锁（只读操作）
- 返回文件句柄，由调用者负责关闭
- 校验对象元数据存在性

### 4.3 DeleteObject（删除对象）

**流程：**

```
[开始]
  ↓
[加锁]
  ↓
[加载Key元数据]
  ↓
[删除Key元数据文件]
  ↓
[减少引用计数] ──RefCount>0──→ [保存更新的元数据]
  ↓                              ↓
RefCount=0                    [解锁]
  ↓                              ↓
[删除对象元数据]              [结束]
  ↓
[删除对象文件]
  ↓
[尝试删除空目录]
  ↓
[解锁]
  ↓
[结束]
```

**关键点：**
- 持有互斥锁保证原子性
- 引用计数为 0 时才删除物理文件
- 自动清理空目录
- 幂等操作（key不存在时返回成功）

### 4.4 Multipart Upload（分片上传）

#### 4.4.1 CreateMultipartUpload（创建会话）

```
[开始]
  ↓
[生成唯一UploadID]
  ↓
[创建临时目录]
  ↓
[初始化元数据]
  ↓
[保存元数据文件]
  ↓
[返回UploadID]
```

#### 4.4.2 UploadPart（上传分片）

```
[开始]
  ↓
[验证PartNumber ≥ 1]
  ↓
[加载会话元数据]
  ↓
[创建分片文件]
  ↓
[写入数据并计算MD5]
  ↓
[更新元数据]
  ↓
[返回ETag和Size]
```

**特点：**
- 每个分片独立存储
- 使用 MD5 作为 ETag
- 支持重复上传同一分片（覆盖）

#### 4.4.3 CompleteMultipartUpload（完成上传）

```
[开始]
  ↓
[创建临时合并文件]
  ↓
[按序读取分片并合并]
  │
  ├─→ [同时计算SHA256]
  └─→ [同时计算MD5]
  ↓
[加锁]
  ↓
[检查对象是否存在] ──是──→ [跳过移动文件]
  │                          ↓
  否                    [增加引用计数]
  ↓                          ↓
[移动到对象目录]        [保存Key元数据]
  ↓                          ↓
[增加引用计数]          [清理临时目录]
  ↓                          ↓
[保存Key元数据]          [解锁]
  ↓                          ↓
[清理临时目录]          [返回结果]
  ↓
[解锁]
  ↓
[返回结果]
```

**关键点：**
1. **完整性校验**：合并时计算完整文件的哈希
2. **去重支持**：合并后的文件也参与去重
3. **原子性**：先合并到临时文件，再移动
4. **清理机制**：完成后自动删除临时目录

#### 4.4.4 AbortMultipartUpload（中止上传）

```
[开始]
  ↓
[删除整个临时目录]
  ↓
[结束]
```

**特点：**
- 简单直接，删除所有临时数据
- 无需回滚操作

## 5. 引用计数机制

### 5.1 设计目标

- **空间优化**：相同内容只存储一份
- **安全删除**：只有无引用时才删除物理文件
- **自动管理**：用户无需关心底层细节

### 5.2 生命周期

```
对象首次创建 → RefCount = 1
     ↓
新Key引用 → RefCount++
     ↓
删除Key引用 → RefCount--
     ↓
RefCount = 0 → 删除物理文件和元数据
```

### 5.3 实现细节

#### increaseRefCount

```go
func (d *localS3Driver) increaseRefCount(sha256Hash string, size int64) error {
    meta, err := d.loadObjectMetadata(sha256Hash)
    if err != nil {
        return err
    }

    if meta == nil {
        // 首次创建
        meta = &objectMetadata{
            SHA256:    sha256Hash,
            Size:      size,
            RefCount:  1,
            CreatedAt: time.Now(),
        }
    } else {
        // 增加引用
        meta.RefCount++
    }

    return d.saveObjectMetadata(sha256Hash, meta)
}
```

#### decreaseRefCount

```go
func (d *localS3Driver) decreaseRefCount(sha256Hash string) (shouldDelete bool, err error) {
    meta, err := d.loadObjectMetadata(sha256Hash)
    if err != nil {
        return false, err
    }

    if meta == nil {
        // 已被删除
        return true, nil
    }

    meta.RefCount--

    if meta.RefCount <= 0 {
        // 删除元数据
        if err := d.deleteObjectMetadata(sha256Hash); err != nil {
            return false, err
        }
        return true, nil
    }

    // 保存更新
    if err := d.saveObjectMetadata(sha256Hash, meta); err != nil {
        return false, err
    }

    return false, nil
}
```

## 6. 并发安全

### 6.1 锁策略

```go
type localS3Driver struct {
    root    string
    mu      sync.RWMutex // 读写锁
    baseURL string
}
```

### 6.2 加锁规则

| 操作 | 锁类型 | 原因 |
|------|--------|------|
| PutObject | 互斥锁 | 修改引用计数和文件 |
| GetObject | 无锁 | 只读操作 |
| DeleteObject | 互斥锁 | 修改引用计数和文件 |
| HeadObject | 无锁 | 只读操作 |
| CreateMultipartUpload | 无锁 | 只创建临时目录 |
| UploadPart | 无锁 | 写入独立的分片文件 |
| CompleteMultipartUpload | 互斥锁 | 创建对象和引用计数 |
| AbortMultipartUpload | 无锁 | 删除临时目录 |

### 6.3 性能考虑

- **读操作无锁**：GetObject 和 HeadObject 无需加锁，支持高并发读
- **分片上传无锁**：UploadPart 不竞争全局锁，支持并发上传分片
- **最小锁粒度**：只在必要时加锁，减少锁竞争

## 7. 错误处理

### 7.1 错误定义

```go
var (
    ErrObjectNotFound    = errors.New("对象不存在")
    ErrUploadNotFound    = errors.New("上传会话不存在")
    ErrPartNotFound      = errors.New("分片不存在")
    ErrInvalidPartNumber = errors.New("无效的分片编号")
    ErrInvalidUploadID   = errors.New("无效的上传会话ID")
    ErrPartsMismatch     = errors.New("分片不匹配")
)
```

### 7.2 错误处理策略

1. **幂等性**：删除不存在的对象返回成功
2. **事务性**：失败时自动回滚（删除临时文件、减少引用计数）
3. **清晰语义**：使用明确的错误类型，便于上层处理

## 8. 存储空间优化

### 8.1 去重效果

**场景示例：**

```
用户A上传 file1.txt (内容: "Hello World", SHA256: abc123...)
用户B上传 file2.txt (内容: "Hello World", SHA256: abc123...)
```

**存储结果：**

```
keys/
  ├── {md5(file1.txt)}.json  → SHA256: abc123...
  └── {md5(file2.txt)}.json  → SHA256: abc123...

objects/ab/
  └── abc123...def.bin  (只存储一份)

metadata/ab/
  └── abc123...def.json  (RefCount: 2)
```

**空间节省：** 50%（两个引用，一份数据）

### 8.2 优化策略

1. **内容寻址**：基于 SHA256 的自动去重
2. **引用计数**：安全删除不再使用的对象
3. **分组存储**：按哈希前缀分组，避免单目录文件过多
4. **临时文件清理**：Multipart 会话完成或中止后自动清理

## 9. 使用示例

### 9.1 初始化驱动

```go
driver, err := storage.NewLocalS3Driver(
    "./upload",                                  // 存储根目录
    "http://localhost:8080/api/v1/uploads",     // 访问URL前缀
)
if err != nil {
    log.Fatal(err)
}
```

### 9.2 单文件上传

```go
file, _ := os.Open("document.pdf")
defer file.Close()

stat, _ := file.Stat()

result, err := driver.PutObject(ctx, "docs/document.pdf", file, stat.Size(), &storage.PutOptions{
    ContentType: "application/pdf",
    Metadata: map[string]string{
        "user_id": "12345",
        "category": "document",
    },
})

if err != nil {
    log.Fatal(err)
}

fmt.Printf("上传成功: %s\n", result.URL)
// 输出: http://localhost:8080/api/v1/uploads/docs/document.pdf
```

### 9.3 获取对象

```go
result, err := driver.GetObject(ctx, "docs/document.pdf")
if err != nil {
    log.Fatal(err)
}
defer result.Body.Close()

// 读取内容
data, _ := io.ReadAll(result.Body)
fmt.Printf("文件大小: %d bytes\n", len(data))
fmt.Printf("SHA256: %s\n", result.SHA256)
```

### 9.4 删除对象

```go
err := driver.DeleteObject(ctx, "docs/document.pdf")
if err != nil {
    log.Fatal(err)
}

fmt.Println("删除成功")
```

### 9.5 分片上传

```go
// 1. 创建上传会话
upload, err := driver.CreateMultipartUpload(ctx, "videos/large-video.mp4", &storage.PutOptions{
    ContentType: "video/mp4",
})

// 2. 上传分片
var parts []*storage.UploadedPart

for i := 0; i < 5; i++ {
    chunkData := getChunkData(i) // 获取分片数据
    
    part, err := driver.UploadPart(ctx, upload, i+1, chunkData, int64(len(chunkData)))
    if err != nil {
        driver.AbortMultipartUpload(ctx, upload)
        log.Fatal(err)
    }
    
    parts = append(parts, part)
    fmt.Printf("分片 %d 上传成功, ETag: %s\n", part.PartNumber, part.ETag)
}

// 3. 完成上传
result, err := driver.CompleteMultipartUpload(ctx, upload, parts)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("上传完成: %s\n", result.URL)
```

## 10. 性能特征

### 10.1 时间复杂度

| 操作 | 时间复杂度 | 说明 |
|------|-----------|------|
| PutObject | O(n) | n = 文件大小，需要读取和计算哈希 |
| GetObject | O(1) | 直接读取文件句柄 |
| DeleteObject | O(1) | 更新元数据和删除文件 |
| HeadObject | O(1) | 读取元数据文件 |
| UploadPart | O(n) | n = 分片大小 |
| CompleteMultipartUpload | O(m*n) | m = 分片数量, n = 平均分片大小 |

### 10.2 空间复杂度

- **无去重**: O(n) - n 为所有文件总大小
- **有去重**: O(k + m) - k 为唯一内容总大小, m 为元数据大小

### 10.3 性能优化建议

1. **大文件使用分片上传**：避免一次性读取整个文件到内存
2. **并发上传分片**：UploadPart 支持并发调用
3. **调整分片大小**：建议 5MB ~ 100MB，平衡并发度和开销
4. **定期清理**：使用脚本清理僵尸 multipart 会话

## 11. 限制和注意事项

### 11.1 已知限制

1. **内存占用**：PutObject 会将整个文件读入内存计算哈希
   - **解决方案**：大文件使用 Multipart Upload
   
2. **单机存储**：不支持分布式部署
   - **解决方案**：生产环境使用 S3/MinIO
   
3. **无并发优化**：CompleteMultipartUpload 串行合并分片
   - **影响**：大量小分片时性能较慢
   
4. **目录清理**：删除对象后可能留下空目录
   - **影响**：仅影响磁盘 inode 占用，定期清理即可

### 11.2 使用建议

1. **仅用于开发环境**：生产环境建议使用 S3/MinIO
2. **文件大小建议**：
   - 小文件（< 10MB）：直接使用 PutObject
   - 大文件（≥ 10MB）：使用 Multipart Upload
3. **并发控制**：客户端限制并发上传数量，避免文件句柄耗尽
4. **错误重试**：网络问题时自动重试分片上传

## 12. 与 S3 的差异

### 12.1 功能差异

| 特性 | AWS S3 | localS3Driver |
|------|--------|---------------|
| 分布式存储 | ✅ | ❌ |
| 访问控制 | ✅ ACL/Policy | ❌ 无认证 |
| 版本控制 | ✅ | ❌ |
| 生命周期管理 | ✅ | ❌ |
| 跨区域复制 | ✅ | ❌ |
| 内容去重 | ❌ | ✅ |
| 引用计数 | ❌ | ✅ |

### 12.2 行为差异

1. **ETag 计算**：
   - S3: 单文件使用 MD5，分片上传使用复合哈希
   - Local: 单文件使用 SHA256，分片上传使用 MD5
   
2. **存储模型**：
   - S3: 扁平命名空间
   - Local: 内容寻址 + 引用计数

## 13. 测试和验证

### 13.1 单元测试

```bash
go test -v ./internal/infra/storage -run TestLocalS3Driver
```

### 13.2 功能测试

```bash
# 快速测试脚本
./scripts/test_local_storage.sh
```

### 13.3 测试覆盖

- ✅ 基础上传和下载
- ✅ 内容去重验证
- ✅ 引用计数正确性
- ✅ 分片上传完整流程
- ✅ 并发安全性
- ✅ 错误处理和回滚
- ✅ 边界条件测试

## 14. 维护和监控

### 14.1 日志记录

建议在上层服务中记录以下信息：

```go
log.Info("对象上传成功",
    "key", result.Key,
    "size", size,
    "sha256", result.ETag,
    "duration_ms", elapsed,
)
```

### 14.2 监控指标

- **存储空间使用**：监控 `objects` 目录大小
- **去重率**：(总Key数 - 唯一对象数) / 总Key数
- **平均引用计数**：总引用数 / 唯一对象数
- **临时目录大小**：监控未完成的 multipart 会话

### 14.3 维护任务

1. **清理僵尸会话**：
   ```bash
   # 删除超过7天的未完成上传
   find ./upload/multipart -type d -mtime +7 -exec rm -rf {} \;
   ```

2. **验证引用计数**：
   ```bash
   # 扫描所有key，重新计算引用计数
   go run scripts/verify_refcount.go
   ```

3. **清理空目录**：
   ```bash
   find ./upload -type d -empty -delete
   ```

## 15. 扩展和定制

### 15.1 自定义哈希算法

修改 `PutObject` 和 `CompleteMultipartUpload` 中的哈希计算：

```go
// 改用 Blake3
hasher := blake3.New()
hasher.Write(dataBytes)
hash := hex.EncodeToString(hasher.Sum(nil))
```

### 15.2 添加压缩支持

在写入对象时自动压缩：

```go
// 压缩数据
var buf bytes.Buffer
gzWriter := gzip.NewWriter(&buf)
gzWriter.Write(dataBytes)
gzWriter.Close()

// 存储压缩后的数据
os.WriteFile(objPath, buf.Bytes(), 0644)
```

### 15.3 添加加密支持

在写入前加密数据：

```go
// AES-256 加密
block, _ := aes.NewCipher(key)
gcm, _ := cipher.NewGCM(block)
encrypted := gcm.Seal(nil, nonce, dataBytes, nil)
```

## 16. 总结

### 16.1 核心优势

1. **开发友好**：无需配置外部服务，开箱即用
2. **空间高效**：自动去重，节省存储空间
3. **完整实现**：支持完整的 S3 核心功能
4. **并发安全**：通过锁机制保证数据一致性
5. **易于调试**：所有数据以明确的目录结构存储

### 16.2 适用场景

- ✅ 本地开发和测试
- ✅ 小规模部署（单机）
- ✅ 离线环境
- ✅ CI/CD 测试流水线

### 16.3 不适用场景

- ❌ 生产环境（建议使用 S3/MinIO）
- ❌ 需要分布式存储
- ❌ 需要高可用保证
- ❌ 需要访问控制和权限管理

### 16.4 迁移路径

从 localS3Driver 迁移到生产环境：

1. 更新配置文件，切换 driver 为 `s3`
2. 配置 S3 连接信息（endpoint, credentials）
3. 无需修改业务代码（接口兼容）
4. 可选：迁移已有数据到 S3

```yaml
upload:
  driver: s3  # 从 local 改为 s3
  s3:
    provider: aws
    bucket: my-bucket
    region: us-east-1
    access_key_id: ${AWS_ACCESS_KEY_ID}
    secret_access_key: ${AWS_SECRET_ACCESS_KEY}
```

---

**文档版本**: v1.0
**最后更新**: 2026-02-06
**作者**: Go API Team
