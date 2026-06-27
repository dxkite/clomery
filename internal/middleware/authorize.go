// Package middleware 权限控制中间件
package middleware

import (
	"context"
	"clomery/config"
	v1 "clomery/api/user/v1"
	"clomery/pkg/errorx"
	"clomery/pkg/logx"
	"clomery/pkg/response"
	"strings"

	"github.com/gin-gonic/gin"
)

type TokenValidator interface {
	ValidateToken(ctx context.Context, tok string, permission string) (*v1.Identity, error)
}

// Authorize 权限控制中间件
func Authorize(cfg *config.AuthorizerConfig, validate TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		method := c.Request.Method
		matched, permission := matchPath(method, path, cfg.Auths)
		if !matched {
			return
		}
		token := c.Request.Header.Get("Authorization")
		if len(token) == 0 {
			c.Abort()
			response.Error(c, c.Writer, errorx.NewUnauthorized("invalid token"))
			return
		}

		if strings.TrimLeft(token, "Bearer ") != token {
			token = strings.TrimLeft(token, "Bearer ")
		}

		user, err := validate.ValidateToken(c, token, permission)
		if err != nil {
			c.Abort()
			response.Error(c, c.Writer, errorx.Unauthorized(err))
			return
		}

		c.Set("current-user", user)
		logx.G(c).WithField("user", user).Info("用户已登录")
	}
}

// matchPath 匹配路径规则
func matchPath(method, path string, auths map[string]string) (bool, string) {
	var item string
	var matched bool
	if v, ok := auths[method+" "+path]; ok {
		item = v
		matched = true
	} else if v, ok := auths[path]; ok {
		item = v
		matched = true
	}
	if !matched {
		return false, ""
	}
	return matched, item
}

func CurrentUser(ctx context.Context) (*v1.Identity, error) {
	v := ctx.Value("current-user")
	if v == nil {
		return nil, errorx.NewUnauthorized("invalid token")
	}
	return v.(*v1.Identity), nil
}
