package database

import (
	"context"
	"strings"
)

// preserving in memory demo when database_url is empty. When url present, it connects and applies migrations.
// failures are returned to startup so an app does not silently run without lasting. A nil database handle means callers keep using their in memory stores
func OpenConfigured(ctx context.Context, databaseURL string) (*Postgres, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, nil
	}
	return Open(ctx, databaseURL)
}
