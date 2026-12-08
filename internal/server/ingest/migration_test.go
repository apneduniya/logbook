package ingest_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/apneduniya/logbook/internal/server/ingest"
	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/storetest"
)

// TestMigration00011 pins migration 00011 on rows the rollup wrote before
// it. Up keeps every row and second without rewriting the table, and
// rebuild-rollups then fills in the operating system and imported flag from
// the stored heartbeats. Down merges the rows that differ only by operating
// system, so the old server's upserts on the old key work again.
func TestMigration00011(t *testing.T) {
	p := storetest.NewPartial(t, 10)
	st := p.Store
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := st.Pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	// Received heartbeats on Linux at 09:00:00 and 09:01:00, imported ones on
	// macOS at 09:00:30 and with no operating system at 09:03:00.
	for i, h := range []struct {
		after  time.Duration
		source string
		os     string
	}{
		{0, ingest.SourceEditor, "linux"},
		{30 * time.Second, ingest.SourceImport, "macos"},
		{time.Minute, ingest.SourceEditor, "linux"},
		{3 * time.Minute, ingest.SourceImport, ""},
	} {
		exec(`INSERT INTO heartbeats (user_id, time, fields_hash, source, entity, project, language, editor, operating_system)
			VALUES ($1, $2, $3, $4, 'main.go', 'alpha', 'Go', 'vscode', $5)`,
			user, base.Add(h.after), []byte{byte(i)}, h.source, h.os)
	}
	// The rows the rollup wrote for them before 00011, without the operating system.
	for _, m := range []time.Duration{0, time.Minute, 2 * time.Minute} {
		exec(`INSERT INTO user_minutes (user_id, minute, project, language, editor, category, label, seconds)
			VALUES ($1, $2, 'alpha', 'Go', 'vscode', 'coding', 'you', 60)`, user, base.Add(m))
	}
	oldRows := oldMinutesOf(t, st)
	file := tableFile(t, st)

	p.UpTo(t, 11)
	row := func(d time.Duration, os string, sec int16, imported bool) minuteRow {
		return minuteRow{
			Minute: base.Add(d), Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: os,
			Category: "coding", Label: "you", Seconds: sec, Imported: imported,
		}
	}
	want := []minuteRow{row(0, "Unknown", 60, false), row(time.Minute, "Unknown", 60, false), row(2*time.Minute, "Unknown", 60, false)}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("after Up:\n%+v\nwant\n%+v", got, want)
	}
	if got := tableFile(t, st); got != file {
		t.Fatalf("Up rewrote user_minutes (file %d -> %d)", file, got)
	}

	// 09:00 splits by operating system and is Logbook's: the received
	// heartbeat at 09:01:00 reaches back into it. Only the imported heartbeat
	// at 09:03:00 reaches into 09:01 and 09:02.
	if _, err := ingest.New(st, nil, ingest.WithClock(clock)).RebuildAll(ctx); err != nil {
		t.Fatal(err)
	}
	want = []minuteRow{
		row(0, "linux", 30, false), row(0, "macos", 30, false),
		row(time.Minute, "Unknown", 60, true), row(2*time.Minute, "Unknown", 60, true),
	}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("after rebuild-rollups:\n%+v\nwant\n%+v", got, want)
	}

	migrateDownTo(t, st, 10)
	if got := oldMinutesOf(t, st); !reflect.DeepEqual(got, oldRows) {
		t.Fatalf("after Down:\n%+v\nwant\n%+v", got, oldRows)
	}
	// The old server's rollup upsert needs a unique key on exactly these columns.
	exec(`INSERT INTO user_minutes (user_id, minute, project, language, editor, category, label, seconds)
		VALUES ($1, $2, 'alpha', 'Go', 'vscode', 'coding', 'you', 45)
		ON CONFLICT (user_id, minute, project, language, editor, category, label)
		DO UPDATE SET seconds = EXCLUDED.seconds`, user, base)

	p.UpTo(t, 11)
	if got := minutesOf(t, st, user); len(got) != 3 || got[0].Seconds != 45 {
		t.Fatalf("after Up again: %+v", got)
	}
}

// oldMinuteRow is a user_minutes row in the schema before 00011.
type oldMinuteRow struct {
	Minute  time.Time
	Project string
	Seconds int16
}

func oldMinutesOf(t *testing.T, st *store.Store) []oldMinuteRow {
	t.Helper()
	rows, err := st.Pool.Query(context.Background(), `SELECT minute, project, seconds FROM user_minutes ORDER BY minute, project`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []oldMinuteRow
	for rows.Next() {
		var r oldMinuteRow
		if err := rows.Scan(&r.Minute, &r.Project, &r.Seconds); err != nil {
			t.Fatal(err)
		}
		r.Minute = r.Minute.UTC()
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// tableFile is user_minutes' file on disk, which changes when Postgres
// rewrites the table.
func tableFile(t *testing.T, st *store.Store) uint32 {
	t.Helper()
	var file uint32
	if err := st.Pool.QueryRow(context.Background(), `SELECT pg_relation_filenode('user_minutes')::oid`).Scan(&file); err != nil {
		t.Fatal(err)
	}
	return file
}

// migrateDownTo runs the Down migrations of a storetest.Partial database
// back to version.
func migrateDownTo(t *testing.T, st *store.Store, version int64) {
	t.Helper()
	sqlDB := stdlib.OpenDBFromPool(st.Pool)
	defer func() { _ = sqlDB.Close() }() // closes only this handle, not the pool
	migrations, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, os.DirFS(migrations))
	if err != nil {
		t.Fatalf("building migration provider: %v", err)
	}
	if _, err := provider.DownTo(context.Background(), version); err != nil {
		t.Fatalf("migrating down to %d: %v", version, err)
	}
}
