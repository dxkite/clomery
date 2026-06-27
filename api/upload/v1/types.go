package v1

// UploadFileReq 上传文件请求（通过 multipart/form-data）
type UploadFileReq struct {
}

// UploadFileResp 上传文件响应
type UploadFileResp struct {
	ID       string `json:"id,omitempty"`
	Driver   string `json:"driver,omitempty"`
	Name     string `json:"name,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	Path     string `json:"path,omitempty"`
	Size     int64  `json:"size,omitempty"`
	URL      string `json:"url,omitempty"`
	UserID   string `json:"user_id,omitempty"`
}

// GetFileReq 获取文件请求
type GetFileReq struct {
	ID string `json:"id" validate:"required"`
}

type GetFileResp struct {
	ID       string `json:"id,omitempty"`
	Driver   string `json:"driver,omitempty"`
	Name     string `json:"name,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	URI      string `json:"path,omitempty"`
	URL      string `json:"url,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

// DeleteFileReq 删除文件请求
type DeleteFileReq struct {
	ID string `json:"id" validate:"required"`
}

// ============ 分片上传相关 ============

// InitChunkUploadReq 初始化分片上传请求
type InitChunkUploadReq struct {
	FileHash    string `json:"file_hash" validate:"required"`    // 文件SHA256哈希
	FileName    string `json:"file_name" validate:"required"`    // 文件名
	FileSize    int64  `json:"file_size" validate:"required"`    // 文件大小
	MimeType    string `json:"mime_type"`                        // MIME类型
	ChunkSize   int    `json:"chunk_size" validate:"required"`   // 分片大小
	TotalChunks int    `json:"total_chunks" validate:"required"` // 总分片数
}

// InitChunkUploadResp 初始化分片上传响应
type InitChunkUploadResp struct {
	Uploaded       bool            `json:"uploaded"`            // 是否已上传（秒传）
	UploadID       string          `json:"upload_id"`           // 上传会话ID
	UploadedChunks []int           `json:"uploaded_chunks"`     // 已上传的分片索引列表（断点续传）
	FileInfo       *UploadFileResp `json:"file_info,omitempty"` // 文件信息（秒传时返回）
}

// UploadChunkPartReq 上传分片请求
type UploadChunkPartReq struct {
	UploadID   string `form:"upload_id"`                      // 上传会话ID（从URL路径获取，不需要form绑定）
	ChunkIndex int    `form:"chunk_index" validate:"gte=1"`   // 分片索引（从1开始）
	ChunkSize  int    `form:"chunk_size" validate:"required"` // 分片大小
	ChunkHash  string `form:"chunk_hash"`                     // 分片SHA256哈希（可选）
}

// UploadChunkPartResp 上传分片响应
type UploadChunkPartResp struct {
	ChunkIndex     int  `json:"chunk_index"`     // 当前分片索引
	Uploaded       bool `json:"uploaded"`         // 是否上传成功
	UploadedChunks int  `json:"uploaded_chunks"` // 已上传分片数
	TotalChunks    int  `json:"total_chunks"`    // 总分片数
	Completed      bool `json:"completed"`
}

// GetUploadProgressReq 获取上传进度请求
type GetUploadProgressReq struct {
	UploadID string `json:"upload_id" validate:"required"`
}

// GetUploadProgressResp 获取上传进度响应
type GetUploadProgressResp struct {
	UploadID       string `json:"upload_id"`
	Status         string `json:"status"`          // 会话状态
	TotalChunks    int    `json:"total_chunks"`    // 总分片数
	UploadedChunks []int  `json:"uploaded_chunks"` // 已上传的分片索引列表
	FileHash       string `json:"file_hash"`
	FileName       string `json:"file_name"`
	FileSize       int64  `json:"file_size"`
}

// CancelUploadReq 取消上传请求
type CancelUploadReq struct {
	UploadID string `json:"upload_id" validate:"required"`
}

// CompleteChunkUploadReq 完成分片上传请求（合并）
type CompleteChunkUploadReq struct {
	UploadID string `json:"upload_id" validate:"required"`
}

// CompleteChunkUploadResp 完成分片上传响应（合并）
type CompleteChunkUploadResp struct {
	UploadID  string          `json:"upload_id"`
	Completed bool            `json:"completed"`
	FileInfo  *UploadFileResp `json:"file_info,omitempty"`
}
