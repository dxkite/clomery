package v1

import (
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// RegisterUserRoutes 注册用户路由
func RegisterUserRoutes(v1Group *gin.RouterGroup, userService UserService) {
	h := NewUserHandler(userService)
	userGroup := v1Group.Group("/users")
	{
		userGroup.POST("", h.CreateUser)
		userGroup.GET("/:id", h.GetUser)
		userGroup.PUT("/:id", h.UpdateUser)
		userGroup.DELETE("/:id", h.DeleteUser)
		userGroup.GET("", h.ListUsers)
	}
}

// CreateUser 创建用户
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	user, err := h.userService.CreateUser(c, &req)
	if err != nil {
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, user)
}

// GetUser 获取用户详情
func (h *UserHandler) GetUser(c *gin.Context) {
	req := &GetUserReq{
		ID: c.Param("id"),
	}

	user, err := h.userService.GetUser(c, req)
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("获取用户失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, user)
}

// UpdateUser 更新用户
func (h *UserHandler) UpdateUser(c *gin.Context) {
	var req UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	req.ID = c.Param("id")

	user, err := h.userService.UpdateUser(c, &req)
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("更新用户失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, user)
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	req := &DeleteUserReq{
		ID: c.Param("id"),
	}

	if err := h.userService.DeleteUser(c, req); err != nil {
		logx.G(c).
			WithError(err).
			Error("删除用户失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, nil)
}

// ListUsers 获取用户列表
func (h *UserHandler) ListUsers(c *gin.Context) {
	var req ListUsersReq
	if err := c.ShouldBindQuery(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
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

	resp, err := h.userService.ListUsers(c, &req)
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("获取用户列表失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}
