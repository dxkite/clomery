package backend

import (
	"context"
	"encoding/json"

	v1 "clomery/api/friend/v1"
	friendErrors "clomery/internal/modules/friend/errors"
	"clomery/internal/modules/friend/model"
	"clomery/internal/modules/friend/repository"
	"clomery/pkg/xid"
)

type adminAPIService struct {
	repo repository.FriendRepository
}

func NewAdminAPIService(repo repository.FriendRepository) v1.AdminAPIService {
	return &adminAPIService{repo: repo}
}

func (s *adminAPIService) ListFriendLinks(ctx context.Context) (*v1.FriendLinkList, error) {
	links, err := s.repo.List(ctx, false)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.FriendLink, 0, len(links))
	for _, link := range links {
		items = append(items, toDTO(link))
	}

	return &v1.FriendLinkList{
		Total: int64(len(items)),
		Items: items,
	}, nil
}

func (s *adminAPIService) CreateFriendLink(ctx context.Context, req *v1.CreateFriendLinkReq) (*v1.FriendLink, error) {
	tagsJSON := "[]"
	if len(req.Tags) > 0 {
		b, _ := json.Marshal(req.Tags)
		tagsJSON = string(b)
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	link := &model.FriendLink{
		ID:      xid.NewInt64(),
		Title:   req.Title,
		ImgURL:  req.ImgURL,
		Desc:    req.Desc,
		SiteURL: req.SiteURL,
		Tags:    tagsJSON,
		Weight:  req.Weight,
		Enabled: enabled,
	}

	if err := s.repo.Create(ctx, link); err != nil {
		return nil, err
	}

	return toDTO(link), nil
}

func (s *adminAPIService) UpdateFriendLink(ctx context.Context, req *v1.UpdateFriendLinkReq) (*v1.FriendLink, error) {
	id, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, friendErrors.ErrInvalidFriendLinkID
	}

	link, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		link.Title = req.Title
	}
	if req.ImgURL != "" {
		link.ImgURL = req.ImgURL
	}
	if req.Desc != "" {
		link.Desc = req.Desc
	}
	if req.SiteURL != "" {
		link.SiteURL = req.SiteURL
	}
	if req.Tags != nil {
		b, _ := json.Marshal(req.Tags)
		link.Tags = string(b)
	}
	if req.Weight != nil {
		link.Weight = *req.Weight
	}
	if req.Enabled != nil {
		link.Enabled = *req.Enabled
	}

	if err := s.repo.Update(ctx, link); err != nil {
		return nil, err
	}

	return toDTO(link), nil
}

func (s *adminAPIService) DeleteFriendLink(ctx context.Context, req *v1.DeleteFriendLinkReq) error {
	id, err := xid.ParseID(req.ID)
	if err != nil {
		return friendErrors.ErrInvalidFriendLinkID
	}

	_, err = s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}

func toDTO(link *model.FriendLink) *v1.FriendLink {
	dto := &v1.FriendLink{
		ID:      xid.FormatID(link.ID),
		Title:   link.Title,
		ImgURL:  link.ImgURL,
		Desc:    link.Desc,
		SiteURL: link.SiteURL,
		Weight:  link.Weight,
		Enabled: link.Enabled,
	}
	if link.Tags != "" {
		_ = json.Unmarshal([]byte(link.Tags), &dto.Tags)
	}
	return dto
}
