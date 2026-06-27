package v1

import (
	"clomery/pkg/errorx"
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// ChunkUploadHandler 分片上传处理器
type ChunkUploadHandler struct {
	chunkUploadService ChunkUploadService
}

// NewChunkUploadHandler 创建分片上传处理器
func NewChunkUploadHandler(chunkUploadService ChunkUploadService) *ChunkUploadHandler {
	return &ChunkUploadHandler{
		chunkUploadService: chunkUploadService,
	}
}

// InitChunkUpload 初始化分片上传
func (h *ChunkUploadHandler) InitChunkUpload(c *gin.Context) {
	var req InitChunkUploadReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	// 调用服务初始化分片上传
	resp, err := h.chunkUploadService.InitChunkUpload(c, &req)
	if err != nil {
		logx.G(c).
			WithError(err).
			WithField("file_hash", req.FileHash).
			WithField("file_name", req.FileName).
			Error("初始化分片上传失败")
		response.Error(c, c.Writer, err)
		return
	}

	logx.G(c).
		WithField("upload_id", resp.UploadID).
		WithField("uploaded", resp.Uploaded).
		WithField("file_name", req.FileName).
		Info("初始化分片上传成功")

	response.Success(c.Writer, resp)
}

// UploadChunkPart 上传分片
func (h *ChunkUploadHandler) UploadChunkPart(c *gin.Context) {
	// 从URL路径获取upload_id
	uploadID := c.Param("uploadId")
	if uploadID == "" {
		logx.G(c).Error("upload_id参数为空")
		response.Error(c, c.Writer, errorx.NewInvalidParameter("upload_id参数为空"))
		return
	}

	// 解析表单参数
	var req UploadChunkPartReq
	if err := c.ShouldBind(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	// 设置upload_id（从URL路径获取）
	req.UploadID = uploadID

	// 获取上传的分片文件
	fileHeader, err := c.FormFile("chunk")
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("获取分片文件失败")
		response.Error(c, c.Writer, errorx.NewInvalidParameter("未找到分片文件"))
		return
	}

	// 打开分片文件
	file, err := fileHeader.Open()
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("打开分片文件失败")
		response.Error(c, c.Writer, errorx.System(err))
		return
	}
	defer file.Close()

	// 调用服务上传分片
	resp, err := h.chunkUploadService.UploadChunkPart(c, &req, file)
	if err != nil {
		logx.G(c).
			WithError(err).
			WithField("upload_id", req.UploadID).
			WithField("chunk_index", req.ChunkIndex).
			Error("上传分片失败")
		response.Error(c, c.Writer, err)
		return
	}

	logx.G(c).
		WithField("upload_id", req.UploadID).
		WithField("chunk_index", req.ChunkIndex).
		WithField("completed", resp.Completed).
		WithField("progress", resp.UploadedChunks).
		WithField("total", resp.TotalChunks).
		Info("上传分片成功")

	response.Success(c.Writer, resp)
}

// GetUploadProgress 获取上传进度
func (h *ChunkUploadHandler) GetUploadProgress(c *gin.Context) {
	uploadID := c.Param("uploadId")
	if uploadID == "" {
		response.Error(c, c.Writer, errorx.NewInvalidParameter("上传会话ID不能为空"))
		return
	}

	req := &GetUploadProgressReq{
		UploadID: uploadID,
	}

	// 获取上传进度
	resp, err := h.chunkUploadService.GetUploadProgress(c, req)
	if err != nil {
		logx.G(c).
			WithError(err).
			WithField("upload_id", uploadID).
			Error("获取上传进度失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// CompleteChunkUpload 完成分片上传（合并）
func (h *ChunkUploadHandler) CompleteChunkUpload(c *gin.Context) {
	uploadID := c.Param("uploadId")
	if uploadID == "" {
		response.Error(c, c.Writer, errorx.NewInvalidParameter("上传会话ID不能为空"))
		return
	}

	req := &CompleteChunkUploadReq{
		UploadID: uploadID,
	}

	// 完成分片上传（合并）
	resp, err := h.chunkUploadService.CompleteChunkUpload(c, req)
	if err != nil {
		logx.G(c).
			WithError(err).
			WithField("upload_id", uploadID).
			Error("完成分片上传失败")
		response.Error(c, c.Writer, err)
		return
	}

	logx.G(c).
		WithField("upload_id", uploadID).
		WithField("completed", resp.Completed).
		Info("完成分片上传成功")

	response.Success(c.Writer, resp)
}

// CancelUpload 取消上传
func (h *ChunkUploadHandler) CancelUpload(c *gin.Context) {
	uploadID := c.Param("uploadId")
	if uploadID == "" {
		response.Error(c, c.Writer, errorx.NewInvalidParameter("上传会话ID不能为空"))
		return
	}

	req := &CancelUploadReq{
		UploadID: uploadID,
	}

	// 取消上传
	if err := h.chunkUploadService.CancelUpload(c, req); err != nil {
		logx.G(c).
			WithError(err).
			WithField("upload_id", uploadID).
			Error("取消上传失败")
		response.Error(c, c.Writer, err)
		return
	}

	logx.G(c).
		WithField("upload_id", uploadID).
		Info("取消上传成功")

	response.Success(c.Writer, gin.H{"message": "取消上传成功"})
}
