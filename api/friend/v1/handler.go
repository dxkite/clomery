package v1

import (
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// APIHandler 前台友链处理器
type APIHandler struct {
	svc APIService
}

func NewAPIHandler(svc APIService) *APIHandler {
	return &APIHandler{svc: svc}
}

// GetFriendList 获取友链列表
func (h *APIHandler) GetFriendList(c *gin.Context) {
	resp, err := h.svc.GetFriendList(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取友链列表失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// RegisterAPIRoutes 注册前台路由
func RegisterAPIRoutes(r *gin.RouterGroup, svc APIService) {
	h := NewAPIHandler(svc)
	r.GET("/friends", h.GetFriendList)
}

// AdminAPIHandler 管理端友链处理器
type AdminAPIHandler struct {
	svc AdminAPIService
}

func NewAdminAPIHandler(svc AdminAPIService) *AdminAPIHandler {
	return &AdminAPIHandler{svc: svc}
}

// ListFriendLinks 友链列表
func (h *AdminAPIHandler) ListFriendLinks(c *gin.Context) {
	resp, err := h.svc.ListFriendLinks(c)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// CreateFriendLink 创建友链
func (h *AdminAPIHandler) CreateFriendLink(c *gin.Context) {
	var req CreateFriendLinkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}
	resp, err := h.svc.CreateFriendLink(c, &req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// UpdateFriendLink 更新友链
func (h *AdminAPIHandler) UpdateFriendLink(c *gin.Context) {
	var req UpdateFriendLinkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}
	req.ID = c.Param("id")
	resp, err := h.svc.UpdateFriendLink(c, &req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// DeleteFriendLink 删除友链
func (h *AdminAPIHandler) DeleteFriendLink(c *gin.Context) {
	req := &DeleteFriendLinkReq{ID: c.Param("id")}
	if err := h.svc.DeleteFriendLink(c, req); err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, nil)
}

// RegisterAdminAPIRoutes 注册管理端路由
func RegisterAdminAPIRoutes(r *gin.RouterGroup, svc AdminAPIService) {
	h := NewAdminAPIHandler(svc)
	admin := r.Group("/admin/friends")
	admin.GET("", h.ListFriendLinks)
	admin.POST("", h.CreateFriendLink)
	admin.PUT("/:id", h.UpdateFriendLink)
	admin.DELETE("/:id", h.DeleteFriendLink)
}
