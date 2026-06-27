package frontend

import (
	"context"
	"encoding/json"

	v1 "clomery/api/friend/v1"
	"clomery/internal/modules/friend/model"
	"clomery/internal/modules/friend/repository"
	"clomery/pkg/xid"
)

type apiService struct {
	repo repository.FriendRepository
}

func NewAPIService(repo repository.FriendRepository) v1.APIService {
	return &apiService{repo: repo}
}

func (s *apiService) GetFriendList(ctx context.Context) (*v1.FriendLinkList, error) {
	links, err := s.repo.List(ctx, true)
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
