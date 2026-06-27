package v1

import (
	"clomery/pkg/errorx"
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// UploadHandler 文件上传处理器
type UploadHandler struct {
	uploadService UploadService
}

// NewUploadHandler 创建文件上传处理器
func NewUploadHandler(uploadService UploadService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
	}
}

// Upload 上传文件
func (h *UploadHandler) Upload(c *gin.Context) {
	// 解析表单参数
	var req UploadFileReq
	if err := c.ShouldBind(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	// 获取上传的文件
	fileHeader, err := c.FormFile("file")
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("获取上传文件失败")
		response.Error(c, c.Writer, errorx.NewInvalidParameter("未找到上传文件"))
		return
	}

	// 调用服务上传文件
	resp, err := h.uploadService.Upload(c, &req, fileHeader)
	if err != nil {
		logx.G(c).
			WithError(err).
			WithField("filename", fileHeader.Filename).
			Error("上传文件失败")
		response.Error(c, c.Writer, err)
		return
	}

	logx.G(c).
		WithField("file_id", resp.ID).
		WithField("filename", resp.Name).
		WithField("size", resp.Size).
		Info("文件上传成功")

	response.Success(c.Writer, resp)
}

// GetFile 获取文件
func (h *UploadHandler) GetFile(c *gin.Context) {
	req := &GetFileReq{
		ID: c.Param("id"),
	}

	// 获取文件内容
	resp, err := h.uploadService.GetFile(c, req)
	if err != nil {
		logx.G(c).
			WithError(err).
			WithField("file_id", req.ID).
			Error("获取文件失败")
		response.Error(c, c.Writer, err)
		return
	}

	logx.G(c).
		WithField("file_id", req.ID).
		WithField("file_name", resp.Name).
		WithField("file_uri", resp.URI).
		WithField("file_url", resp.URL).
		WithField("file_size", resp.Size).
		Info("获取文件成功")

	if resp.Driver == "local" {
		c.Header("Content-Type", resp.MimeType)
		c.FileAttachment(resp.URI, resp.Name)
	} else {
		c.Redirect(302, resp.URL)
	}
}

// DeleteFile 删除文件
func (h *UploadHandler) DeleteFile(c *gin.Context) {
	req := &DeleteFileReq{
		ID: c.Param("id"),
	}

	// 删除文件
	if err := h.uploadService.DeleteFile(c, req); err != nil {
		logx.G(c).
			WithError(err).
			WithField("file_id", req.ID).
			Error("删除文件失败")
		response.Error(c, c.Writer, err)
		return
	}

	logx.G(c).
		WithField("file_id", req.ID).
		Info("文件删除成功")

	response.Success(c.Writer, gin.H{"message": "文件删除成功"})
}

// RegisterUploadRoutes 注册文件上传路由
func RegisterUploadRoutes(v1Group *gin.RouterGroup, uploadService UploadService, chunkUploadService ChunkUploadService) {
	h := NewUploadHandler(uploadService)
	uploadGroup := v1Group.Group("/uploads")
	{
		uploadGroup.POST("", h.Upload)
		uploadGroup.GET("/:id", h.GetFile)
		uploadGroup.GET("/:id/*name", h.GetFile)
		uploadGroup.DELETE("/:id", h.DeleteFile)
	}

	// 注册分片上传路由
	if chunkUploadService != nil {
		chunkHandler := NewChunkUploadHandler(chunkUploadService)
		chunkGroup := uploadGroup.Group("/chunks")
		{
			chunkGroup.POST("/init", chunkHandler.InitChunkUpload)
			chunkGroup.POST("/:uploadId/parts", chunkHandler.UploadChunkPart)
			chunkGroup.POST("/:uploadId/complete", chunkHandler.CompleteChunkUpload)
			chunkGroup.GET("/:uploadId/progress", chunkHandler.GetUploadProgress)
			chunkGroup.DELETE("/:uploadId", chunkHandler.CancelUpload)
		}
	}
}
