package i18n

import "context"

type localeKey struct{}

// WithLocale 将 locale 写入 context
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

// Locale 从 context 获取 locale，默认 zh-CN
func Locale(ctx context.Context) string {
	if v, ok := ctx.Value(localeKey{}).(string); ok && v != "" {
		return v
	}
	return DefaultLocale
}
