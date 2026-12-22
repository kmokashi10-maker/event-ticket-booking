package service

import (
	"context"
	"time"
)

type HealthRepository interface {
	CheckConnection(ctx context.Context) error
}

type HealthService struct {
	repository HealthRepository
}

func NewHealthService(repo HealthRepository) *HealthService {
	return &HealthService{
		repository: repo,
	}
}

func (s *HealthService) CheckDatabase(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.repository.CheckConnection(ctx)
}
