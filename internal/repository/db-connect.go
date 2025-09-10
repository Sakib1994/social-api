package repository

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func NewDBConnection(dbPath string, ddl string, ctx context.Context) (*Queries, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Optional: test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if _, err = db.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		return nil, fmt.Errorf("Failed to enable wal mode: %w", err)
		// log.Fatalf("Failed to enable wal mode: %v", err)
	}
	// create tables
	// if _, err := db.ExecContext(ctx, ddl); err != nil {
	// 	if err.Error() != table users already exists {
	// 		return nil, err
	// 	}
	// 	return nil, fmt.Errorf("Failed to create tables in the database: %w", err)
	// }

	return New(db), nil
}
