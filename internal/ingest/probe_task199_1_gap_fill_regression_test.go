package ingest

import (
	"context"
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/quaternion"
)

func TestBug01GapFillRestoresValidatedState(t *testing.T) {
	recv, st, cleanup := newTestReceiver(t)
	defer cleanup()
	ctx := context.Background()
	stream, err := model.NewStream("gap-probe", "gap probe", model.ModeSunPointing)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateStream(ctx, stream); err != nil {
		t.Fatal(err)
	}
	q := quaternion.Identity()
	makeSample := func(seq int64) SampleInput {
		return SampleInput{SourceSeq: seq, TimestampSec: 1_799_000_000 + float64(seq), QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z}
	}
	if _, err := recv.Ingest(ctx, "gap-probe", []SampleInput{makeSample(1), makeSample(3)}); err != nil {
		t.Fatalf("create gap: %v", err)
	}
	if _, err := recv.Ingest(ctx, "gap-probe", []SampleInput{makeSample(2)}); err != nil {
		t.Fatalf("fill gap: %v", err)
	}
	got, err := st.GetStream(ctx, "gap-probe")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.StreamValidated {
		t.Fatalf("status after filling gap = %s, want %s", got.Status, model.StreamValidated)
	}
}
