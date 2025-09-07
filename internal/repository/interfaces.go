package repository

import (
	"context"
	"errors"
	"feature-flags/internal/models"
	"time"
)

var (
	ErrFlagNotFound = errors.New("feature flag not found")
)

type FeatureFlagRepository interface {
	Create(ctx context.Context, flag models.FeatureFlag) (*models.FeatureFlag, error)
	GetByName(ctx context.Context, name string) (*models.FeatureFlag, error)
	Update(ctx context.Context, name string, flag models.FeatureFlag) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context) ([]models.FeatureFlag, error)
}

type CacheRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}
