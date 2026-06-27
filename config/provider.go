package config

import (
	"github.com/google/wire"
)

// ProviderSet 配置提供者集合
var ProviderSet = wire.NewSet(
	NewAuthorizerConfig,
	NewUploadConfig,
)
