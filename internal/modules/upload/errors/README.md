# Upload 模块错误定义

## 使用说明

本文件定义了 Upload 模块的所有错误实例。

## 错误列表

- `ErrFileNotFound` - 文件不存在（404 Not Found）
- `ErrInvalidFileID` - 无效的文件ID（400 Bad Request）
- `ErrFileTooLarge` - 文件过大（400 Bad Request）
- `ErrInvalidFileType` - 不支持的文件类型（400 Bad Request）
- `ErrUploadFailed` - 上传失败（500 Internal Server Error）
- `ErrDriverNotFound` - 存储驱动不存在（400 Bad Request）

## 使用示例

```go
import uploaderrors "clomery/internal/upload/errors"

// 在 Repository 层使用
if err == gorm.ErrRecordNotFound {
    return nil, uploaderrors.ErrFileNotFound
}

// 在 Service 层使用
if fileSize > maxSize {
    return nil, uploaderrors.ErrFileTooLarge
}
```




