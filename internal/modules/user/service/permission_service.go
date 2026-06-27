package service

import (
	"context"
	v1 "clomery/api/user/v1"
	usererrors "clomery/internal/modules/user/errors"
	"clomery/internal/modules/user/model"
	"clomery/internal/modules/user/repository"
	"sync"
)

type PermissionService struct {
	m    map[string]*v1.Permission
	list []*v1.Permission
	repo repository.RoleRepository
	init sync.Once
}

func NewPermissionService(repo repository.RoleRepository) (*PermissionService, error) {
	s := &PermissionService{repo: repo, m: make(map[string]*v1.Permission)}
	permissions, err := repo.ListPermissions(context.TODO())
	if err != nil {
		return nil, err
	}
	for _, permission := range permissions {
		s.m[permission.Name] = &v1.Permission{
			DisplayName: permission.DisplayName,
			Name:        permission.Name,
		}
		s.list = append(s.list, &v1.Permission{
			DisplayName: permission.DisplayName,
			Name:        permission.Name,
		})
	}
	return s, nil
}

func (s *PermissionService) GetPermissionByName(ctx context.Context, name string) (*v1.Permission, error) {
	v, ok := s.m[name]
	if !ok {
		return nil, usererrors.ErrPermissionNotFound
	}
	return v, nil
}

func (s *PermissionService) ListPermissionByName(ctx context.Context, name []string) ([]*v1.Permission, error) {
	permission := make([]*v1.Permission, 0, len(name))
	for _, n := range name {
		p, err := s.GetPermissionByName(ctx, n)
		if err != nil {
			return nil, err
		}
		permission = append(permission, p)
	}
	return permission, nil
}

func (s *PermissionService) ListPermissions(ctx context.Context) ([]*v1.Permission, error) {
	return s.list, nil
}

func (s *PermissionService) SavePermissions(ctx context.Context, permissions []*v1.Permission) error {
	perms := make([]*model.Permission, 0, len(permissions))
	for _, permission := range permissions {
		perms = append(perms, &model.Permission{
			DisplayName: permission.DisplayName,
			Name:        permission.Name,
		})
	}
	return s.repo.SavePermission(ctx, perms)
}
