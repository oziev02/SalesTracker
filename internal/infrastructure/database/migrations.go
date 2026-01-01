package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

// Migrate runs database migrations
func Migrate(db *sqlx.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS items (
		id SERIAL PRIMARY KEY,
		type VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense')),
		amount DECIMAL(15, 2) NOT NULL CHECK (amount >= 0),
		date DATE NOT NULL,
		category VARCHAR(100) NOT NULL,
		notes TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_items_date ON items(date);
	CREATE INDEX IF NOT EXISTS idx_items_type ON items(type);
	CREATE INDEX IF NOT EXISTS idx_items_category ON items(category);
	CREATE INDEX IF NOT EXISTS idx_items_date_type ON items(date, type);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	// Create trigger to update updated_at timestamp
	trigger := `
	CREATE OR REPLACE FUNCTION update_updated_at_column()
	RETURNS TRIGGER AS $$
	BEGIN
		NEW.updated_at = CURRENT_TIMESTAMP;
		RETURN NEW;
	END;
	$$ language 'plpgsql';

	DROP TRIGGER IF EXISTS update_items_updated_at ON items;
	CREATE TRIGGER update_items_updated_at
		BEFORE UPDATE ON items
		FOR EACH ROW
		EXECUTE FUNCTION update_updated_at_column();
	`

	_, err = db.Exec(trigger)
	if err != nil {
		return fmt.Errorf("failed to create trigger: %w", err)
	}

	return nil
}

