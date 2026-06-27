package backend

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	v1 "clomery/api/post/v1"
	"clomery/internal/infra"
	postErrors "clomery/internal/modules/post/errors"
	"clomery/internal/modules/post/model"
	"clomery/internal/modules/post/repository"
	"clomery/pkg/database"
	"clomery/pkg/xid"

	"gorm.io/gorm"
)

// adminAPIService 管理后台服务实现
type adminAPIService struct {
	txManager     database.TransactionManager
	postRepo   repository.PostRepository
	categoryRepo  repository.CategoryRepository
	tagRepo       repository.TagRepository
	slugGenerator infra.SlugGenerator
}

// NewAdminAPIService 创建管理后台服务
func NewAdminAPIService(
	txManager database.TransactionManager,
	postRepo repository.PostRepository,
	categoryRepo repository.CategoryRepository,
	tagRepo repository.TagRepository,
	slugGenerator infra.SlugGenerator,
) v1.AdminAPIService {
	return &adminAPIService{
		txManager:     txManager,
		postRepo:   postRepo,
		categoryRepo:  categoryRepo,
		tagRepo:       tagRepo,
		slugGenerator: slugGenerator,
	}
}

// ==================== 文章管理 ====================

// ListPosts 文章列表
func (s *adminAPIService) ListPosts(ctx context.Context, req *v1.ListPostsReq) (*v1.AdminPostList, error) {
	// 设置默认值
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	// 构建过滤条件
	filter := &repository.PostFilter{
		Status: req.Status,
		Search: req.Search,
		Offset: offset,
		Limit:  pageSize,
		Sort:   req.Sort,
		Order:  req.Order,
	}

	// 解析分类ID
	if req.CategoryID != "" {
		categoryID, err := xid.ParseID(req.CategoryID)
		if err == nil {
			filter.CategoryID = categoryID
		}
	}

	// 解析标签IDs（逗号分隔）
	if req.TagIDs != "" {
		tagIDStrs := strings.Split(req.TagIDs, ",")
		for _, idStr := range tagIDStrs {
			if tagID, err := xid.ParseID(strings.TrimSpace(idStr)); err == nil {
				filter.TagIDs = append(filter.TagIDs, tagID)
			}
		}
	}

	// 查询文章列表
	posts, total, err := s.postRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	// 转换为 DTO
	items := make([]*v1.AdminPost, 0, len(posts))
	for _, post := range posts {
		// 加载分类
		var category *model.Category
		if post.CategoryID != nil {
			category, _ = s.categoryRepo.GetByID(ctx, *post.CategoryID)
		}
		// 加载标签
		tags, _ := s.postRepo.GetTagsByPostID(ctx, post.ID)
		items = append(items, toAdminPost(post, category, tags))
	}

	return &v1.AdminPostList{
		Total: total,
		Items: items,
	}, nil
}

// GetPost 获取文章详情
func (s *adminAPIService) GetPost(ctx context.Context, req *v1.GetPostReq) (*v1.AdminPost, error) {
	articleID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, postErrors.ErrInvalidPostID
	}

	post, err := s.postRepo.GetByID(ctx, articleID)
	if err != nil {
		return nil, err
	}

	// 加载分类
	var category *model.Category
	if post.CategoryID != nil {
		category, _ = s.categoryRepo.GetByID(ctx, *post.CategoryID)
	}

	// 加载标签
	tags, _ := s.postRepo.GetTagsByPostID(ctx, articleID)

	return toAdminPost(post, category, tags), nil
}

// GetPostBySlug 根据 slug 获取文章详情
func (s *adminAPIService) GetPostBySlug(ctx context.Context, slug string) (*v1.AdminPost, error) {
	post, err := s.postRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	// 加载分类
	var category *model.Category
	if post.CategoryID != nil {
		category, _ = s.categoryRepo.GetByID(ctx, *post.CategoryID)
	}

	// 加载标签
	tags, _ := s.postRepo.GetTagsByPostID(ctx, post.ID)

	return toAdminPost(post, category, tags), nil
}

// CreatePost 创建文章
func (s *adminAPIService) CreatePost(ctx context.Context, req *v1.CreatePostReq) (*v1.AdminPost, error) {
	// ==================== 事务前：数据验证和准备（不持有数据库锁） ====================

	// 解析并验证分类ID
	var categoryID int64
	if req.CategoryID != "" {
		var err error
		categoryID, err = xid.ParseID(req.CategoryID)
		if err != nil {
			return nil, postErrors.ErrInvalidCategoryID
		}
		// 验证分类是否存在
		_, err = s.categoryRepo.GetByID(ctx, categoryID)
		if err != nil {
			return nil, err
		}
	}

	articleID := xid.NewInt64()

	// 处理并验证 slug
	var slug string
	if req.Slug != "" {
		// 用户提供了 slug，验证格式和唯一性
		if err := s.slugGenerator.ValidateSlug(ctx, req.Slug); err != nil {
			return nil, fmt.Errorf("invalid slug format: %w", err)
		}
		if err := s.checkPostSlugUnique(ctx, req.Slug, 0); err != nil {
			return nil, err
		}
		slug = req.Slug
	} else {
		slug = xid.FormatID(articleID)
	}

	// 解析并验证标签ID
	var tagIDs []int64
	if len(req.TagIDs) > 0 {
		tagIDs = make([]int64, 0, len(req.TagIDs))
		for _, idStr := range req.TagIDs {
			tagID, err := xid.ParseID(idStr)
			if err != nil {
				continue
			}
			// 验证标签是否存在
			_, err = s.tagRepo.GetByID(ctx, tagID)
			if err != nil {
				continue
			}
			tagIDs = append(tagIDs, tagID)
		}
	}

	// 准备文章数据
	var catIDPtr *int64
	if categoryID != 0 {
		catIDPtr = &categoryID
	}
	post := &model.Post{
		ID:         articleID,
		Title:      req.Title,
		Slug:       slug,
		Content:    req.Content,
		Summary:    req.Summary,
		Image:      req.Image,
		Author:     req.Author,
		Status:     req.Status,
		CategoryID: catIDPtr,
		ViewCount:  0,
	}

	// 如果是发布状态，设置发布时间
	if req.Status == v1.PostStatusPublished {
		now := time.Now()
		post.PublishedAt = &now
	}

	// ==================== 事务中：仅执行数据库写操作（尽量缩短事务周期） ====================

	var createdArticle *model.Post
	err := s.txManager.Transaction(ctx, func(txCtx context.Context) error {

		// 1. 创建文章
		if err := s.postRepo.Create(ctx, post); err != nil {
			return err // 返回错误会自动回滚
		}

		// 2. 添加标签关联
		if len(tagIDs) > 0 {
			if err := s.postRepo.AddTags(ctx, post.ID, tagIDs); err != nil {
				return err // 返回错误会自动回滚
			}
		}

		createdArticle = post
		return nil // 返回 nil 会自动提交
	})

	if err != nil {
		return nil, err
	}

	// ==================== 事务后：查询关联数据用于返回响应 ====================

	// 重新加载分类和标签（事务外查询，不影响事务性能）
	var category *model.Category
	if createdArticle.CategoryID != nil {
		category, _ = s.categoryRepo.GetByID(ctx, *createdArticle.CategoryID)
	}
	tags, _ := s.postRepo.GetTagsByPostID(ctx, createdArticle.ID)

	return toAdminPost(createdArticle, category, tags), nil
}

// UpdatePost 更新文章
func (s *adminAPIService) UpdatePost(ctx context.Context, req *v1.UpdatePostReq) (*v1.AdminPost, error) {
	// ==================== 事务前：数据验证和准备（不持有数据库锁） ====================

	// 解析并验证文章ID
	articleID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, postErrors.ErrInvalidPostID
	}

	// 获取原文章
	post, err := s.postRepo.GetByID(ctx, articleID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Title != "" {
		post.Title = req.Title
		// 如果标题更新但没有提供新的 slug，且当前 slug 为空，则自动生成
		if req.Slug == nil && post.Slug == "" {
			newSlug := s.slugGenerator.GenerateSlug(ctx, req.Title)
			if newSlug != "" {
				if err := s.checkPostSlugUnique(ctx, newSlug, articleID); err == nil {
					post.Slug = newSlug
				}
			}
		}
	}

	if req.Content != "" {
		post.Content = req.Content
	}
	if req.Summary != "" {
		post.Summary = req.Summary
	}
	if req.Image != "" {
		post.Image = req.Image
	}
	if req.Author != "" {
		post.Author = req.Author
	}
	if req.Status != "" {
		post.Status = req.Status
		// 如果从草稿发布，设置发布时间
		if req.Status == v1.PostStatusPublished && post.PublishedAt == nil {
			now := time.Now()
			post.PublishedAt = &now
		}
	}

	// 更新 slug
	if req.Slug != nil {
		if *req.Slug == "" {
			// 如果提供空 slug，从标题生成
			if post.Title != "" {
				newSlug := s.slugGenerator.GenerateSlug(ctx, post.Title)
				if newSlug != "" {
					if err := s.checkPostSlugUnique(ctx, newSlug, articleID); err != nil {
						return nil, err
					}
					post.Slug = newSlug
				}
			}
		} else {
			// 验证 slug 格式和唯一性
			if err := s.slugGenerator.ValidateSlug(ctx, *req.Slug); err != nil {
				return nil, fmt.Errorf("invalid slug format: %w", err)
			}
			if err := s.checkPostSlugUnique(ctx, *req.Slug, articleID); err != nil {
				return nil, err
			}
			post.Slug = *req.Slug
		}
	}

	// 更新分类
	if req.CategoryID != nil {
		if *req.CategoryID == "" {
			post.CategoryID = nil
		} else {
			categoryID, err := xid.ParseID(*req.CategoryID)
			if err != nil {
				return nil, postErrors.ErrInvalidCategoryID
			}
			// 验证分类是否存在
			_, err = s.categoryRepo.GetByID(ctx, categoryID)
			if err != nil {
				return nil, err
			}
			post.CategoryID = &categoryID
		}
	}

	// 解析并验证标签ID
	var tagIDs []int64
	needUpdateTags := req.TagIDs != nil
	if needUpdateTags && len(req.TagIDs) > 0 {
		tagIDs = make([]int64, 0, len(req.TagIDs))
		for _, idStr := range req.TagIDs {
			tagID, err := xid.ParseID(idStr)
			if err != nil {
				continue
			}
			// 验证标签是否存在
			_, err = s.tagRepo.GetByID(ctx, tagID)
			if err != nil {
				continue
			}
			tagIDs = append(tagIDs, tagID)
		}
	}

	// ==================== 事务中：仅执行数据库写操作（尽量缩短事务周期） ====================

	var updatedArticle *model.Post
	err = s.txManager.Transaction(ctx, func(txCtx context.Context) error {

		// 1. 更新文章
		if err := s.postRepo.Update(ctx, post); err != nil {
			return err // 返回错误会自动回滚
		}

		// 2. 更新标签关联
		if needUpdateTags {
			// 删除旧关联
			if err := s.postRepo.RemoveTags(ctx, articleID); err != nil {
				return err // 返回错误会自动回滚
			}
			// 添加新关联
			if len(tagIDs) > 0 {
				if err := s.postRepo.AddTags(ctx, articleID, tagIDs); err != nil {
					return err // 返回错误会自动回滚
				}
			}
		}

		updatedArticle = post
		return nil // 返回 nil 会自动提交
	})

	if err != nil {
		return nil, err
	}

	// ==================== 事务后：查询关联数据用于返回响应 ====================

	// 重新加载分类和标签（事务外查询，不影响事务性能）
	var category *model.Category
	if updatedArticle.CategoryID != nil {
		category, _ = s.categoryRepo.GetByID(ctx, *updatedArticle.CategoryID)
	}
	tags, _ := s.postRepo.GetTagsByPostID(ctx, articleID)

	return toAdminPost(updatedArticle, category, tags), nil
}

// DeletePost 删除文章
func (s *adminAPIService) DeletePost(ctx context.Context, req *v1.DeletePostReq) error {
	// ==================== 事务前：数据验证和准备（不持有数据库锁） ====================

	// 解析并验证文章ID
	articleID, err := xid.ParseID(req.ID)
	if err != nil {
		return postErrors.ErrInvalidPostID
	}

	// 验证文章是否存在
	_, err = s.postRepo.GetByID(ctx, articleID)
	if err != nil {
		return err
	}

	// ==================== 事务中：仅执行数据库写操作（尽量缩短事务周期） ====================

	err = s.txManager.Transaction(ctx, func(txCtx context.Context) error {

		// 1. 删除标签关联
		if err := s.postRepo.RemoveTags(ctx, articleID); err != nil {
			return err // 返回错误会自动回滚
		}

		// 2. 软删除文章
		if err := s.postRepo.Delete(ctx, articleID); err != nil {
			return err // 返回错误会自动回滚
		}

		return nil // 返回 nil 会自动提交
	})

	return err
}

// PublishPost 发布文章
func (s *adminAPIService) PublishPost(ctx context.Context, req *v1.PublishPostReq) (*v1.AdminPost, error) {
	articleID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, postErrors.ErrInvalidPostID
	}

	post, err := s.postRepo.GetByID(ctx, articleID)
	if err != nil {
		return nil, err
	}

	// 更新状态为已发布
	post.Status = v1.PostStatusPublished
	if post.PublishedAt == nil {
		now := time.Now()
		post.PublishedAt = &now
	}

	if err := s.postRepo.Update(ctx, post); err != nil {
		return nil, err
	}

	// 重新加载分类和标签
	var category *model.Category
	if post.CategoryID != nil {
		category, _ = s.categoryRepo.GetByID(ctx, *post.CategoryID)
	}
	tags, _ := s.postRepo.GetTagsByPostID(ctx, articleID)

	return toAdminPost(post, category, tags), nil
}

// ==================== 分类管理 ====================

// ListCategories 分类列表
func (s *adminAPIService) ListCategories(ctx context.Context) (*v1.AdminCategoryList, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.AdminCategory, 0, len(categories))
	for _, category := range categories {
		items = append(items, toAdminCategory(category))
	}

	return &v1.AdminCategoryList{
		Total: int64(len(items)),
		Items: items,
	}, nil
}

// CreateCategory 创建分类
func (s *adminAPIService) CreateCategory(ctx context.Context, req *v1.CreateCategoryReq) (*v1.AdminCategory, error) {
	// 检查名称是否已存在
	_, err := s.categoryRepo.GetByName(ctx, req.Name)
	if err == nil {
		return nil, postErrors.ErrCategoryExists
	}

	// 处理 slug
	var slug string
	if req.Slug != "" {
		// 用户提供了 slug，验证格式和唯一性
		if err := s.slugGenerator.ValidateSlug(ctx, req.Slug); err != nil {
			return nil, fmt.Errorf("invalid slug format: %w", err)
		}
		if err := s.checkCategorySlugUnique(ctx, req.Slug, 0); err != nil {
			return nil, err
		}
		slug = req.Slug
	} else {
		// 用户未提供 slug，从名称自动生成
		slug = s.slugGenerator.GenerateSlug(ctx, req.Name)
		if slug == "" {
			return nil, fmt.Errorf("unable to generate slug from name")
		}
		if err := s.checkCategorySlugUnique(ctx, slug, 0); err != nil {
			return nil, err
		}
	}

	category := &model.Category{
		ID:          xid.NewInt64(),
		Name:        req.Name,
		Slug:        slug,
		Description: req.Description,
		Sort:        req.Sort,
	}

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return toAdminCategory(category), nil
}

// UpdateCategory 更新分类
func (s *adminAPIService) UpdateCategory(ctx context.Context, req *v1.UpdateCategoryReq) (*v1.AdminCategory, error) {
	categoryID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, postErrors.ErrInvalidCategoryID
	}

	category, err := s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Name != "" {
		// 检查名称是否已存在
		existCategory, err := s.categoryRepo.GetByName(ctx, req.Name)
		if err == nil && existCategory.ID != categoryID {
			return nil, postErrors.ErrCategoryExists
		}
		category.Name = req.Name
		// 如果名称更新但没有提供新的 slug，且当前 slug 为空，则自动生成
		if req.Slug == nil && category.Slug == "" {
			newSlug := s.slugGenerator.GenerateSlug(ctx, req.Name)
			if newSlug != "" {
				if err := s.checkCategorySlugUnique(ctx, newSlug, categoryID); err == nil {
					category.Slug = newSlug
				}
			}
		}
	}
	if req.Description != "" {
		category.Description = req.Description
	}
	if req.Sort != nil {
		category.Sort = *req.Sort
	}

	// 更新 slug
	if req.Slug != nil {
		if *req.Slug == "" {
			// 如果提供空 slug，从名称生成
			if category.Name != "" {
				newSlug := s.slugGenerator.GenerateSlug(ctx, category.Name)
				if newSlug != "" {
					if err := s.checkCategorySlugUnique(ctx, newSlug, categoryID); err != nil {
						return nil, err
					}
					category.Slug = newSlug
				}
			}
		} else {
			// 验证 slug 格式和唯一性
			if err := s.slugGenerator.ValidateSlug(ctx, *req.Slug); err != nil {
				return nil, fmt.Errorf("invalid slug format: %w", err)
			}
			if err := s.checkCategorySlugUnique(ctx, *req.Slug, categoryID); err != nil {
				return nil, err
			}
			category.Slug = *req.Slug
		}
	}

	if err := s.categoryRepo.Update(ctx, category); err != nil {
		return nil, err
	}

	return toAdminCategory(category), nil
}

// DeleteCategory 删除分类
func (s *adminAPIService) DeleteCategory(ctx context.Context, req *v1.DeleteCategoryReq) error {
	categoryID, err := xid.ParseID(req.ID)
	if err != nil {
		return postErrors.ErrInvalidCategoryID
	}

	// 验证分类是否存在
	_, err = s.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return err
	}

	// 软删除分类
	return s.categoryRepo.Delete(ctx, categoryID)
}

// ==================== 标签管理 ====================

// ListTags 标签列表
func (s *adminAPIService) ListTags(ctx context.Context) (*v1.AdminTagList, error) {
	tags, err := s.tagRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.AdminTag, 0, len(tags))
	for _, tag := range tags {
		items = append(items, toAdminTag(tag))
	}

	return &v1.AdminTagList{
		Total: int64(len(items)),
		Items: items,
	}, nil
}

// CreateTag 创建标签
func (s *adminAPIService) CreateTag(ctx context.Context, req *v1.CreateTagReq) (*v1.AdminTag, error) {
	// 检查名称是否已存在
	_, err := s.tagRepo.GetByName(ctx, req.Name)
	if err == nil {
		return nil, postErrors.ErrTagExists
	}

	// 处理 slug
	var slug string
	if req.Slug != "" {
		// 用户提供了 slug，验证格式和唯一性
		if err := s.slugGenerator.ValidateSlug(ctx, req.Slug); err != nil {
			return nil, fmt.Errorf("invalid slug format: %w", err)
		}
		if err := s.checkTagSlugUnique(ctx, req.Slug, 0); err != nil {
			return nil, err
		}
		slug = req.Slug
	} else {
		// 用户未提供 slug，从名称自动生成
		slug = s.slugGenerator.GenerateSlug(ctx, req.Name)
		if slug == "" {
			return nil, fmt.Errorf("unable to generate slug from name")
		}
		if err := s.checkTagSlugUnique(ctx, slug, 0); err != nil {
			return nil, err
		}
	}

	tag := &model.Tag{
		ID:          xid.NewInt64(),
		Name:        req.Name,
		Slug:        slug,
		Description: req.Description,
	}

	if err := s.tagRepo.Create(ctx, tag); err != nil {
		return nil, err
	}

	return toAdminTag(tag), nil
}

// UpdateTag 更新标签
func (s *adminAPIService) UpdateTag(ctx context.Context, req *v1.UpdateTagReq) (*v1.AdminTag, error) {
	tagID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, postErrors.ErrInvalidTagID
	}

	tag, err := s.tagRepo.GetByID(ctx, tagID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Name != "" {
		// 检查名称是否已存在
		existTag, err := s.tagRepo.GetByName(ctx, req.Name)
		if err == nil && existTag.ID != tagID {
			return nil, postErrors.ErrTagExists
		}
		tag.Name = req.Name
		// 如果名称更新但没有提供新的 slug，且当前 slug 为空，则自动生成
		if req.Slug == nil && tag.Slug == "" {
			newSlug := s.slugGenerator.GenerateSlug(ctx, req.Name)
			if newSlug != "" {
				if err := s.checkTagSlugUnique(ctx, newSlug, tagID); err == nil {
					tag.Slug = newSlug
				}
			}
		}
	}
	if req.Description != "" {
		tag.Description = req.Description
	}

	// 更新 slug
	if req.Slug != nil {
		if *req.Slug == "" {
			// 如果提供空 slug，从名称生成
			if tag.Name != "" {
				newSlug := s.slugGenerator.GenerateSlug(ctx, tag.Name)
				if newSlug != "" {
					if err := s.checkTagSlugUnique(ctx, newSlug, tagID); err != nil {
						return nil, err
					}
					tag.Slug = newSlug
				}
			}
		} else {
			// 验证 slug 格式和唯一性
			if err := s.slugGenerator.ValidateSlug(ctx, *req.Slug); err != nil {
				return nil, fmt.Errorf("invalid slug format: %w", err)
			}
			if err := s.checkTagSlugUnique(ctx, *req.Slug, tagID); err != nil {
				return nil, err
			}
			tag.Slug = *req.Slug
		}
	}

	if err := s.tagRepo.Update(ctx, tag); err != nil {
		return nil, err
	}

	return toAdminTag(tag), nil
}

// DeleteTag 删除标签
func (s *adminAPIService) DeleteTag(ctx context.Context, req *v1.DeleteTagReq) error {
	tagID, err := xid.ParseID(req.ID)
	if err != nil {
		return postErrors.ErrInvalidTagID
	}

	// 验证标签是否存在
	_, err = s.tagRepo.GetByID(ctx, tagID)
	if err != nil {
		return err
	}

	// 软删除标签
	return s.tagRepo.Delete(ctx, tagID)
}

// ==================== 配置管理 ====================

// GetSite 获取站点配置
func (s *adminAPIService) GetSite(ctx context.Context) (*v1.SiteSettings, error) {
	// TODO: 从数据库或配置文件加载站点配置
	// 这里返回空实现
	return &v1.SiteSettings{}, nil
}

// UpdateSite 更新站点配置
func (s *adminAPIService) UpdateSite(ctx context.Context, req *v1.SiteSettings) (*v1.SiteSettings, error) {
	// TODO: 保存站点配置到数据库或配置文件
	// 这里返回空实现
	return req, nil
}

// GetProfile 获取个人配置
func (s *adminAPIService) GetProfile(ctx context.Context) (*v1.ProfileSettings, error) {
	// TODO: 从用户表加载个人配置
	// 这里返回空实现
	return &v1.ProfileSettings{}, nil
}

// UpdateProfile 更新个人配置
func (s *adminAPIService) UpdateProfile(ctx context.Context, req *v1.ProfileSettings) (*v1.ProfileSettings, error) {
	// TODO: 更新用户表的个人配置
	// 这里返回空实现
	return req, nil
}

// 辅助函数：解析分类ID
func parseCategoryID(idStr string) int64 {
	if idStr == "" {
		return 0
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

// checkPostSlugUnique 检查文章 slug 唯一性
func (s *adminAPIService) checkPostSlugUnique(ctx context.Context, slug string, excludeID int64) error {
	existingArticle, err := s.postRepo.GetBySlug(ctx, slug)
	if err != nil {
		// 如果是 NotFound 错误，说明 slug 可用
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, postErrors.ErrPostNotFound) {
			return nil
		}
		// 其他错误直接返回
		return err
	}

	// 如果找到记录但是是同一个实体（更新场景），则可以使用
	if excludeID > 0 && existingArticle != nil && existingArticle.ID == excludeID {
		return nil
	}

	// slug 已存在，直接报错
	return fmt.Errorf("slug '%s' already exists", slug)
}

// checkCategorySlugUnique 检查分类 slug 唯一性
func (s *adminAPIService) checkCategorySlugUnique(ctx context.Context, slug string, excludeID int64) error {
	existingCategory, err := s.categoryRepo.GetBySlug(ctx, slug)
	if err != nil {
		// 如果是 NotFound 错误，说明 slug 可用
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, postErrors.ErrCategoryNotFound) {
			return nil
		}
		// 其他错误直接返回
		return err
	}

	// 如果找到记录但是是同一个实体（更新场景），则可以使用
	if excludeID > 0 && existingCategory != nil && existingCategory.ID == excludeID {
		return nil
	}

	// slug 已存在，直接报错
	return fmt.Errorf("slug '%s' already exists", slug)
}

// checkTagSlugUnique 检查标签 slug 唯一性
func (s *adminAPIService) checkTagSlugUnique(ctx context.Context, slug string, excludeID int64) error {
	existingTag, err := s.tagRepo.GetBySlug(ctx, slug)
	if err != nil {
		// 如果是 NotFound 错误，说明 slug 可用
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, postErrors.ErrTagNotFound) {
			return nil
		}
		// 其他错误直接返回
		return err
	}

	// 如果找到记录但是是同一个实体（更新场景），则可以使用
	if excludeID > 0 && existingTag != nil && existingTag.ID == excludeID {
		return nil
	}

	// slug 已存在，直接报错
	return fmt.Errorf("slug '%s' already exists", slug)
}
