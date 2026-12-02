package migrations_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/team-loco/loco/api/db/dbtest"
	"github.com/team-loco/loco/api/migrations"
)

// Migration 00004's down used to leave builds/deployments/secrets audit indexes behind, so a
// later up failed with "builds_requested_by_audit_idx already exists".
func TestEventsMigrationDownThenUp(t *testing.T) {
	pool := dbtest.NewPool(t)
	ctx := t.Context()
	dbURL := pool.Config().ConnString()
	if err := downTo(ctx, dbURL, 3); err != nil {
		t.Fatalf("down to before events: %v", err)
	}
	if err := migrations.Up(ctx, dbURL); err != nil {
		t.Fatalf("up after down: %v", err)
	}
}

func downTo(ctx context.Context, databaseURL string, version int64) error {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		db,
		migrations.Files,
		goose.WithSessionLocker(locker),
	)
	if err != nil {
		return err
	}
	_, err = provider.DownTo(ctx, version)
	return err
}
