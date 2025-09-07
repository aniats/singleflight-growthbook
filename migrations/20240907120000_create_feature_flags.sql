-- +goose Up
CREATE TABLE feature_flags (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT false,
    percentage DECIMAL(5,4) NOT NULL DEFAULT 0.0 CHECK (percentage >= 0.0 AND percentage <= 1.0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_feature_flags_name ON feature_flags(name);
CREATE INDEX idx_feature_flags_enabled ON feature_flags(enabled);

INSERT INTO feature_flags (name, description, enabled, percentage) VALUES
    ('new-ui', 'New user interface rollout', true, 0.1),
    ('advanced-analytics', 'Advanced analytics features', false, 0.0),
    ('beta-features', 'Beta features for power users', true, 0.05);

-- +goose Down
DROP INDEX IF EXISTS idx_feature_flags_enabled;
DROP INDEX IF EXISTS idx_feature_flags_name;
DROP TABLE IF EXISTS feature_flags;