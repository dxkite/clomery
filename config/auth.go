package config

import (
	_ "embed"

	"go.yaml.in/yaml/v3"
)

//go:embed auth.yaml
var authConfig string

type AuthorizerConfig struct {
	Auths map[string]string `yaml:"auths"` // 权限配置（支持 resource:action 格式）
}

func NewAuthorizerConfig() (*AuthorizerConfig, error) {
	auth := &AuthorizerConfig{}
	if err := yaml.Unmarshal([]byte(authConfig), auth); err != nil {
		return nil, err
	}
	return auth, nil
}
