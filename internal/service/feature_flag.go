package service

import (
	"context"
	"encoding/json"
	"feature-flags/internal/helpers"
	"feature-flags/internal/models"
	"feature-flags/internal/repository"
	"fmt"
	"time"
)

type FeatureFlagService struct {
	flagRepo  repository.FeatureFlagRepository
	cacheRepo repository.CacheRepository
}

func NewFeatureFlagService(
	flagRepo repository.FeatureFlagRepository,
	cacheRepo repository.CacheRepository,
) *FeatureFlagService {
	return &FeatureFlagService{
		flagRepo:  flagRepo,
		cacheRepo: cacheRepo,
	}
}

func (s *FeatureFlagService) CreateFlag(ctx context.Context, req models.CreateFlagRequest) (*models.FeatureFlag, error) {
	flag := models.FeatureFlag{
		Name:        req.Name,
		Description: req.Description,
		Enabled:     req.Enabled,
		Percentage:  req.Percentage,
	}

	if err := flag.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	created, err := s.flagRepo.Create(ctx, flag)
	if err != nil {
		return nil, fmt.Errorf("failed to create flag: %w", err)
	}

	s.invalidateCache(ctx, req.Name)

	return created, nil
}

func (s *FeatureFlagService) IsEnabled(ctx context.Context, userID, flagName string) (*models.CheckFlagResponse, error) {
	flag, err := s.getFlag(ctx, flagName)
	if err != nil {
		return &models.CheckFlagResponse{
			Enabled: false,
			Flag:    flagName,
			UserID:  userID,
			Reason:  "flag not found",
		}, err
	}

	if !flag.Enabled {
		return &models.CheckFlagResponse{
			Enabled: false,
			Flag:    flagName,
			UserID:  userID,
			Reason:  "flag globally disabled",
		}, nil
	}

	if flag.Percentage >= 1.0 {
		return &models.CheckFlagResponse{
			Enabled: true,
			Flag:    flagName,
			UserID:  userID,
			Reason:  "100% rollout",
		}, nil
	}

	if flag.Percentage <= 0.0 {
		return &models.CheckFlagResponse{
			Enabled: false,
			Flag:    flagName,
			UserID:  userID,
			Reason:  "0% rollout",
		}, nil
	}

	userHash := helpers.CalculateUserHash(userID, flagName)
	enabled := userHash < flag.Percentage

	reason := fmt.Sprintf("user hash %.4f, threshold %.4f", userHash, flag.Percentage)

	return &models.CheckFlagResponse{
		Enabled: enabled,
		Flag:    flagName,
		UserID:  userID,
		Reason:  reason,
	}, nil
}

func (s *FeatureFlagService) getFlag(ctx context.Context, flagName string) (*models.FeatureFlag, error) {
	cacheKey := fmt.Sprintf("flag:%s", flagName)

	cached, err := s.cacheRepo.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var flag models.FeatureFlag
		if err := json.Unmarshal([]byte(cached), &flag); err == nil {
			return &flag, nil
		}
	}

	flag, err := s.flagRepo.GetByName(ctx, flagName)
	if err != nil {
		return nil, fmt.Errorf("failed to get flag from repository: %w", err)
	}

	flagData, _ := json.Marshal(flag)
	if err := s.cacheRepo.Set(ctx, cacheKey, string(flagData), 100*time.Second); err != nil {
		fmt.Printf("Warning: failed to cache flag %s: %v\n", flagName, err)
	}

	return flag, nil
}

func (s *FeatureFlagService) invalidateCache(ctx context.Context, flagName string) {
	cacheKey := fmt.Sprintf("flag:%s", flagName)
	s.cacheRepo.Delete(ctx, cacheKey)
}

func (s *FeatureFlagService) UpdateFlag(ctx context.Context, flagName string, req models.CreateFlagRequest) error {
	flag := models.FeatureFlag{
		Name:        req.Name,
		Description: req.Description,
		Enabled:     req.Enabled,
		Percentage:  req.Percentage,
	}

	if err := flag.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	if err := s.flagRepo.Update(ctx, flagName, flag); err != nil {
		return fmt.Errorf("failed to update flag: %w", err)
	}

	s.invalidateCache(ctx, flagName)
	return nil
}

func (s *FeatureFlagService) GetFlag(ctx context.Context, flagName string) (*models.FeatureFlag, error) {
	return s.getFlag(ctx, flagName)
}

func (s *FeatureFlagService) ListFlags(ctx context.Context) ([]models.FeatureFlag, error) {
	return s.flagRepo.List(ctx)
}

func (s *FeatureFlagService) DeleteFlag(ctx context.Context, flagName string) error {
	if err := s.flagRepo.Delete(ctx, flagName); err != nil {
		return fmt.Errorf("failed to delete flag: %w", err)
	}

	s.invalidateCache(ctx, flagName)
	return nil
}
