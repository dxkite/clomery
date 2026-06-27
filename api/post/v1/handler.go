package v1

import (
	"strconv"
	"strings"

	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

func splitNonEmpty(s, sep string) []string {
	parts := strings.Split(s, sep)
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseCount(s string, min, max int) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if n < min || n > max {
		return 0, strconv.ErrRange
	}
	return n, nil
}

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

// GetPostBySlug 按 slug 获取文章详情
func (h *APIHandler) GetPostBySlug(c *gin.Context) {
	req := &GetPostBySlugReq{Slug: c.Param("slug")}
	resp, err := h.apiService.GetPostBySlug(c, req)
	if err != nil {
		logx.G(c).WithError(err).Error("按 slug 获取文章详情失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetPostNeighborsBySlug 按 slug 获取上下篇文章
func (h *APIHandler) GetPostNeighborsBySlug(c *gin.Context) {
	req := &GetPostBySlugReq{Slug: c.Param("slug")}
	resp, err := h.apiService.GetPostNeighborsBySlug(c, req)
	if err != nil {
		logx.G(c).WithError(err).Error("按 slug 获取上下篇失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetPostRelatedBySlug 按 slug 获取相关文章
func (h *APIHandler) GetPostRelatedBySlug(c *gin.Context) {
	req := &GetPostBySlugReq{Slug: c.Param("slug")}
	resp, err := h.apiService.GetPostRelatedBySlug(c, req)
	if err != nil {
		logx.G(c).WithError(err).Error("按 slug 获取相关文章失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetCalendarData 获取日历组件所需数据
func (h *APIHandler) GetCalendarData(c *gin.Context) {
	resp, err := h.apiService.GetCalendarData(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取日历数据失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetRandomPosts 获取随机推荐文章
func (h *APIHandler) GetRandomPosts(c *gin.Context) {
	excludeStr := c.Query("excludeIds")
	var excludeIDs []string
	if excludeStr != "" {
		excludeIDs = splitNonEmpty(excludeStr, ",")
	}
	count := 5
	if n, err := parseCount(c.Query("count"), 1, 20); err == nil {
		count = n
	}
	resp, err := h.apiService.GetRandomPosts(c, excludeIDs, count)
	if err != nil {
		logx.G(c).WithError(err).Error("获取随机文章失败")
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
		articleGroup.GET("/calendar", h.GetCalendarData)
		articleGroup.GET("/random", h.GetRandomPosts)
		// slug 路由必须在 /:id 之前注册，Gin 优先匹配静态段
		articleGroup.GET("/slug/:slug", h.GetPostBySlug)
		articleGroup.GET("/slug/:slug/neighbors", h.GetPostNeighborsBySlug)
		articleGroup.GET("/slug/:slug/related", h.GetPostRelatedBySlug)
		articleGroup.GET("/:id", h.GetPostDetail)
		articleGroup.GET("/:id/neighbors", h.GetPostNeighbors)
		articleGroup.GET("/:id/related", h.GetPostRelated)
	}

	v1Group.GET("/categories", h.GetCategoryList)
	v1Group.GET("/tags", h.GetTagList)
	v1Group.GET("/archives", h.GetArchiveList)
}
