package backend

import (
	v1 "clomery/api/post/v1"
	"clomery/internal/modules/post/model"
	"clomery/pkg/xid"
)

// toAdminPost 将 Post 模型转换为管理后台 DTO
func toAdminPost(post *model.Post, category *model.Category, tags []*model.Tag) *v1.AdminPost {
	dto := &v1.AdminPost{
		ID:        xid.FormatID(post.ID),
		Title:     post.Title,
		Slug:      post.Slug,
		Content:   post.Content,
		Summary:   post.Summary,
		Image:     post.Image,
		Author:    post.Author,
		Status:    post.Status,
		ViewCount: post.ViewCount,
		CreatedAt: post.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: post.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	if post.CategoryID != nil {
		dto.CategoryID = xid.FormatID(*post.CategoryID)
		if category != nil {
			dto.Category = toAdminCategory(category)
		}
	}

	if post.PublishedAt != nil {
		dto.PublishedAt = post.PublishedAt.Format("2006-01-02 15:04:05")
	}

	if len(tags) > 0 {
		dto.TagIDs = make([]string, 0, len(tags))
		dto.Tags = make([]*v1.AdminTag, 0, len(tags))
		for _, tag := range tags {
			dto.TagIDs = append(dto.TagIDs, xid.FormatID(tag.ID))
			dto.Tags = append(dto.Tags, toAdminTag(tag))
		}
	}

	return dto
}

// toAdminCategory 将 Category 模型转换为管理后台 DTO
func toAdminCategory(category *model.Category) *v1.AdminCategory {
	return &v1.AdminCategory{
		ID:          xid.FormatID(category.ID),
		Name:        category.Name,
		Slug:        category.Slug,
		Description: category.Description,
		Sort:        category.Sort,
		CreatedAt:   category.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   category.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// toAdminTag 将 Tag 模型转换为管理后台 DTO
func toAdminTag(tag *model.Tag) *v1.AdminTag {
	return &v1.AdminTag{
		ID:          xid.FormatID(tag.ID),
		Name:        tag.Name,
		Slug:        tag.Slug,
		Description: tag.Description,
		CreatedAt:   tag.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   tag.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
