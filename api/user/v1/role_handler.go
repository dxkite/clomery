package v1

import (
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// RoleHandler 角色处理器
type RoleHandler struct {
	roleService RoleService
}

// NewRoleHandler 创建角色处理器
func NewRoleHandler(roleService RoleService) *RoleHandler {
	return &RoleHandler{
		roleService: roleService,
	}
}

// RegisterRoleRoutes 注册角色路由
func RegisterRoleRoutes(v1Group *gin.RouterGroup, roleService RoleService) {
	h := NewRoleHandler(roleService)
	roleGroup := v1Group.Group("/roles")
	{
		roleGroup.GET("/permissions", h.ListPermissions)
		roleGroup.POST("", h.CreateRole)
		roleGroup.GET("/:id", h.GetRole)
		roleGroup.PUT("/:id", h.UpdateRole)
		roleGroup.DELETE("/:id", h.DeleteRole)
		roleGroup.GET("", h.ListRoles)
	}
}

// CreateRole 创建角色
func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req CreateRoleReq

	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.roleService.CreateRole(c, &req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// GetRole 获取角色详情
func (h *RoleHandler) GetRole(c *gin.Context) {
	req := &GetRoleReq{
		ID: c.Param("id"),
	}

	resp, err := h.roleService.GetRole(c, req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// UpdateRole 更新角色
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	var req UpdateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	req.Id = c.Param("id")

	resp, err := h.roleService.UpdateRole(c, &req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// DeleteRole 删除角色
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	req := &DeleteRoleReq{
		ID: c.Param("id"),
	}

	if err := h.roleService.DeleteRole(c, req); err != nil {
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, nil)
}

// ListRoles 获取角色列表
func (h *RoleHandler) ListRoles(c *gin.Context) {
	var req ListRolesReq
	if err := c.ShouldBindQuery(&req); err != nil {
		logx.G(c).WithError(err).Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	// 设置默认值
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	resp, err := h.roleService.ListRoles(c, &req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

func (h *RoleHandler) ListPermissions(c *gin.Context) {
	resp, err := h.roleService.ListPermissions(c)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}
