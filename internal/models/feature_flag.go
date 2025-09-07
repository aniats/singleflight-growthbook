package models

import (
	"errors"
	"fmt"
	"time"
)

type FeatureFlag struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name" binding:"required"`
	Description string    `json:"description" db:"description"`
	Enabled     bool      `json:"enabled" db:"enabled"`
	Percentage  float64   `json:"percentage" db:"percentage"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

func (f *FeatureFlag) Validate() error {
	if f.Name == "" {
		return errors.New("name is required")
	}

	if len(f.Name) > 255 {
		return errors.New("name too long (max 255 characters)")
	}

	if f.Percentage < 0.0 || f.Percentage > 1.0 {
		return errors.New("percentage must be between 0.0 and 1.0")
	}

	return nil
}

type CreateFlagRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=255"`
	Description string  `json:"description" binding:"max=1000"`
	Enabled     bool    `json:"enabled"`
	Percentage  float64 `json:"percentage" binding:"min=0,max=1"`
}

type CheckFlagRequest struct {
	UserID string `json:"user_id" binding:"required,min=1"`
	Flag   string `json:"flag" binding:"required,min=1"`
}

type CheckFlagResponse struct {
	Enabled bool   `json:"enabled"`
	Flag    string `json:"flag"`
	UserID  string `json:"user_id"`
	Reason  string `json:"reason,omitempty"`
}

func (f *FeatureFlag) String() string {
	return fmt.Sprintf("FeatureFlag{Name: %s, Enabled: %t, Percentage: %.2f}",
		f.Name, f.Enabled, f.Percentage)
}
