package v1

import (
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"clomery/pkg/validator"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService AuthService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RegisterAuthRoutes 注册认证路由
func RegisterAuthRoutes(v1Group *gin.RouterGroup, authService AuthService) {
	h := NewAuthHandler(authService)
	authGroup := v1Group.Group("/auth")
	{
		authGroup.POST("/register", h.Register)
		authGroup.POST("/login", h.Login)
		authGroup.POST("/logout", h.Logout)
		authGroup.GET("/current-user", h.CurrentUser)
	}
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	user, err := h.authService.Register(c, &req)
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("注册失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, user)
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logx.G(c).
			WithError(err).
			Error("参数校验失败")
		response.Error(c, c.Writer, validator.Error(c, err))
		return
	}

	resp, err := h.authService.Login(c, &req)
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("登录失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, resp)
}

// Logout 用户登出
func (h *AuthHandler) Logout(c *gin.Context) {
	if err := h.authService.Logout(c); err != nil {
		logx.G(c).
			WithError(err).
			Error("登出失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, gin.H{
		"message": "登出成功",
	})
}

func (h *AuthHandler) CurrentUser(c *gin.Context) {
	user, err := h.authService.CurrentUser(c)
	if err != nil {
		logx.G(c).
			WithError(err).
			Error("获取当前用户失败")
		response.Error(c, c.Writer, err)
		return
	}

	response.Success(c.Writer, user)
}
