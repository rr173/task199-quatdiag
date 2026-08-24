package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

func TestBug04InvalidThresholdActivationPreservesActiveVersion(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "threshold.db")); if err != nil { t.Fatal(err) }
	defer st.Close()
	svc := New(st); ctx := context.Background()
	if _, err := svc.RegisterStream(ctx, "threshold-probe", "threshold", model.ModeSunPointing); err != nil { t.Fatal(err) }
	active, err := svc.GetActiveThreshold(ctx); if err != nil { t.Fatal(err) }
	if err := st.ActivateThreshold(ctx, active.ID+1000); !errors.Is(err, model.ErrThresholdNotFound) { t.Fatalf("err = %v", err) }
	still, err := svc.GetActiveThreshold(ctx); if err != nil { t.Fatalf("active lost: %v", err) }
	if still.ID != active.ID || !still.Active { t.Fatalf("active = %+v, want %+v", still, active) }
}
