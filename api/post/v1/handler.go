package v1

import (
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// APIHandler 前台展示处理器
type APIHandler struct {
	apiService APIService
}

// NewAPIHandler 创建前台展示处理器
func NewAPIHandler(apiService APIService) *APIHandler {
	return &APIHandler{
		apiService: apiService,
	}
}

// GetPostList 获取文章列表
func (h *APIHandler) GetPostList(c *gin.Context) {
	var req GetPostListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.apiService.GetPostList(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("获取文章列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetPostDetail 获取文章详情
func (h *APIHandler) GetPostDetail(c *gin.Context) {
	req := &GetPostDetailReq{
		ID: c.Param("id"),
	}

	resp, err := h.apiService.GetPostDetail(c, req)
	if err != nil {
		logx.G(c).WithError(err).Error("获取文章详情失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetCategoryList 获取分类列表
func (h *APIHandler) GetCategoryList(c *gin.Context) {
	resp, err := h.apiService.GetCategoryList(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取分类列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetTagList 获取标签列表
func (h *APIHandler) GetTagList(c *gin.Context) {
	resp, err := h.apiService.GetTagList(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取标签列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetArchiveList 获取归档列表
func (h *APIHandler) GetArchiveList(c *gin.Context) {
	resp, err := h.apiService.GetArchiveList(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取归档列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetPostNeighbors 获取上下篇文章
func (h *APIHandler) GetPostNeighbors(c *gin.Context) {
	slug := c.Param("id")
	resp, err := h.apiService.GetPostNeighbors(c, slug)
	if err != nil {
		logx.G(c).WithError(err).Error("获取上下篇失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetPostRelated 获取相关文章
func (h *APIHandler) GetPostRelated(c *gin.Context) {
	slug := c.Param("id")
	resp, err := h.apiService.GetPostRelated(c, slug)
	if err != nil {
		logx.G(c).WithError(err).Error("获取相关文章失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetPostMeta 获取全部文章轻量元数据
func (h *APIHandler) GetPostMeta(c *gin.Context) {
	resp, err := h.apiService.GetPostMeta(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取文章元数据失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetPostBySlug 按 slug 获取文章详情
func (h *APIHandler) GetPostBySlug(c *gin.Context) {
	req := &GetPostBySlugReq{
		Slug: c.Param("slug"),
	}

	resp, err := h.apiService.GetPostBySlug(c, req)
	if err != nil {
		logx.G(c).WithError(err).Error("获取文章详情失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// RegisterAPIRoutes 注册前台展示路由
func RegisterAPIRoutes(v1Group *gin.RouterGroup, apiService APIService) {
	h := NewAPIHandler(apiService)

	articleGroup := v1Group.Group("/posts")
	{
		articleGroup.GET("", h.GetPostList)
		articleGroup.GET("/meta", h.GetPostMeta)
		articleGroup.GET("/slug/:slug", h.GetPostBySlug)
		articleGroup.GET("/:id", h.GetPostDetail)
		articleGroup.GET("/:id/neighbors", h.GetPostNeighbors)
		articleGroup.GET("/:id/related", h.GetPostRelated)
	}

	v1Group.GET("/categories", h.GetCategoryList)
	v1Group.GET("/tags", h.GetTagList)
	v1Group.GET("/archives", h.GetArchiveList)
}
