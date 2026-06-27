package middleware

import (
	"clomery/config"

	"github.com/gin-gonic/gin"
)

// Middlewares 中间件集合
type Middlewares struct {
	Recovery  gin.HandlerFunc
	Logger    gin.HandlerFunc
	CORS      gin.HandlerFunc
	Locale    gin.HandlerFunc
	Authorize gin.HandlerFunc
}

// NewMiddlewares 创建中间件集合
func NewMiddlewares(auth *config.AuthorizerConfig, verifier TokenValidator) *Middlewares {
	return &Middlewares{
		Recovery:  Recovery(),
		Logger:    Logger(),
		CORS:      CORS(),
		Locale:    Locale(),
		Authorize: Authorize(auth, verifier),
	}
}
