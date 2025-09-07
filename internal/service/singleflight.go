package service

import (
	"context"
	"feature-flags/internal/helpers"
	"feature-flags/internal/models"
	"fmt"

	"golang.org/x/sync/singleflight"
)

type SingleFlightFeatureFlagService struct {
	*FeatureFlagService
	group singleflight.Group
}

func NewSingleFlightFeatureFlagService(service *FeatureFlagService) *SingleFlightFeatureFlagService {
	return &SingleFlightFeatureFlagService{
		FeatureFlagService: service,
		group:              singleflight.Group{},
	}
}

func (s *SingleFlightFeatureFlagService) getFlag(ctx context.Context, flagName string) (*models.FeatureFlag, error) {
	key := "flag:" + flagName

	result, err, _ := s.group.Do(key, func() (interface{}, error) {
		return s.FeatureFlagService.getFlag(ctx, flagName)
	})

	if err != nil {
		return nil, err
	}

	return result.(*models.FeatureFlag), nil
}

func (s *SingleFlightFeatureFlagService) IsEnabled(ctx context.Context, userID, flagName string) (*models.CheckFlagResponse, error) {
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

func (s *SingleFlightFeatureFlagService) GetFlag(ctx context.Context, flagName string) (*models.FeatureFlag, error) {
	return s.getFlag(ctx, flagName)
}
