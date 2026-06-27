package middleware

import (
	"clomery/pkg/logx"

	"github.com/gin-gonic/gin"
)

// Recovery 恢复中间件
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		logx.G(c).
			WithField("error", recovered).
			Error("panic recovered")
		c.JSON(500, gin.H{
			"code":    "unknown_error",
			"message": "服务器内部错误",
		})
		c.Abort()
	})
}
