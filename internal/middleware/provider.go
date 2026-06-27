package middleware

import "github.com/google/wire"

// ProviderSet 中间件提供者集合
var ProviderSet = wire.NewSet(
	NewMiddlewares,
)
