package llms

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	v1post "clomery/api/post/v1"
	v1sitecfg "clomery/api/sitecfg/v1"
)

// Handler 处理公开内容发现路由：llms.txt / markdown / RSS / sitemap / robots
type Handler struct {
	postService    v1post.APIService
	sitecfgService v1sitecfg.AdminAPIService
}

// NewHandler 创建 Handler
func NewHandler(postService v1post.APIService, sitecfgService v1sitecfg.AdminAPIService) *Handler {
	return &Handler{postService: postService, sitecfgService: sitecfgService}
}

// RegisterRoutes 注册所有公开内容发现路由
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.GET("/llms.txt", h.GetLlmsTxt)
	router.GET("/_/posts/:slug", h.GetPostMarkdown)
	router.GET("/rss.xml", h.GetRSSXML)
	router.GET("/sitemap.xml", h.GetSitemapXML)
	router.GET("/robots.txt", h.GetRobotsTxt)
}

// siteMeta 站点基础信息
type siteMeta struct {
	title string
	desc  string
	url   string // 根 URL，无末尾斜杠，如 https://example.com
}

// fetchSiteMeta 从 sitecfg 读取站点信息，回退到请求头推断 URL
func (h *Handler) fetchSiteMeta(ctx context.Context, c *gin.Context) siteMeta {
	meta := siteMeta{title: "Blog"}
	if cfg, err := h.sitecfgService.GetAllConfig(ctx); err == nil && cfg != nil {
		if raw, ok := cfg.Items["site"].(map[string]any); ok {
			if t, ok := raw["title"].(string); ok && t != "" {
				meta.title = t
			}
			if d, ok := raw["description"].(string); ok {
				meta.desc = d
			}
			if u, ok := raw["url"].(string); ok {
				meta.url = strings.TrimRight(u, "/")
			}
		}
	}
	if meta.url == "" {
		proto := c.GetHeader("X-Forwarded-Proto")
		if proto == "" {
			proto = "http"
		}
		meta.url = proto + "://" + c.Request.Host
	}
	return meta
}

// postLink 构造文章绝对链接
func postLink(siteURL, slug string) string {
	return siteURL + "/posts/" + slug
}

// ─────────────────────────────────────────────
// /llms.txt
// ─────────────────────────────────────────────

// GetLlmsTxt 遵循 llmstxt.org 规范，按分类归档并标注标签
func (h *Handler) GetLlmsTxt(c *gin.Context) {
	ctx := c.Request.Context()
	meta := h.fetchSiteMeta(ctx, c)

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
	fmt.Fprintf(&sb, "# %s\n\n", meta.title)
	if meta.desc != "" {
		fmt.Fprintf(&sb, "> %s\n\n", meta.desc)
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

// ─────────────────────────────────────────────
// /_/posts/:slug.md
// ─────────────────────────────────────────────

// GetPostMarkdown 以 YAML frontmatter + 原始 Markdown 输出单篇文章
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

// ─────────────────────────────────────────────
// /rss.xml
// ─────────────────────────────────────────────

type rssRoot struct {
	XMLName xml.Name    `xml:"rss"`
	Version string      `xml:"version,attr"`
	Channel *rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string     `xml:"title"`
	Link          string     `xml:"link"`
	Description   string     `xml:"description"`
	Language      string     `xml:"language"`
	LastBuildDate string     `xml:"lastBuildDate"`
	Items         []*rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	GUID        string `xml:"guid"`
	Author      string `xml:"author,omitempty"`
	Category    string `xml:"category,omitempty"`
}

const rssMaxItems = 20

// GetRSSXML 返回 RSS 2.0 订阅源（最新 20 篇）
func (h *Handler) GetRSSXML(c *gin.Context) {
	ctx := c.Request.Context()
	meta := h.fetchSiteMeta(ctx, c)

	posts, err := h.postService.GetPostsForLlms(ctx)
	if err != nil {
		c.String(http.StatusInternalServerError, "internal error")
		return
	}
	if len(posts) > rssMaxItems {
		posts = posts[:rssMaxItems]
	}

	items := make([]*rssItem, 0, len(posts))
	for _, p := range posts {
		link := postLink(meta.url, p.Slug)
		item := &rssItem{
			Title:       p.Title,
			Link:        link,
			Description: p.Summary,
			GUID:        link,
			Author:      p.Author,
			Category:    p.CategoryName,
		}
		if p.PublishedAt != "" {
			if t, err := time.Parse(time.RFC3339, p.PublishedAt); err == nil {
				item.PubDate = t.UTC().Format(time.RFC1123Z)
			}
		}
		items = append(items, item)
	}

	feed := &rssRoot{
		Version: "2.0",
		Channel: &rssChannel{
			Title:         meta.title,
			Link:          meta.url,
			Description:   meta.desc,
			Language:      "zh-CN",
			LastBuildDate: time.Now().UTC().Format(time.RFC1123Z),
			Items:         items,
		},
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		c.String(http.StatusInternalServerError, "internal error")
		return
	}

	c.Header("Content-Type", "application/rss+xml; charset=utf-8")
	c.String(http.StatusOK, xml.Header+string(out))
}

// ─────────────────────────────────────────────
// /sitemap.xml
// ─────────────────────────────────────────────

type sitemapURLSet struct {
	XMLName xml.Name      `xml:"urlset"`
	Xmlns   string        `xml:"xmlns,attr"`
	URLs    []*sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc        string `xml:"loc"`
	LastMod    string `xml:"lastmod,omitempty"`
	ChangeFreq string `xml:"changefreq,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

// GetSitemapXML 返回 XML 站点地图（首页 + 全量已发布文章）
func (h *Handler) GetSitemapXML(c *gin.Context) {
	ctx := c.Request.Context()
	meta := h.fetchSiteMeta(ctx, c)

	posts, err := h.postService.GetPostsForLlms(ctx)
	if err != nil {
		c.String(http.StatusInternalServerError, "internal error")
		return
	}

	urls := make([]*sitemapURL, 0, len(posts)+1)
	urls = append(urls, &sitemapURL{
		Loc:        meta.url + "/",
		ChangeFreq: "daily",
		Priority:   "1.0",
	})
	for _, p := range posts {
		u := &sitemapURL{
			Loc:        postLink(meta.url, p.Slug),
			ChangeFreq: "weekly",
			Priority:   "0.7",
		}
		if p.PublishedAt != "" {
			if t, err := time.Parse(time.RFC3339, p.PublishedAt); err == nil {
				u.LastMod = t.UTC().Format("2006-01-02")
			}
		}
		urls = append(urls, u)
	}

	urlset := &sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}

	out, err := xml.MarshalIndent(urlset, "", "  ")
	if err != nil {
		c.String(http.StatusInternalServerError, "internal error")
		return
	}

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml.Header+string(out))
}

// ─────────────────────────────────────────────
// /robots.txt
// ─────────────────────────────────────────────

// GetRobotsTxt 返回 robots.txt，允许全站爬取并指向 sitemap
func (h *Handler) GetRobotsTxt(c *gin.Context) {
	ctx := c.Request.Context()
	meta := h.fetchSiteMeta(ctx, c)

	body := fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %s/sitemap.xml\n", meta.url)

	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.String(http.StatusOK, body)
}
