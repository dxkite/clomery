package infra

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/gosimple/slug"
)

// SlugGenerator 定义 slug 生成器接口
type SlugGenerator interface {
	// GenerateSlug 从输入文本生成 slug
	GenerateSlug(ctx context.Context, input string) string

	// ValidateSlug 验证 slug 格式
	ValidateSlug(ctx context.Context, slug string) error
}

// slugGenerator 实现 SlugGenerator 接口
type slugGenerator struct {
}

// NewSlugGenerator 创建新的 slug 生成器实例
func NewSlugGenerator() SlugGenerator {
	return &slugGenerator{}
}

// GenerateSlug 从输入文本生成 slug
func (g *slugGenerator) GenerateSlug(ctx context.Context, input string) string {
	if input == "" {
		return ""
	}

	// 使用 gosimple/slug 库处理 Unicode 字符和基本转换
	// 这个库会自动处理中文转拼音、特殊字符替换、小写转换等
	generatedSlug := slug.Make(input)

	// 确保 slug 不超过 100 个字符
	if len(generatedSlug) > 100 {
		generatedSlug = generatedSlug[:100]
		// 确保不在单词中间截断，找到最后一个连字符
		if lastHyphen := strings.LastIndex(generatedSlug, "-"); lastHyphen > 80 {
			generatedSlug = generatedSlug[:lastHyphen]
		}
	}

	// 移除连续的连字符并去除首尾连字符
	generatedSlug = g.normalizeHyphens(generatedSlug)

	return generatedSlug
}

// ValidateSlug 验证 slug 格式
func (g *slugGenerator) ValidateSlug(ctx context.Context, slug string) error {
	if slug == "" {
		return fmt.Errorf("slug cannot be empty")
	}

	if len(slug) > 100 {
		return fmt.Errorf("slug cannot exceed 100 characters")
	}

	return nil
}

// normalizeHyphens 规范化连字符：移除连续连字符和首尾连字符
func (g *slugGenerator) normalizeHyphens(input string) string {
	// 移除连续的连字符
	consecutiveHyphens := regexp.MustCompile(`-+`)
	normalized := consecutiveHyphens.ReplaceAllString(input, "-")

	// 去除首尾连字符
	normalized = strings.Trim(normalized, "-")

	return normalized
}
