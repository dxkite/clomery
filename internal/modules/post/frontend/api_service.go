package frontend

import (
	"context"
	"time"

	v1 "clomery/api/post/v1"
	"clomery/internal/modules/post/errors"
	"clomery/internal/modules/post/repository"
	"clomery/pkg/logx"
	"clomery/pkg/xid"
)

// apiService 前台展示服务实现
type apiService struct {
	postRepo  repository.PostRepository
	categoryRepo repository.CategoryRepository
	tagRepo      repository.TagRepository
	bus          *v1.PostBus
}

// NewAPIService 创建前台展示服务
func NewAPIService(
	bus *v1.PostBus,
	postRepo repository.PostRepository,
	categoryRepo repository.CategoryRepository,
	tagRepo repository.TagRepository,
) v1.APIService {
	svr := &apiService{
		postRepo:  postRepo,
		categoryRepo: categoryRepo,
		tagRepo:      tagRepo,
		bus:          bus,
	}
	svr.initBus(bus)
	return svr
}

// GetPostList 获取文章列表（仅返回已发布文章）
func (s *apiService) GetPostList(ctx context.Context, req *v1.GetPostListReq) (*v1.PostList, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	filter := &repository.PostFilter{
		Status: v1.PostStatusPublished,
		Search: req.Search,
		Offset: offset,
		Limit:  pageSize,
		Sort:   req.Sort,
		Order:  req.Order,
	}

	if req.CategoryID != "" {
		categoryID, err := xid.ParseID(req.CategoryID)
		if err == nil {
			filter.CategoryID = categoryID
		}
	}

	if req.TagID != "" {
		tagID, err := xid.ParseID(req.TagID)
		if err == nil {
			filter.TagIDs = []int64{tagID}
		}
	}

	posts, total, err := s.postRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Post, 0, len(posts))
	for _, post := range posts {
		var category *v1.Category
		if post.CategoryID != nil {
			if cat, err := s.categoryRepo.GetByID(ctx, *post.CategoryID); err == nil {
				category = &v1.Category{
					ID:   xid.FormatID(cat.ID),
					Name: cat.Name,
					Slug: cat.Slug,
				}
			}
		}

		tags, _ := s.postRepo.GetTagsByPostID(ctx, post.ID)

		dto := &v1.Post{
			ID:        xid.FormatID(post.ID),
			Title:     post.Title,
			Slug:      post.Slug,
			Summary:   post.Summary,
			Image:     post.Image,
			Author:    post.Author,
			ViewCount: post.ViewCount,
		}

		if category != nil {
			dto.CategoryID = category.ID
			dto.CategoryName = category.Name
		}

		if post.PublishedAt != nil {
			dto.PublishedAt = post.PublishedAt.Format("2006-01-02 15:04:05")
		}

		if len(tags) > 0 {
			dto.Tags = make([]v1.Tag, 0, len(tags))
			for _, tag := range tags {
				dto.Tags = append(dto.Tags, v1.Tag{
					ID:   xid.FormatID(tag.ID),
					Name: tag.Name,
					Slug: tag.Slug,
				})
			}
		}

		items = append(items, dto)
	}

	return &v1.PostList{
		Total: total,
		Items: items,
	}, nil
}

// GetPostDetail 获取文章详情（包含完整内容）
func (s *apiService) GetPostDetail(ctx context.Context, req *v1.GetPostDetailReq) (*v1.GetPostDetailResp, error) {
	articleID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, errors.ErrInvalidPostID
	}

	post, err := s.postRepo.GetByID(ctx, articleID)
	if err != nil {
		return nil, err
	}

	if post.Status != v1.PostStatusPublished {
		return nil, errors.ErrPostNotFound
	}

	var categoryModel *v1.Category
	if post.CategoryID != nil {
		if cat, err := s.categoryRepo.GetByID(ctx, *post.CategoryID); err == nil {
			categoryModel = &v1.Category{
				ID:   xid.FormatID(cat.ID),
				Name: cat.Name,
				Slug: cat.Slug,
			}
		}
	}

	tags, _ := s.postRepo.GetTagsByPostID(ctx, articleID)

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

	if categoryModel != nil {
		dto.CategoryID = categoryModel.ID
		dto.CategoryName = categoryModel.Name
	}

	if post.PublishedAt != nil {
		dto.PublishedAt = post.PublishedAt.Format("2006-01-02 15:04:05")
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

	post.ViewCount++
	if err := s.postRepo.Update(ctx, post); err != nil {
		logx.G(ctx).WithError(err).Warn("更新阅读量失败")
	}

	resp := &v1.GetPostDetailResp{
		Post:    dto,
		Extensions: map[string]any{},
	}

	resp, err = s.bus.GetPostDetailResp.Apply(ctx, resp)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetCategoryList 获取分类列表（含文章数统计）
func (s *apiService) GetCategoryList(ctx context.Context) (*v1.CategoryList, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Category, 0, len(categories))
	for _, category := range categories {
		count, _ := s.categoryRepo.CountArticlesByCategory(ctx, category.ID)
		items = append(items, toCategory(category, count))
	}

	return &v1.CategoryList{
		Total: int64(len(items)),
		Items: items,
	}, nil
}

// GetTagList 获取标签列表（含文章数统计）
func (s *apiService) GetTagList(ctx context.Context) (*v1.TagList, error) {
	tags, err := s.tagRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Tag, 0, len(tags))
	for _, tag := range tags {
		count, _ := s.tagRepo.CountArticlesByTag(ctx, tag.ID)
		items = append(items, toTag(tag, count))
	}

	return &v1.TagList{
		Total: int64(len(items)),
		Items: items,
	}, nil
}

// GetArchiveList 获取归档列表（按月份归档）
func (s *apiService) GetArchiveList(ctx context.Context) (*v1.ArchiveList, error) {
	filter := &repository.PostFilter{
		Status: v1.PostStatusPublished,
		Sort:   "published_at",
		Order:  "desc",
		Limit:  1000,
	}

	posts, _, err := s.postRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	archiveMap := make(map[string]*v1.Archive)
	archiveKeys := make([]string, 0)

	for _, post := range posts {
		if post.PublishedAt == nil {
			continue
		}

		year := post.PublishedAt.Year()
		month := int(post.PublishedAt.Month())
		key := post.PublishedAt.Format("2006-01")

		archive, exists := archiveMap[key]
		if !exists {
			archive = &v1.Archive{
				Year:     year,
				Month:    month,
				Count:    0,
				Articles: make([]*v1.ArchiveArticle, 0),
			}
			archiveMap[key] = archive
			archiveKeys = append(archiveKeys, key)
		}

		archive.Count++
		archive.Articles = append(archive.Articles, &v1.ArchiveArticle{
			ID:          xid.FormatID(post.ID),
			Title:       post.Title,
			Slug:        post.Slug,
			PublishedAt: post.PublishedAt.Format("2006-01-02"),
		})
	}

	items := make([]*v1.Archive, 0, len(archiveKeys))
	for _, key := range archiveKeys {
		items = append(items, archiveMap[key])
	}

	return &v1.ArchiveList{
		Items: items,
	}, nil
}

func (m *apiService) initBus(bus *v1.PostBus) error {

	bus.GetPostDetailResp.Subscribe(func(ctx context.Context, data *v1.GetPostDetailResp) error {
		logx.G(ctx).WithField("data", data).Info("GetPostDetail Event")
		return nil
	})

	bus.GetPostDetailResp.AddFilter(func(ctx context.Context, data *v1.GetPostDetailResp) (*v1.GetPostDetailResp, error) {
		data.Extensions["date"] = time.Now().Format(time.RFC3339)
		logx.G(ctx).WithField("data", data).Info("GetPostDetail Filter")
		return data, nil
	})

	return nil
}
