package app

import (
	"clomery/config"
	"clomery/pkg/i18n"
	"clomery/pkg/logx"
	"clomery/pkg/validator"
	"sync"

	"github.com/gin-gonic/gin"
)

var i18nOnce sync.Once

// newGinEngine 创建并配置 Gin 引擎
func newGinEngine(cfg *config.Config) *gin.Engine {
	_ = validator.NewValidator()

	i18nOnce.Do(func() {
		if err := i18n.Load("locale"); err != nil {
			logx.Default.WithError(err).Warn("加载 i18n locale 文件失败")
		}
	})

	mode := cfg.Server.Mode
	switch mode {
	case gin.ReleaseMode:
		gin.SetMode(gin.ReleaseMode)
	case gin.TestMode:
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	return gin.New()
}
