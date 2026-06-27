package i18n

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

const DefaultLocale = "zh-CN"

// Bundle 多语言翻译包
type Bundle struct {
	mu       sync.RWMutex
	messages map[string]map[string]string // locale -> key -> template
	locales  []string                     // 已加载的 locale 列表
	fallback string
}

var defaultBundle = &Bundle{
	messages: make(map[string]map[string]string),
	fallback: DefaultLocale,
}

// Load 从目录加载所有 YAML locale 文件
func Load(dir string) error {
	return defaultBundle.Load(dir)
}

// Load 从目录加载 locale 文件
func (b *Bundle) Load(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := filepath.Ext(name)
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		locale := strings.TrimSuffix(name, ext)

		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("read locale %s: %w", locale, err)
		}

		var msgs map[string]string
		if err := yaml.Unmarshal(data, &msgs); err != nil {
			return fmt.Errorf("parse locale %s: %w", locale, err)
		}

		b.messages[locale] = msgs
		b.locales = append(b.locales, locale)
	}

	return nil
}

// T 翻译 key，使用 ctx 中的 locale，params 填充 {key} 占位符
func T(ctx context.Context, key string, params map[string]any) string {
	return defaultBundle.T(ctx, key, params)
}

// T 翻译 key
func (b *Bundle) T(ctx context.Context, key string, params map[string]any) string {
	locale := Locale(ctx)

	b.mu.RLock()
	defer b.mu.RUnlock()

	// 精确匹配
	if msgs, ok := b.messages[locale]; ok {
		if tpl, ok := msgs[key]; ok {
			return renderTemplate(tpl, params)
		}
	}

	// fallback
	if locale != b.fallback {
		if msgs, ok := b.messages[b.fallback]; ok {
			if tpl, ok := msgs[key]; ok {
				return renderTemplate(tpl, params)
			}
		}
	}

	// 未找到翻译，返回 key 本身
	return key
}

// Match 根据 Accept-Language 头匹配最佳 locale
func Match(acceptLanguage string) string {
	return defaultBundle.Match(acceptLanguage)
}

// Match 根据 Accept-Language 头匹配最佳 locale
func (b *Bundle) Match(acceptLanguage string) string {
	if acceptLanguage == "" {
		return b.fallback
	}

	b.mu.RLock()
	defer b.mu.RUnlock()

	tags := parseAcceptLanguage(acceptLanguage)

	for _, tag := range tags {
		lang := tag.lang

		// 精确匹配
		if _, ok := b.messages[lang]; ok {
			return lang
		}

		// 前缀匹配：zh → zh-CN
		for locale := range b.messages {
			if strings.HasPrefix(strings.ToLower(locale), strings.ToLower(lang)) {
				return locale
			}
		}
	}

	return b.fallback
}

// langTag Accept-Language 标签（带质量值）
type langTag struct {
	lang    string
	quality float64
}

// parseAcceptLanguage 解析 Accept-Language 头
// 示例：en-US,en;q=0.9,zh-CN;q=0.8,zh;q=0.7
func parseAcceptLanguage(header string) []langTag {
	parts := strings.Split(header, ",")
	tags := make([]langTag, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || part == "*" {
			continue
		}

		tag := langTag{quality: 1.0}
		if lang, qPart, ok := strings.Cut(part, ";"); ok {
			tag.lang = strings.TrimSpace(lang)
			qPart = strings.TrimSpace(qPart)
			if strings.HasPrefix(qPart, "q=") {
				if q, err := strconv.ParseFloat(qPart[2:], 64); err == nil {
					tag.quality = q
				}
			}
		} else {
			tag.lang = part
		}

		if tag.lang != "" {
			tags = append(tags, tag)
		}
	}

	// 按质量值降序排序
	sort.Slice(tags, func(i, j int) bool {
		return tags[i].quality > tags[j].quality
	})

	return tags
}

// renderTemplate 渲染模板，替换 {key} 占位符
func renderTemplate(tpl string, params map[string]any) string {
	if len(params) == 0 {
		return tpl
	}
	for k, v := range params {
		tpl = strings.ReplaceAll(tpl, "{"+k+"}", fmt.Sprint(v))
	}
	return tpl
}
