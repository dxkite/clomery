package v1

import (
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// AdminAPIHandler 管理后台处理器
type AdminAPIHandler struct {
	adminAPIService AdminAPIService
}

// NewAdminAPIHandler 创建管理后台处理器
func NewAdminAPIHandler(adminAPIService AdminAPIService) *AdminAPIHandler {
	return &AdminAPIHandler{
		adminAPIService: adminAPIService,
	}
}

// ==================== 文章管理 ====================

// ListPosts 文章列表
func (h *AdminAPIHandler) ListPosts(c *gin.Context) {
	var req ListPostsReq
	if err := c.ShouldBindQuery(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.adminAPIService.ListPosts(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("获取文章列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetPost 获取文章详情
func (h *AdminAPIHandler) GetPost(c *gin.Context) {
	req := &GetPostReq{
		ID: c.Param("id"),
	}

	resp, err := h.adminAPIService.GetPost(c, req)
	if err != nil {
		logx.G(c).WithError(err).Error("获取文章详情失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// CreatePost 创建文章
func (h *AdminAPIHandler) CreatePost(c *gin.Context) {
	var req CreatePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.adminAPIService.CreatePost(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("创建文章失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// UpdatePost 更新文章
func (h *AdminAPIHandler) UpdatePost(c *gin.Context) {
	var req UpdatePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	req.ID = c.Param("id")

	resp, err := h.adminAPIService.UpdatePost(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("更新文章失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// DeletePost 删除文章
func (h *AdminAPIHandler) DeletePost(c *gin.Context) {
	req := &DeletePostReq{
		ID: c.Param("id"),
	}

	if err := h.adminAPIService.DeletePost(c, req); err != nil {
		logx.G(c).WithError(err).Error("删除文章失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, nil)
}

// PublishPost 发布文章
func (h *AdminAPIHandler) PublishPost(c *gin.Context) {
	req := &PublishPostReq{
		ID: c.Param("id"),
	}

	resp, err := h.adminAPIService.PublishPost(c, req)
	if err != nil {
		logx.G(c).WithError(err).Error("发布文章失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// ==================== 分类管理 ====================

// ListCategories 分类列表
func (h *AdminAPIHandler) ListCategories(c *gin.Context) {
	resp, err := h.adminAPIService.ListCategories(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取分类列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// CreateCategory 创建分类
func (h *AdminAPIHandler) CreateCategory(c *gin.Context) {
	var req CreateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.adminAPIService.CreateCategory(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("创建分类失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// UpdateCategory 更新分类
func (h *AdminAPIHandler) UpdateCategory(c *gin.Context) {
	var req UpdateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	req.ID = c.Param("id")

	resp, err := h.adminAPIService.UpdateCategory(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("更新分类失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// DeleteCategory 删除分类
func (h *AdminAPIHandler) DeleteCategory(c *gin.Context) {
	req := &DeleteCategoryReq{
		ID: c.Param("id"),
	}

	if err := h.adminAPIService.DeleteCategory(c, req); err != nil {
		logx.G(c).WithError(err).Error("删除分类失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, nil)
}

// ==================== 标签管理 ====================

// ListTags 标签列表
func (h *AdminAPIHandler) ListTags(c *gin.Context) {
	resp, err := h.adminAPIService.ListTags(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取标签列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// CreateTag 创建标签
func (h *AdminAPIHandler) CreateTag(c *gin.Context) {
	var req CreateTagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.adminAPIService.CreateTag(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("创建标签失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// UpdateTag 更新标签
func (h *AdminAPIHandler) UpdateTag(c *gin.Context) {
	var req UpdateTagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	req.ID = c.Param("id")

	resp, err := h.adminAPIService.UpdateTag(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("更新标签失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// DeleteTag 删除标签
func (h *AdminAPIHandler) DeleteTag(c *gin.Context) {
	req := &DeleteTagReq{
		ID: c.Param("id"),
	}

	if err := h.adminAPIService.DeleteTag(c, req); err != nil {
		logx.G(c).WithError(err).Error("删除标签失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, nil)
}

// ==================== 配置管理 ====================

// GetSite 获取站点配置
func (h *AdminAPIHandler) GetSite(c *gin.Context) {
	resp, err := h.adminAPIService.GetSite(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取站点配置失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// UpdateSite 更新站点配置
func (h *AdminAPIHandler) UpdateSite(c *gin.Context) {
	var req SiteSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.adminAPIService.UpdateSite(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("更新站点配置失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetProfile 获取个人配置
func (h *AdminAPIHandler) GetProfile(c *gin.Context) {
	resp, err := h.adminAPIService.GetProfile(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取个人配置失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// UpdateProfile 更新个人配置
func (h *AdminAPIHandler) UpdateProfile(c *gin.Context) {
	var req ProfileSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.adminAPIService.UpdateProfile(c, &req)
	if err != nil {
		logx.G(c).WithError(err).Error("更新个人配置失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// RegisterAdminAPIRoutes 注册管理后台路由
// 认证和上传直接使用现有模块，不进行委托
func RegisterAdminAPIRoutes(
	v1Group *gin.RouterGroup,
	adminAPIService AdminAPIService,
) {
	h := NewAdminAPIHandler(adminAPIService)

	// 文章管理
	v1Group.GET("/posts", h.ListPosts)
	v1Group.GET("/posts/:id", h.GetPost)
	v1Group.POST("/posts", h.CreatePost)
	v1Group.PUT("/posts/:id", h.UpdatePost)
	v1Group.DELETE("/posts/:id", h.DeletePost)
	v1Group.POST("/posts/:id/publish", h.PublishPost)

	// 分类管理
	v1Group.GET("/categories", h.ListCategories)
	v1Group.POST("/categories", h.CreateCategory)
	v1Group.PUT("/categories/:id", h.UpdateCategory)
	v1Group.DELETE("/categories/:id", h.DeleteCategory)

	// 标签管理
	v1Group.GET("/tags", h.ListTags)
	v1Group.POST("/tags", h.CreateTag)
	v1Group.PUT("/tags/:id", h.UpdateTag)
	v1Group.DELETE("/tags/:id", h.DeleteTag)

	// 配置管理
	v1Group.GET("/settings/site", h.GetSite)
	v1Group.PUT("/settings/site", h.UpdateSite)
	v1Group.GET("/settings/profile", h.GetProfile)
	v1Group.PUT("/settings/profile", h.UpdateProfile)
}
