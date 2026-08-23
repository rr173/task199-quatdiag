package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

func TestBug08CorruptSnapshotPayloadDoesNotCrashLookup(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "corrupt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st)
	ctx := context.Background()
	if _, err := svc.RegisterStream(ctx, "corrupt-probe", "corrupt", model.ModeSunPointing); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = st.DB().ExecContext(ctx, `INSERT INTO snapshots
		(stream_id, threshold_version, status, summary, segment_count, anomaly_samples, total_samples, segments_json, created_at)
		VALUES (?, 1, 'draft', 'corrupt', 0, 0, 0, 'null', ?)`, "corrupt-probe", now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.GetSnapshot(ctx, 1)
	if !errors.Is(err, model.ErrSnapshotCorrupt) {
		t.Fatalf("error = %v, want ErrSnapshotCorrupt", err)
	}
	if err == nil {
		t.Fatal(fmt.Errorf("corrupt snapshot unexpectedly loaded"))
	}
}
