package frontend

import (
	"context"
	"math"
	"math/rand"
	"sort"
	"time"

	v1 "clomery/api/post/v1"
	"clomery/internal/modules/post/errors"
	"clomery/internal/modules/post/model"
	"clomery/internal/modules/post/repository"
	"clomery/pkg/logx"
	"clomery/pkg/xid"
)

// globalRand Go 1.20+ 默认已全局自动 seed，直接使用包级 rand
var globalRand = rand.New(rand.NewSource(time.Now().UnixNano()))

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
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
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
			ID:          xid.FormatID(post.ID),
			Title:       post.Title,
			Slug:        post.Slug,
			Summary:     post.Summary,
			Image:       post.Image,
			Author:      post.Author,
			ViewCount:   post.ViewCount,
			Pinned:      post.Pinned,
			Lang:        post.Lang,
			HasPassword: post.Password != "",
		}

		if category != nil {
			dto.CategoryID = category.ID
			dto.CategoryName = category.Name
		}

		if post.PublishedAt != nil {
			dto.PublishedAt = post.PublishedAt.UTC().Format(time.RFC3339)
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

// GetCalendarData 获取日历组件所需数据（服务端组装 dateMap/heatmap/years）
func (s *apiService) GetCalendarData(ctx context.Context) (*v1.CalendarData, error) {
	posts, _, err := s.postRepo.List(ctx, &repository.PostFilter{
		Status: v1.PostStatusPublished,
		Limit:  10000,
	})
	if err != nil {
		return nil, err
	}

	dateMap := map[string][]*v1.CalendarPost{}
	heatmapMap := map[v1.HeatmapKey]int{}
	yearsSet := map[int]struct{}{}

	for _, post := range posts {
		if post.PublishedAt == nil {
			continue
		}
		t := post.PublishedAt.UTC()
		dateKey := t.Format("2006-01-02")
		year, month, day := t.Year(), int(t.Month())-1, t.Day()
		week := (day - 1) / 7
		if week > 3 {
			week = 3
		}

		dateMap[dateKey] = append(dateMap[dateKey], &v1.CalendarPost{
			ID:        xid.FormatID(post.ID),
			Slug:      post.Slug,
			Title:     post.Title,
			Published: t.Format(time.RFC3339),
		})

		key := v1.HeatmapKey{Year: year, Month: month, Week: week}
		heatmapMap[key]++
		yearsSet[year] = struct{}{}
	}

	heatmap := make([]*v1.HeatmapCell, 0, len(heatmapMap))
	for k, count := range heatmapMap {
		heatmap = append(heatmap, &v1.HeatmapCell{
			Year:  k.Year,
			Month: k.Month,
			Week:  k.Week,
			Count: count,
		})
	}

	years := make([]int, 0, len(yearsSet))
	for y := range yearsSet {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))

	return &v1.CalendarData{
		DateMap: dateMap,
		Heatmap: heatmap,
		Years:   years,
	}, nil
}

// GetRandomPosts 获取随机推荐文章（排除指定 ID）
func (s *apiService) GetRandomPosts(ctx context.Context, excludeIDs []string, count int) (*v1.GetRandomPostsResp, error) {
	posts, _, err := s.postRepo.List(ctx, &repository.PostFilter{
		Status: v1.PostStatusPublished,
		Limit:  1000,
	})
	if err != nil {
		return nil, err
	}

	excludeSet := map[int64]struct{}{}
	excludeSlugSet := map[string]struct{}{}
	for _, idStr := range excludeIDs {
		if id, err := xid.ParseID(idStr); err == nil {
			excludeSet[id] = struct{}{}
		} else {
			excludeSlugSet[idStr] = struct{}{}
		}
	}

	candidates := make([]*model.Post, 0, len(posts))
	for _, p := range posts {
		if _, excluded := excludeSet[p.ID]; excluded {
			continue
		}
		if _, excluded := excludeSlugSet[p.Slug]; excluded {
			continue
		}
		candidates = append(candidates, p)
	}

	globalRand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	if count > len(candidates) {
		count = len(candidates)
	}

	items := make([]*v1.RandomPost, 0, count)
	for _, post := range candidates[:count] {
		var categoryName string
		if post.CategoryID != nil {
			if cat, e := s.categoryRepo.GetByID(ctx, *post.CategoryID); e == nil {
				categoryName = cat.Name
			}
		}
		var publishedStr string
		if post.PublishedAt != nil {
			publishedStr = post.PublishedAt.UTC().Format(time.RFC3339)
		}
		items = append(items, &v1.RandomPost{
			ID:          xid.FormatID(post.ID),
			Slug:        post.Slug,
			Title:       post.Title,
			Summary:     post.Summary,
			Published:   publishedStr,
			Category:    categoryName,
			HasPassword: post.Password != "",
		})
	}

	return &v1.GetRandomPostsResp{Items: items}, nil
}

// GetPostDetail 获取文章详情（仅按 xid ID 查询）
func (s *apiService) GetPostDetail(ctx context.Context, req *v1.GetPostDetailReq) (*v1.GetPostDetailResp, error) {
	articleID, parseErr := xid.ParseID(req.ID)
	if parseErr != nil {
		return nil, errors.ErrPostNotFound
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

	tags, _ := s.postRepo.GetTagsByPostID(ctx, post.ID)

	dto := &v1.Post{
		ID:           xid.FormatID(post.ID),
		Title:        post.Title,
		Slug:         post.Slug,
		Content:      post.Content,
		Summary:      post.Summary,
		Image:        post.Image,
		Author:       post.Author,
		ViewCount:    post.ViewCount,
		Pinned:       post.Pinned,
		Lang:         post.Lang,
		HasPassword:  post.Password != "",
		Password:     post.Password,
		PasswordHint: post.PasswordHint,
	}

	if categoryModel != nil {
		dto.CategoryID = categoryModel.ID
		dto.CategoryName = categoryModel.Name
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

	post.ViewCount++
	if err := s.postRepo.Update(ctx, post); err != nil {
		logx.G(ctx).WithError(err).Warn("更新阅读量失败")
	}

	resp := &v1.GetPostDetailResp{
		Post:       dto,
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

	counts, err := s.categoryRepo.CountAllArticlesByCategory(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Category, 0, len(categories))
	for _, category := range categories {
		items = append(items, toCategory(category, counts[category.ID]))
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

	counts, err := s.tagRepo.CountAllArticlesByTag(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Tag, 0, len(tags))
	for _, tag := range tags {
		items = append(items, toTag(tag, counts[tag.ID]))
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
			PublishedAt: post.PublishedAt.UTC().Format(time.RFC3339),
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

// GetPostNeighbors 返回上下篇文章（按 pinned DESC, published_at DESC 排序）
func (s *apiService) GetPostNeighbors(ctx context.Context, id string) (*v1.GetPostNeighborsResp, error) {
	postID, err := xid.ParseID(id)
	if err != nil {
		return nil, errors.ErrPostNotFound
	}
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, errors.ErrPostNotFound
	}
	if post.Status != v1.PostStatusPublished {
		return nil, errors.ErrPostNotFound
	}

	prevPost, nextPost, err := s.postRepo.GetNeighbors(ctx, post.ID)
	if err != nil {
		return nil, err
	}

	resp := &v1.GetPostNeighborsResp{}
	if prevPost != nil {
		resp.Prev = neighborItem(prevPost)
	}
	if nextPost != nil {
		resp.Next = neighborItem(nextPost)
	}
	return resp, nil
}

func neighborItem(p *model.Post) *v1.PostNeighborItem {
	item := &v1.PostNeighborItem{
		ID:    xid.FormatID(p.ID),
		Title: p.Title,
		Slug:  p.Slug,
	}
	if p.PublishedAt != nil {
		item.PublishedAt = p.PublishedAt.UTC().Format(time.RFC3339)
	}
	return item
}

// GetPostRelated 返回相关文章（标签重叠 + 分类加成 + 时间新鲜度评分）
func (s *apiService) GetPostRelated(ctx context.Context, id string) (*v1.GetPostRelatedResp, error) {
	postID, err := xid.ParseID(id)
	if err != nil {
		return nil, errors.ErrPostNotFound
	}
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, errors.ErrPostNotFound
	}
	if post.Status != v1.PostStatusPublished {
		return nil, errors.ErrPostNotFound
	}

	// 当前文章标签 ID 集合
	currentTags, _ := s.postRepo.GetTagsByPostID(ctx, post.ID)
	currentTagSet := make(map[int64]bool, len(currentTags))
	for _, t := range currentTags {
		currentTagSet[t.ID] = true
	}

	// 候选文章（最近 100 篇，不含密码保护）
	candidates, err := s.postRepo.GetRelatedCandidates(ctx, post.ID, 100)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return &v1.GetPostRelatedResp{Items: []*v1.Post{}}, nil
	}

	// 批量获取候选文章的标签 ID
	ids := make([]int64, len(candidates))
	for i, c := range candidates {
		ids[i] = c.ID
	}
	tagIDsByPost, _ := s.postRepo.GetTagIDsByPostIDs(ctx, ids)

	type scored struct {
		post     *model.Post
		score    float64
		hasTag   bool
	}
	now := time.Now()
	list := make([]scored, 0, len(candidates))

	for _, c := range candidates {
		tagIDs := tagIDsByPost[c.ID]

		// Jaccard 标签重叠分
		shared := 0
		for _, tid := range tagIDs {
			if currentTagSet[tid] {
				shared++
			}
		}
		union := len(currentTagSet) + len(tagIDs) - shared
		var tagScore float64
		if union > 0 {
			tagScore = float64(shared) / float64(union) * 100
		}

		// 分类加成
		var categoryBonus float64
		if post.CategoryID != nil && c.CategoryID != nil && *post.CategoryID == *c.CategoryID {
			categoryBonus = 10
		}

		// 时间新鲜度：30 × exp(-ln2 × days / 180)
		var freshness float64
		if c.PublishedAt != nil {
			days := now.Sub(*c.PublishedAt).Hours() / 24
			freshness = 30 * math.Exp(-math.Ln2*days/180)
		}

		list = append(list, scored{
			post:   c,
			score:  tagScore + categoryBonus + freshness,
			hasTag: shared > 0,
		})
	}

	sort.Slice(list, func(i, j int) bool { return list[i].score > list[j].score })

	const maxRelated = 5
	items := make([]*v1.Post, 0, maxRelated)

	// 优先填入有标签重叠的
	for _, s := range list {
		if len(items) >= maxRelated {
			break
		}
		if s.hasTag {
			items = append(items, toPostItem(s.post))
		}
	}
	// 填充无标签重叠的
	for _, s := range list {
		if len(items) >= maxRelated {
			break
		}
		if !s.hasTag {
			items = append(items, toPostItem(s.post))
		}
	}

	return &v1.GetPostRelatedResp{Items: items}, nil
}

// toPostItem 将 Post 模型转换为轻量列表 DTO（不含 content）
func toPostItem(p *model.Post) *v1.Post {
	dto := &v1.Post{
		ID:          xid.FormatID(p.ID),
		Title:       p.Title,
		Slug:        p.Slug,
		Summary:     p.Summary,
		Image:       p.Image,
		Author:      p.Author,
		ViewCount:   p.ViewCount,
		Pinned:      p.Pinned,
		Lang:        p.Lang,
		HasPassword: p.Password != "",
	}
	if p.CategoryID != nil {
		dto.CategoryID = xid.FormatID(*p.CategoryID)
	}
	if p.PublishedAt != nil {
		dto.PublishedAt = p.PublishedAt.UTC().Format(time.RFC3339)
	}
	return dto
}

// GetPostBySlug 按 slug 获取文章详情
func (s *apiService) GetPostBySlug(ctx context.Context, req *v1.GetPostBySlugReq) (*v1.GetPostDetailResp, error) {
	post, err := s.postRepo.GetBySlug(ctx, req.Slug)
	if err != nil {
		return nil, errors.ErrPostNotFound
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

	tags, _ := s.postRepo.GetTagsByPostID(ctx, post.ID)

	dto := &v1.Post{
		ID:           xid.FormatID(post.ID),
		Title:        post.Title,
		Slug:         post.Slug,
		Content:      post.Content,
		Summary:      post.Summary,
		Image:        post.Image,
		Author:       post.Author,
		ViewCount:    post.ViewCount,
		Pinned:       post.Pinned,
		Lang:         post.Lang,
		HasPassword:  post.Password != "",
		Password:     post.Password,
		PasswordHint: post.PasswordHint,
	}

	if categoryModel != nil {
		dto.CategoryID = categoryModel.ID
		dto.CategoryName = categoryModel.Name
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

	post.ViewCount++
	if err := s.postRepo.Update(ctx, post); err != nil {
		logx.G(ctx).WithError(err).Warn("更新阅读量失败")
	}

	resp := &v1.GetPostDetailResp{
		Post:       dto,
		Extensions: map[string]any{},
	}
	resp, err = s.bus.GetPostDetailResp.Apply(ctx, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetPostNeighborsBySlug 按 slug 获取上下篇文章
func (s *apiService) GetPostNeighborsBySlug(ctx context.Context, req *v1.GetPostBySlugReq) (*v1.GetPostNeighborsResp, error) {
	post, err := s.postRepo.GetBySlug(ctx, req.Slug)
	if err != nil {
		return nil, errors.ErrPostNotFound
	}
	if post.Status != v1.PostStatusPublished {
		return nil, errors.ErrPostNotFound
	}

	prevPost, nextPost, err := s.postRepo.GetNeighbors(ctx, post.ID)
	if err != nil {
		return nil, err
	}

	resp := &v1.GetPostNeighborsResp{}
	if prevPost != nil {
		resp.Prev = neighborItem(prevPost)
	}
	if nextPost != nil {
		resp.Next = neighborItem(nextPost)
	}
	return resp, nil
}

// GetPostRelatedBySlug 按 slug 获取相关文章
func (s *apiService) GetPostRelatedBySlug(ctx context.Context, req *v1.GetPostBySlugReq) (*v1.GetPostRelatedResp, error) {
	post, err := s.postRepo.GetBySlug(ctx, req.Slug)
	if err != nil {
		return nil, errors.ErrPostNotFound
	}
	if post.Status != v1.PostStatusPublished {
		return nil, errors.ErrPostNotFound
	}
	return s.GetPostRelated(ctx, xid.FormatID(post.ID))
}

// GetPostsForLlms 批量全量获取已发布文章（含分类名、标签），用于 llms.txt 导出
func (s *apiService) GetPostsForLlms(ctx context.Context) ([]*v1.Post, error) {
	// 预加载全量分类和标签，避免 N+1 查询
	allCategories, _ := s.categoryRepo.List(ctx)
	catMap := make(map[int64]*model.Category, len(allCategories))
	for _, c := range allCategories {
		catMap[c.ID] = c
	}

	allTags, _ := s.tagRepo.List(ctx)
	tagMap := make(map[int64]*model.Tag, len(allTags))
	for _, t := range allTags {
		tagMap[t.ID] = t
	}

	const batchSize = 100
	var all []*v1.Post
	offset := 0
	for {
		batch, total, err := s.postRepo.List(ctx, &repository.PostFilter{
			Status: v1.PostStatusPublished,
			Sort:   "published_at",
			Order:  "desc",
			Limit:  batchSize,
			Offset: offset,
		})
		if err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			break
		}

		ids := make([]int64, len(batch))
		for i, p := range batch {
			ids[i] = p.ID
		}
		tagIDsByPost, _ := s.postRepo.GetTagIDsByPostIDs(ctx, ids)

		for _, p := range batch {
			dto := &v1.Post{
				ID:          xid.FormatID(p.ID),
				Title:       p.Title,
				Slug:        p.Slug,
				Summary:     p.Summary,
				Author:      p.Author,
				HasPassword: p.Password != "",
			}
			if p.PublishedAt != nil {
				dto.PublishedAt = p.PublishedAt.UTC().Format(time.RFC3339)
			}
			if p.CategoryID != nil {
				if cat := catMap[*p.CategoryID]; cat != nil {
					dto.CategoryID = xid.FormatID(cat.ID)
					dto.CategoryName = cat.Name
				}
			}
			if tagIDs := tagIDsByPost[p.ID]; len(tagIDs) > 0 {
				dto.Tags = make([]v1.Tag, 0, len(tagIDs))
				for _, tid := range tagIDs {
					if tag := tagMap[tid]; tag != nil {
						dto.Tags = append(dto.Tags, v1.Tag{
							ID:   xid.FormatID(tag.ID),
							Name: tag.Name,
							Slug: tag.Slug,
						})
					}
				}
			}
			all = append(all, dto)
		}

		offset += len(batch)
		if int64(offset) >= total {
			break
		}
	}
	return all, nil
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
