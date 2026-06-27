package frontend

import (
	"time"

	v1 "clomery/api/post/v1"
	"clomery/internal/modules/post/model"
	"clomery/pkg/xid"
)

// toArticle 将 Post 模型转换为前台 DTO
func toArticle(post *model.Post, category *model.Category, tags []*model.Tag) *v1.Post {
	dto := &v1.Post{
		ID:        xid.FormatID(post.ID),
		Title:     post.Title,
		Slug:      post.Slug,
		Content:   post.Content,
		Summary:   post.Summary,
		Image:     post.Image,
		Author:    post.Author,
		ViewCount: post.ViewCount,
	}

	if post.CategoryID != nil {
		dto.CategoryID = xid.FormatID(*post.CategoryID)
		if category != nil {
			dto.CategoryName = category.Name
		}
	}

	if post.PublishedAt != nil {
		dto.PublishedAt = post.PublishedAt.UTC().Format(time.RFC3339)
	}

	if len(tags) > 0 {
		dto.Tags = make([]v1.Tag, 0, len(tags))
		for _, tag := range tags {
			dto.Tags = append(dto.Tags, v1.Tag{
				ID:          xid.FormatID(tag.ID),
				Name:        tag.Name,
				Slug:        tag.Slug,
				Description: tag.Description,
			})
		}
	}

	return dto
}

// toCategory 将 Category 模型转换为前台 DTO
func toCategory(category *model.Category, articleCount int64) *v1.Category {
	return &v1.Category{
		ID:           xid.FormatID(category.ID),
		Name:         category.Name,
		Slug:         category.Slug,
		Description:  category.Description,
		ArticleCount: articleCount,
	}
}

// toTag 将 Tag 模型转换为前台 DTO
func toTag(tag *model.Tag, articleCount int64) *v1.Tag {
	return &v1.Tag{
		ID:           xid.FormatID(tag.ID),
		Name:         tag.Name,
		Slug:         tag.Slug,
		Description:  tag.Description,
		ArticleCount: articleCount,
	}
}
