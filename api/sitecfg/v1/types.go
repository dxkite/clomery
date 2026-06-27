package v1

// ConfigEntry 配置项 DTO
type ConfigEntry struct {
	Key   string `json:"key"`
	Value any    `json:"value"` // decoded JSON value
}

// ConfigMap 配置键值映射
type ConfigMap struct {
	Items map[string]any `json:"items"`
}

// SetConfigReq 设置配置请求
type SetConfigReq struct {
	Key   string `json:"key" validate:"required,max=100"`
	Value any    `json:"value" validate:"required"`
}

// GetConfigReq 获取配置请求
type GetConfigReq struct {
	Key string `uri:"key" validate:"required"`
}
