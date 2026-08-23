package service

import (
	"context"
	"path/filepath"
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

func TestBug09EmptyDiagnosisUsesEmptySegmentList(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "empty.db")); if err != nil { t.Fatal(err) }
	defer st.Close()
	svc := New(st); ctx := context.Background()
	if _, err := svc.RegisterStream(ctx, "empty-probe", "empty", model.ModeSunPointing); err != nil { t.Fatal(err) }
	res, err := svc.Diagnose(ctx, "empty-probe"); if err != nil { t.Fatal(err) }
	if res.NewSegments == nil { t.Fatal("new_segments is nil") }
}
