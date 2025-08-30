package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/oauth2"
	_ "time"
)

// MondayItem represents a simplified item from a Monday board.
// This is needed for the InsertItem function.
type MondayItem struct {
	ID   int64  `json:"id,string"`
	Name string `json:"name"`
}

// Database holds the connection pool.
type Database struct {
	db *sql.DB
}

// NewDatabase creates and returns a new Database instance.
func NewDatabase(connStr string) (*Database, error) {
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open db connection: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}
	return &Database{db: db}, nil
}

func (d *Database) Close() {
	d.db.Close()
}

// CreateItemsTable creates the 'monday_items' table if it doesn't exist.
func (d *Database) CreateItemsTable(ctx context.Context) error {
	query := `
    CREATE TABLE IF NOT EXISTS monday_items (
        item_id BIGINT PRIMARY KEY,
        name TEXT NOT NULL,
        synced_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
    );`
	_, err := d.db.ExecContext(ctx, query)
	return err
}

// InsertItem adds a new item from Monday.com into our database.
// It uses an "UPSERT" (ON CONFLICT) to either insert a new item or update an existing one.
func (d *Database) InsertItem(ctx context.Context, item MondayItem) (int64, error) {
	query := `
    INSERT INTO monday_items (item_id, name, synced_at)
    VALUES ($1, $2, NOW())
    ON CONFLICT (item_id) DO UPDATE SET
        name = EXCLUDED.name,
        synced_at = NOW()
    RETURNING item_id;`

	var insertedID int64
	err := d.db.QueryRowContext(ctx, query, item.ID, item.Name).Scan(&insertedID)
	if err != nil {
		return 0, fmt.Errorf("failed to insert/update item: %w", err)
	}
	return insertedID, nil
}

// --- Token Storage Functions ---

// CreateAuthTokenTable creates the 'auth_tokens' table for storing the OAuth token.
func (d *Database) CreateAuthTokenTable(ctx context.Context) error {
	query := `
    CREATE TABLE IF NOT EXISTS auth_tokens (
        id INT PRIMARY KEY,
        access_token TEXT NOT NULL,
        token_type TEXT NOT NULL,
        refresh_token TEXT NOT NULL,
        expiry TIMESTAMP WITH TIME ZONE NOT NULL
    );`
	_, err := d.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to create auth_tokens table: %w", err)
	}
	return nil
}

// StoreToken saves or updates the OAuth token in the database.
// We use a fixed ID of 1 because we're only storing one token for the whole app.
func (d *Database) StoreToken(ctx context.Context, token *oauth2.Token) error {
	query := `
    INSERT INTO auth_tokens (id, access_token, token_type, refresh_token, expiry)
    VALUES (1, $1, $2, $3, $4)
    ON CONFLICT (id) DO UPDATE SET
        access_token = EXCLUDED.access_token,
        token_type = EXCLUDED.token_type,
        refresh_token = EXCLUDED.refresh_token,
        expiry = EXCLUDED.expiry;`

	_, err := d.db.ExecContext(ctx, query, token.AccessToken, token.TokenType, token.RefreshToken, token.Expiry)
	if err != nil {
		return fmt.Errorf("failed to store token: %w", err)
	}
	return nil
}

// GetToken retrieves the stored OAuth token from the database.
func (d *Database) GetToken(ctx context.Context) (*oauth2.Token, error) {
	query := `SELECT access_token, token_type, refresh_token, expiry FROM auth_tokens WHERE id = 1;`

	var token oauth2.Token
	row := d.db.QueryRowContext(ctx, query)

	err := row.Scan(&token.AccessToken, &token.TokenType, &token.RefreshToken, &token.Expiry)
	if err != nil {
		// If no token is found, it's not an error, just means we need to authenticate.
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get token from db: %w", err)
	}

	return &token, nil
}
