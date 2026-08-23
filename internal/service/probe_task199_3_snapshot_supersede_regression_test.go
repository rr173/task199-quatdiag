package service

import (
	"context"
	"path/filepath"
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

func TestBug03PublishingRevisionSupersedesPreviousSnapshot(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "snap.db"))
	if err != nil { t.Fatal(err) }
	defer st.Close()
	svc := New(st)
	ctx := context.Background()
	if _, err := svc.RegisterStream(ctx, "snap-probe", "snap", model.ModeSunPointing); err != nil { t.Fatal(err) }
	if _, err := svc.IngestSamples(ctx, "snap-probe", genInputs(svc.Now()-7200, 3, 2, 0)); err != nil { t.Fatal(err) }
	if _, err := svc.Diagnose(ctx, "snap-probe"); err != nil { t.Fatal(err) }
	one, err := svc.CreateSnapshot(ctx, "snap-probe"); if err != nil { t.Fatal(err) }
	if _, err := svc.PublishSnapshot(ctx, one.ID); err != nil { t.Fatal(err) }
	two, err := svc.CreateSnapshot(ctx, "snap-probe"); if err != nil { t.Fatal(err) }
	if _, err := svc.PublishSnapshot(ctx, two.ID); err != nil { t.Fatal(err) }
	got, err := svc.ListSnapshots(ctx, "snap-probe"); if err != nil { t.Fatal(err) }
	if len(got) != 2 || got[0].Status != model.SnapshotSuperseded || got[1].Status != model.SnapshotPublished {
		t.Fatalf("snapshots = %+v", got)
	}
}
