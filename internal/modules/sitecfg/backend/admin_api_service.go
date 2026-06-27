package backend

import (
	"context"
	"encoding/json"
	"sync"

	v1 "clomery/api/sitecfg/v1"
	sitecfgErrors "clomery/internal/modules/sitecfg/errors"
	"clomery/internal/modules/sitecfg/repository"
)

type adminAPIService struct {
	repo  repository.SiteConfigRepository
	mu    sync.RWMutex
	cache map[string]any
}

func NewAdminAPIService(repo repository.SiteConfigRepository) v1.AdminAPIService {
	return &adminAPIService{
		repo:  repo,
		cache: make(map[string]any),
	}
}

func (s *adminAPIService) GetConfig(ctx context.Context, key string) (*v1.ConfigEntry, error) {
	s.mu.RLock()
	if val, ok := s.cache[key]; ok {
		s.mu.RUnlock()
		return &v1.ConfigEntry{Key: key, Value: val}, nil
	}
	s.mu.RUnlock()

	cfg, err := s.repo.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var val any
	if err := json.Unmarshal([]byte(cfg.Value), &val); err != nil {
		val = cfg.Value
	}

	s.mu.Lock()
	s.cache[key] = val
	s.mu.Unlock()

	return &v1.ConfigEntry{Key: key, Value: val}, nil
}

func (s *adminAPIService) GetAllConfig(ctx context.Context) (*v1.ConfigMap, error) {
	cfgs, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[string]any, len(cfgs))
	for _, cfg := range cfgs {
		var val any
		if err := json.Unmarshal([]byte(cfg.Value), &val); err != nil {
			val = cfg.Value
		}
		result[cfg.Key] = val
	}

	s.mu.Lock()
	for k, v := range result {
		s.cache[k] = v
	}
	s.mu.Unlock()

	return &v1.ConfigMap{Items: result}, nil
}

func (s *adminAPIService) SetConfig(ctx context.Context, req *v1.SetConfigReq) (*v1.ConfigEntry, error) {
	b, err := json.Marshal(req.Value)
	if err != nil {
		return nil, sitecfgErrors.ErrConfigNotFound
	}

	if err := s.repo.Set(ctx, req.Key, string(b)); err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.cache[req.Key] = req.Value
	s.mu.Unlock()

	return &v1.ConfigEntry{Key: req.Key, Value: req.Value}, nil
}
