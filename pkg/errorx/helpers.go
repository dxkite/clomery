package errorx

import (
	"context"
	"errors"
	"clomery/pkg/logx"
	"net/http"
)

// Codeable 可提取错误码的接口
type Codeable interface {
	Code() string
}

// Detailable 可提取扩展数据的接口
type Detailable interface {
	Details() any
}

// Parameterizable 可提取模板参数的接口
type Parameterizable interface {
	Params() map[string]any
}

// ErrorCode 从错误链提取自定义错误码，未找到则回退到 ErrorName()
func ErrorCode(err error) string {
	current := err
	for current != nil {
		if c, ok := current.(Codeable); ok {
			if code := c.Code(); code != "" {
				return code
			}
		}
		if u, ok := current.(wrapErr); ok {
			current = u.Unwrap()
		} else {
			break
		}
	}
	return ErrorName(err)
}

// ErrorDetails 从错误链提取扩展数据
func ErrorDetails(err error) any {
	current := err
	for current != nil {
		if d, ok := current.(Detailable); ok {
			if details := d.Details(); details != nil {
				return details
			}
		}
		if u, ok := current.(wrapErr); ok {
			current = u.Unwrap()
		} else {
			break
		}
	}
	return nil
}

// ErrorParams 从错误链提取模板参数
func ErrorParams(err error) map[string]any {
	current := err
	for current != nil {
		if p, ok := current.(Parameterizable); ok {
			if params := p.Params(); len(params) > 0 {
				return params
			}
		}
		if u, ok := current.(wrapErr); ok {
			current = u.Unwrap()
		} else {
			break
		}
	}
	return nil
}

// WithDetails 为任意 error 附加扩展数据
func WithDetails(err error, details any) *Error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e.WithDetails(details)
	}
	return &Error{
		typed:    err,
		template: err.Error(),
		details:  details,
	}
}

func ErrorWithStatus(err error, statusCode int) error {
	if err == nil {
		return nil
	}
	switch statusCode {
	case http.StatusNotFound:
		return NotFound(err)
	case http.StatusBadRequest:
		return InvalidParameter(err)
	case http.StatusConflict:
		return Conflict(err)
	case http.StatusUnauthorized:
		return Unauthorized(err)
	case http.StatusServiceUnavailable:
		return Unavailable(err)
	case http.StatusForbidden:
		return Forbidden(err)
	case http.StatusNotModified:
		return NotModified(err)
	case http.StatusNotImplemented:
		return NotImplemented(err)
	case http.StatusInternalServerError:
		if IsSystem(err) || IsUnknown(err) {
			return err
		}
		return System(err)
	default:
		switch {
		case statusCode >= 200 && statusCode < 400:
			return err
		case statusCode >= 400 && statusCode < 500:
			return InvalidParameter(err)
		case statusCode >= 500 && statusCode < 600:
			return System(err)
		default:
			return Unknown(err)
		}
	}
}

func HttpStatusCode(err error) int {
	if err == nil {
		logx.G(context.TODO()).WithError(err).Error("unexpected HTTP error handling")
		return http.StatusInternalServerError
	}

	switch {
	case IsNotFound(err):
		return http.StatusNotFound
	case IsInvalidParameter(err):
		return http.StatusBadRequest
	case IsConflict(err):
		return http.StatusConflict
	case IsUnauthorized(err):
		return http.StatusUnauthorized
	case IsUnavailable(err):
		return http.StatusServiceUnavailable
	case IsForbidden(err):
		return http.StatusForbidden
	case IsNotModified(err):
		return http.StatusNotModified
	case IsNotImplemented(err):
		return http.StatusNotImplemented
	case IsSystem(err) || IsUnknown(err):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

func ErrorName(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case IsNotFound(err):
		return "notFound"
	case IsInvalidParameter(err):
		return "invalidParameter"
	case IsConflict(err):
		return "conflict"
	case IsUnauthorized(err):
		return "unauthorized"
	case IsUnavailable(err):
		return "serviceUnavailable"
	case IsForbidden(err):
		return "forbidden"
	case IsNotModified(err):
		return "notModified"
	case IsNotImplemented(err):
		return "notImplementedError"
	case IsSystem(err) || IsUnknown(err):
		return "systemError"
	default:
		return "systemError"
	}
}

func NewNotFound(msg string) *Error {
	return &Error{typed: errNotFound{errors.New(msg)}, template: msg}
}

func NewInvalidParameter(msg string) *Error {
	return &Error{typed: errInvalidParameter{errors.New(msg)}, template: msg}
}

func NewConflict(msg string) *Error {
	return &Error{typed: errConflict{errors.New(msg)}, template: msg}
}

func NewUnauthorized(msg string) *Error {
	return &Error{typed: errUnauthorized{errors.New(msg)}, template: msg}
}

func NewUnavailable(msg string) *Error {
	return &Error{typed: errUnavailable{errors.New(msg)}, template: msg}
}

func NewForbidden(msg string) *Error {
	return &Error{typed: errForbidden{errors.New(msg)}, template: msg}
}

func NewNotModified(msg string) *Error {
	return &Error{typed: errNotModified{errors.New(msg)}, template: msg}
}

func NewNotImplemented(msg string) *Error {
	return &Error{typed: errNotImplemented{errors.New(msg)}, template: msg}
}

func NewUnknown(msg string) *Error {
	return &Error{typed: errUnknown{errors.New(msg)}, template: msg}
}

func NewSystem(msg string) *Error {
	return &Error{typed: errSystem{errors.New(msg)}, template: msg}
}
