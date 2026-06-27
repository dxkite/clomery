package v1

import (
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// APIHandler 配置处理器（前台只读复用管理端服务）
type APIHandler struct {
	svc AdminAPIService
}

func NewAPIHandler(svc AdminAPIService) *APIHandler {
	return &APIHandler{svc: svc}
}

// GetAllConfig 获取全部配置
func (h *APIHandler) GetAllConfig(c *gin.Context) {
	resp, err := h.svc.GetAllConfig(c)
	if err != nil {
		logx.G(c).WithError(err).Error("获取配置失败")
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetConfig 获取单个配置
func (h *APIHandler) GetConfig(c *gin.Context) {
	key := c.Param("key")
	resp, err := h.svc.GetConfig(c, key)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// RegisterAPIRoutes 注册前台只读路由（接受 AdminAPIService，取其只读方法）
func RegisterAPIRoutes(r *gin.RouterGroup, svc AdminAPIService) {
	h := &APIHandler{svc: svc}
	r.GET("/config", h.GetAllConfig)
	r.GET("/config/:key", h.GetConfig)
}

// AdminAPIHandler 管理端配置处理器
type AdminAPIHandler struct {
	svc AdminAPIService
}

func NewAdminAPIHandler(svc AdminAPIService) *AdminAPIHandler {
	return &AdminAPIHandler{svc: svc}
}

// GetAllConfig 获取全部配置
func (h *AdminAPIHandler) GetAllConfig(c *gin.Context) {
	resp, err := h.svc.GetAllConfig(c)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// GetConfig 获取单个配置
func (h *AdminAPIHandler) GetConfig(c *gin.Context) {
	key := c.Param("key")
	resp, err := h.svc.GetConfig(c, key)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// SetConfig 设置配置
func (h *AdminAPIHandler) SetConfig(c *gin.Context) {
	var req SetConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}
	resp, err := h.svc.SetConfig(c, &req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}
	response.Success(c.Writer, resp)
}

// RegisterAdminAPIRoutes 注册管理端路由
func RegisterAdminAPIRoutes(r *gin.RouterGroup, svc AdminAPIService) {
	h := NewAdminAPIHandler(svc)
	admin := r.Group("/admin/config")
	admin.GET("", h.GetAllConfig)
	admin.GET("/:key", h.GetConfig)
	admin.PUT("", h.SetConfig)
}
