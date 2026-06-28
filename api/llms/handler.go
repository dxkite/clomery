package llms

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	v1post "clomery/api/post/v1"
	v1sitecfg "clomery/api/sitecfg/v1"
)

// Handler 处理 AI 大模型内容访问路由
type Handler struct {
	postService    v1post.APIService
	sitecfgService v1sitecfg.AdminAPIService
}

// NewHandler 创建 llms Handler
func NewHandler(postService v1post.APIService, sitecfgService v1sitecfg.AdminAPIService) *Handler {
	return &Handler{postService: postService, sitecfgService: sitecfgService}
}

// RegisterRoutes 注册路由（供 frontend.go 调用）
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.GET("/llms.txt", h.GetLlmsTxt)
	router.GET("/_/posts/:slug", h.GetPostMarkdown)
}

// GetLlmsTxt 返回 /llms.txt，遵循 llmstxt.org 规范，按分类归档并标注标签
func (h *Handler) GetLlmsTxt(c *gin.Context) {
	ctx := c.Request.Context()

	siteTitle := "Blog"
	siteDesc := ""
	if cfg, err := h.sitecfgService.GetAllConfig(ctx); err == nil && cfg != nil {
		if raw, ok := cfg.Items["site"].(map[string]any); ok {
			if t, ok := raw["title"].(string); ok && t != "" {
				siteTitle = t
			}
			if d, ok := raw["description"].(string); ok {
				siteDesc = d
			}
		}
	}

	posts, err := h.postService.GetPostsForLlms(ctx)
	if err != nil {
		c.String(http.StatusInternalServerError, "internal error")
		return
	}

	type group struct {
		name  string
		posts []*v1post.Post
	}
	groupMap := map[string]*group{}
	order := []string{}
	for _, p := range posts {
		cat := p.CategoryName
		if cat == "" {
			cat = "未分类"
		}
		if _, ok := groupMap[cat]; !ok {
			groupMap[cat] = &group{name: cat}
			order = append(order, cat)
		}
		groupMap[cat].posts = append(groupMap[cat].posts, p)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "# %s\n\n", siteTitle)
	if siteDesc != "" {
		fmt.Fprintf(&sb, "> %s\n\n", siteDesc)
	}
	for _, cat := range order {
		g := groupMap[cat]
		fmt.Fprintf(&sb, "## %s\n\n", g.name)
		for _, p := range g.posts {
			var tagSB strings.Builder
			for _, t := range p.Tags {
				tagSB.WriteString(" #")
				tagSB.WriteString(t.Name)
			}
			desc := strings.TrimSpace(p.Summary + tagSB.String())
			if desc != "" {
				fmt.Fprintf(&sb, "- [%s](/_/posts/%s.md): %s\n", p.Title, p.Slug, desc)
			} else {
				fmt.Fprintf(&sb, "- [%s](/_/posts/%s.md)\n", p.Title, p.Slug)
			}
		}
		sb.WriteString("\n")
	}

	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.String(http.StatusOK, sb.String())
}

// GetPostMarkdown 返回 /_/posts/:slug.md，以 Markdown + YAML frontmatter 格式输出文章内容
func (h *Handler) GetPostMarkdown(c *gin.Context) {
	ctx := c.Request.Context()
	slug := strings.TrimSuffix(c.Param("slug"), ".md")

	resp, err := h.postService.GetPostBySlug(ctx, &v1post.GetPostBySlugReq{Slug: slug})
	if err != nil || resp == nil || resp.Post == nil {
		c.String(http.StatusNotFound, "# 404 Not Found\n\nPost not found.")
		return
	}

	post := resp.Post
	if post.HasPassword {
		c.String(http.StatusForbidden, "# 403 Forbidden\n\nThis post is password protected.")
		return
	}

	var sb strings.Builder
	sb.WriteString("---\n")
	fmt.Fprintf(&sb, "title: %q\n", post.Title)
	fmt.Fprintf(&sb, "slug: %s\n", post.Slug)
	if post.PublishedAt != "" {
		fmt.Fprintf(&sb, "published_at: %s\n", post.PublishedAt)
	}
	if post.CategoryName != "" {
		fmt.Fprintf(&sb, "category: %s\n", post.CategoryName)
	}
	if len(post.Tags) > 0 {
		sb.WriteString("tags:\n")
		for _, tag := range post.Tags {
			fmt.Fprintf(&sb, "  - %s\n", tag.Name)
		}
	}
	if post.Summary != "" {
		fmt.Fprintf(&sb, "summary: %q\n", post.Summary)
	}
	if post.Author != "" {
		fmt.Fprintf(&sb, "author: %s\n", post.Author)
	}
	sb.WriteString("---\n\n")
	sb.WriteString(post.Content)

	c.Header("Content-Type", "text/markdown; charset=utf-8")
	c.String(http.StatusOK, sb.String())
}
