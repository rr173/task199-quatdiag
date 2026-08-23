package service

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

func TestBug10EmptySnapshotPersistsEmptyArray(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "empty-snapshot.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)
	ctx := context.Background()
	if _, err := svc.RegisterStream(ctx, "empty-snapshot-probe", "empty", model.ModeSunPointing); err != nil {
		t.Fatal(err)
	}
	snap, err := svc.CreateSnapshot(ctx, "empty-snapshot-probe")
	if err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := st.DB().QueryRowContext(ctx, `SELECT segments_json FROM snapshots WHERE id=?`, snap.ID).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			t.Fatal("snapshot was not persisted")
		}
		t.Fatal(err)
	}
	if raw != "[]" {
		t.Fatalf("segments_json = %q, want []", raw)
	}
}
