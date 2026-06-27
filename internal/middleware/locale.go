package middleware

import (
	"clomery/pkg/i18n"

	"github.com/gin-gonic/gin"
)

// Locale Accept-Language 中间件，解析请求语言写入 ctx
func Locale() gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := i18n.Match(c.GetHeader("Accept-Language"))
		ctx := i18n.WithLocale(c.Request.Context(), lang)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
