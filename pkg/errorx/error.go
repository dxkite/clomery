package errorx

import (
	"fmt"
	"maps"
	"strings"
)

// Error 富错误类型：支持错误码、消息模板、动态参数、扩展数据
type Error struct {
	typed    error          // 内部 typed error（携带 marker interface）
	code     string         // 自定义错误码，如 "file_too_large"
	template string         // 消息模板，{key} 占位符
	params   map[string]any // 模板参数
	details  any            // 扩展数据（序列化到响应 details 字段）
}

// Error 渲染模板，替换 {key} 占位符
func (e *Error) Error() string {
	if len(e.params) == 0 {
		return e.template
	}
	msg := e.template
	for k, v := range e.params {
		msg = strings.ReplaceAll(msg, "{"+k+"}", fmt.Sprint(v))
	}
	return msg
}

// Unwrap 返回内部 typed error，使 IsXxx() 通过 Unwrap 链匹配 marker
func (e *Error) Unwrap() error {
	return e.typed
}

// Code 返回自定义错误码
func (e *Error) Code() string {
	return e.code
}

// Details 返回扩展数据
func (e *Error) Details() any {
	return e.details
}

// Params 返回模板参数
func (e *Error) Params() map[string]any {
	return e.params
}

// --- 不可变构建器（每次返回新副本，并发安全）---

// WithCode 设置自定义错误码
func (e *Error) WithCode(code string) *Error {
	return &Error{
		typed:    e.typed,
		code:     code,
		template: e.template,
		params:   e.params,
		details:  e.details,
	}
}

// WithParams 填充模板参数，key-value 交替传入
func (e *Error) WithParams(kvs ...any) *Error {
	params := make(map[string]any, len(e.params)+len(kvs)/2)
	maps.Copy(params, e.params)
	for i := 0; i+1 < len(kvs); i += 2 {
		if key, ok := kvs[i].(string); ok {
			params[key] = kvs[i+1]
		}
	}
	return &Error{
		typed:    e.typed,
		code:     e.code,
		template: e.template,
		params:   params,
		details:  e.details,
	}
}

// WithDetails 附加扩展数据
func (e *Error) WithDetails(details any) *Error {
	return &Error{
		typed:    e.typed,
		code:     e.code,
		template: e.template,
		params:   e.params,
		details:  details,
	}
}

// WithCause 替换底层 cause（保留 marker 类型）
func (e *Error) WithCause(cause error) *Error {
	return &Error{
		typed:    applyMarker(e.typed, cause),
		code:     e.code,
		template: e.template,
		params:   e.params,
		details:  e.details,
	}
}

// applyMarker 检测 original 的 marker 类型，将 cause 包装为相同类型
func applyMarker(original error, cause error) error {
	switch getImplementer(original).(type) {
	case ErrNotFound:
		return errNotFound{cause}
	case ErrInvalidParameter:
		return errInvalidParameter{cause}
	case ErrConflict:
		return errConflict{cause}
	case ErrUnauthorized:
		return errUnauthorized{cause}
	case ErrForbidden:
		return errForbidden{cause}
	case ErrSystem:
		return errSystem{cause}
	case ErrUnavailable:
		return errUnavailable{cause}
	case ErrNotModified:
		return errNotModified{cause}
	case ErrNotImplemented:
		return errNotImplemented{cause}
	case ErrUnknown:
		return errUnknown{cause}
	default:
		return cause
	}
}
