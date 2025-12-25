package database

import (
	"database/sql"
	"fmt"
)

// Migrate runs all database migrations
func Migrate(db *sql.DB) error {
	migrations := []string{
		createUsersTable,
		createCognitiveProfilesTable,
		createInteractionsTable,
		createSessionMetricsTable,
		createRePromptMetricsTable,
		createIndexes,
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("failed to run migration %d: %w", i+1, err)
		}
	}

	return nil
}

const createUsersTable = `
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);`

const createCognitiveProfilesTable = `
CREATE TABLE IF NOT EXISTS cognitive_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    length_preference VARCHAR(10) DEFAULT 'medium' CHECK (length_preference IN ('short', 'medium', 'long')),
    structure_preference VARCHAR(10) DEFAULT 'mixed' CHECK (structure_preference IN ('bullets', 'prose', 'mixed')),
    length_confidence DECIMAL(3,2) DEFAULT 0.0 CHECK (length_confidence >= 0.0 AND length_confidence <= 1.0),
    structure_confidence DECIMAL(3,2) DEFAULT 0.0 CHECK (structure_confidence >= 0.0 AND structure_confidence <= 1.0),
    interaction_count INTEGER DEFAULT 0,
    last_updated TIMESTAMP DEFAULT NOW(),
    created_at TIMESTAMP DEFAULT NOW()
);`

const createInteractionsTable = `
CREATE TABLE IF NOT EXISTS interactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    original_prompt TEXT NOT NULL,
    adapted_prompt TEXT NOT NULL,
    response TEXT NOT NULL,
    user_feedback TEXT,
    feedback_type VARCHAR(20) CHECK (feedback_type IN ('length', 'structure', 'clarity')),
    response_time INTEGER, -- milliseconds
    created_at TIMESTAMP DEFAULT NOW()
);`

const createIndexes = `
CREATE INDEX IF NOT EXISTS idx_interactions_user_id_created_at ON interactions(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_cognitive_profiles_user_id ON cognitive_profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_session_metrics_user_id_session_id ON session_metrics(user_id, session_id);
CREATE INDEX IF NOT EXISTS idx_session_metrics_start_time ON session_metrics(start_time);
CREATE INDEX IF NOT EXISTS idx_re_prompt_metrics_user_id ON re_prompt_metrics(user_id);
CREATE INDEX IF NOT EXISTS idx_re_prompt_metrics_session_id ON re_prompt_metrics(session_id);
CREATE INDEX IF NOT EXISTS idx_re_prompt_metrics_created_at ON re_prompt_metrics(created_at);
CREATE INDEX IF NOT EXISTS idx_re_prompt_metrics_feedback_type ON re_prompt_metrics(feedback_type);`

const createSessionMetricsTable = `
CREATE TABLE IF NOT EXISTS session_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id VARCHAR(255) NOT NULL,
    total_interactions INTEGER DEFAULT 0,
    re_prompt_count INTEGER DEFAULT 0,
    re_prompt_rate DECIMAL(5,4) DEFAULT 0.0 CHECK (re_prompt_rate >= 0.0 AND re_prompt_rate <= 1.0),
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, session_id)
);`

const createRePromptMetricsTable = `
CREATE TABLE IF NOT EXISTS re_prompt_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    interaction_id UUID NOT NULL REFERENCES interactions(id) ON DELETE CASCADE,
    session_id VARCHAR(255) NOT NULL,
    feedback_type VARCHAR(20) NOT NULL CHECK (feedback_type IN ('length', 'structure', 'clarity')),
    feedback_text TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);`