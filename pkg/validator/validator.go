package validator

import (
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// NewValidator 配置 gin 验证器：使用 validate tag，字段名取 json tag
func NewValidator() error {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 使用 validate tag 替代默认的 binding tag
		v.SetTagName("validate")

		// 字段名使用 json tag，使验证错误返回 JSON 字段名
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			if name == "" {
				return fld.Name
			}
			return name
		})
	}
	return nil
}
