package response

import (
	"context"
	"encoding/json"
	"clomery/pkg/errorx"
	"clomery/pkg/i18n"
	"net/http"
)

// Response 统一响应结构
type Response struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Details any    `json:"details,omitempty"`
}

// Success 成功响应
func Success(w http.ResponseWriter, data any) {
	if responseWriter, ok := data.(ResponseWriter); ok {
		responseWriter.Write(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Code:    "success",
		Message: "success",
		Data:    data,
	})
}

// Error 错误响应（支持 i18n，根据 ctx 中 locale 翻译错误消息）
func Error(ctx context.Context, w http.ResponseWriter, err error) {
	if responseWriter, ok := err.(ResponseWriter); ok {
		responseWriter.Write(w)
		return
	}

	status := errorx.HttpStatusCode(err)
	code := errorx.ErrorCode(err)
	details := errorx.ErrorDetails(err)
	params := errorx.ErrorParams(err)

	// 尝试 i18n 翻译
	message := i18n.T(ctx, code, params)
	if message == code {
		// 未找到翻译，回退到错误自身的消息
		message = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Response{
		Code:    code,
		Message: message,
		Details: details,
	})
}

type ResponseWriter interface {
	Write(w http.ResponseWriter)
}
