package validator

import (
	"context"
	"errors"

	"clomery/pkg/errorx"
	"clomery/pkg/i18n"

	"github.com/go-playground/validator/v10"
)

// FieldError 单个字段的校验错误
type FieldError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Value   any    `json:"value,omitempty"`
	Message string `json:"message"`
}

// Error 将绑定/校验错误转为结构化 errorx 错误（支持 i18n）
// validator.ValidationErrors → 带字段详情的 validation_failed
// 其他错误 → InvalidParameter 包装（保留原始 error chain）
func Error(ctx context.Context, err error) error {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		fields := make([]FieldError, 0, len(ve))
		for _, fe := range ve {
			fields = append(fields, FieldError{
				Field:   fe.Field(),
				Tag:     fe.Tag(),
				Value:   fe.Value(),
				Message: fieldErrorMessage(ctx, fe),
			})
		}
		return errorx.NewInvalidParameter(i18n.T(ctx, "validation_failed", nil)).
			WithCode("validation_failed").
			WithDetails(fields)
	}
	return errorx.InvalidParameter(err)
}

// fieldErrorMessage 根据校验标签生成 i18n 错误消息
func fieldErrorMessage(ctx context.Context, fe validator.FieldError) string {
	field := fe.Field()
	key := "validate." + fe.Tag()
	params := map[string]any{
		"field": field,
		"param": fe.Param(),
	}
	msg := i18n.T(ctx, key, params)
	if msg != key {
		return msg
	}
	// 未找到翻译，回退默认
	return field + " validation failed"
}
