package ingest

import (
	"context"
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/quaternion"
)

func TestBug02DuplicateReceiptRemainsIdempotent(t *testing.T) {
	recv, st, cleanup := newTestReceiver(t)
	defer cleanup()
	ctx := context.Background()
	stream, err := model.NewStream("dup-probe", "dup probe", model.ModeSunPointing)
	if err != nil { t.Fatal(err) }
	if err := st.CreateStream(ctx, stream); err != nil { t.Fatal(err) }
	q := quaternion.Identity()
	in := SampleInput{SourceSeq: 1, TimestampSec: 1_799_000_001, QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z}
	if _, err := recv.Ingest(ctx, "dup-probe", []SampleInput{in}); err != nil { t.Fatal(err) }
	receipt, err := recv.Ingest(ctx, "dup-probe", []SampleInput{in})
	if err != nil { t.Fatal(err) }
	if receipt.Duplicates != 1 || receipt.Inserted != 0 { t.Fatalf("receipt = %+v", receipt) }
}
