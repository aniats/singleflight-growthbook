package repository

import (
	"context"
	"database/sql"
	"errors"
	"feature-flags/internal/models"

	"github.com/jmoiron/sqlx"
)

type PostgresFeatureFlagRepository struct {
	db *sqlx.DB
}

func NewPostgresFeatureFlagRepository(db *sqlx.DB) *PostgresFeatureFlagRepository {
	return &PostgresFeatureFlagRepository{db: db}
}

func (r *PostgresFeatureFlagRepository) Create(ctx context.Context, flag models.FeatureFlag) (*models.FeatureFlag, error) {
	query := `
		INSERT INTO feature_flags (name, description, enabled, percentage, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, name, description, enabled, percentage, created_at, updated_at`

	var created models.FeatureFlag
	err := r.db.QueryRowxContext(ctx, query,
		flag.Name, flag.Description, flag.Enabled, flag.Percentage).
		StructScan(&created)

	if err != nil {
		return nil, err
	}

	return &created, nil
}

func (r *PostgresFeatureFlagRepository) GetByName(ctx context.Context, name string) (*models.FeatureFlag, error) {
	query := `
		SELECT id, name, description, enabled, percentage, created_at, updated_at
		FROM feature_flags
		WHERE name = $1`

	var flag models.FeatureFlag
	err := r.db.GetContext(ctx, &flag, query, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFlagNotFound
		}
		return nil, err
	}

	return &flag, nil
}

func (r *PostgresFeatureFlagRepository) Update(ctx context.Context, name string, flag models.FeatureFlag) error {
	query := `
		UPDATE feature_flags 
		SET description = $1, enabled = $2, percentage = $3, updated_at = NOW()
		WHERE name = $4`

	result, err := r.db.ExecContext(ctx, query,
		flag.Description, flag.Enabled, flag.Percentage, name)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrFlagNotFound
	}

	return nil
}

func (r *PostgresFeatureFlagRepository) Delete(ctx context.Context, name string) error {
	query := `DELETE FROM feature_flags WHERE name = $1`

	result, err := r.db.ExecContext(ctx, query, name)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrFlagNotFound
	}

	return nil
}

func (r *PostgresFeatureFlagRepository) List(ctx context.Context) ([]models.FeatureFlag, error) {
	query := `
		SELECT id, name, description, enabled, percentage, created_at, updated_at
		FROM feature_flags
		ORDER BY created_at DESC`

	var flags []models.FeatureFlag
	err := r.db.SelectContext(ctx, &flags, query)
	if err != nil {
		return nil, err
	}

	return flags, nil
}
