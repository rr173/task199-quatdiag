package ingest

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/quaternion"
	"task199-quatdiag/internal/store"
)

func newTestReceiver(t *testing.T) (*Receiver, *store.Store, func()) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	locker := NewStreamLocker()
	now := func() float64 { return 1_800_000_000.0 }
	recv := NewReceiver(st, locker, now)
	recv.SetFutureTolerance(60)
	cleanup := func() {
		st.Close()
		_ = os.Remove(path)
		_ = os.Remove(path + "-wal")
		_ = os.Remove(path + "-shm")
	}
	return recv, st, cleanup
}

func TestIngestIdempotentAndConflict(t *testing.T) {
	recv, st, cleanup := newTestReceiver(t)
	defer cleanup()
	ctx := context.Background()

	stream, err := model.NewStream("s1", "demo", model.ModeSunPointing)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateStream(ctx, stream); err != nil {
		t.Fatal(err)
	}

	q := quaternion.Identity()
	base := 1_799_000_000.0
	in := []SampleInput{
		{SourceSeq: 1, TimestampSec: base + 0.25, QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z},
		{SourceSeq: 2, TimestampSec: base + 0.50, QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z},
	}
	r1, err := recv.Ingest(ctx, "s1", in)
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if r1.Inserted != 2 {
		t.Fatalf("inserted = %d, want 2", r1.Inserted)
	}
	// 幂等复写。
	r2, err := recv.Ingest(ctx, "s1", []SampleInput{in[0]})
	if err != nil {
		t.Fatalf("re-ingest: %v", err)
	}
	if r2.Duplicates != 1 {
		t.Fatalf("duplicates = %d, want 1", r2.Duplicates)
	}
	// 序号冲突：同 seq 不同内容。
	conflict := []SampleInput{{SourceSeq: 1, TimestampSec: base + 0.25, QW: -q.W, QX: q.X, QY: q.Y, QZ: q.Z}}
	r3, err := recv.Ingest(ctx, "s1", conflict)
	if err != nil {
		t.Fatalf("conflict ingest: %v", err)
	}
	if len(r3.Rejected) != 1 || r3.Rejected[0].Code != "conflict" {
		t.Fatalf("want 1 conflict reject, got %+v", r3.Rejected)
	}
}

func TestIngestGapDetectionAndFill(t *testing.T) {
	recv, st, cleanup := newTestReceiver(t)
	defer cleanup()
	ctx := context.Background()

	stream, _ := model.NewStream("s2", "gap", model.ModeInertial)
	if err := st.CreateStream(ctx, stream); err != nil {
		t.Fatal(err)
	}
	q := quaternion.Identity()
	base := 1_799_000_000.0
	mk := func(seq int64) SampleInput {
		return SampleInput{SourceSeq: seq, TimestampSec: base + float64(seq)*0.25,
			QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z}
	}
	// 首插 seq=8 -> 缺口。
	if _, err := recv.Ingest(ctx, "s2", []SampleInput{mk(8)}); err != nil {
		t.Fatal(err)
	}
	st1, _ := st.GetStream(ctx, "s2")
	if st1.Status != model.StreamGap {
		t.Fatalf("status = %s, want gap", st1.Status)
	}
	// 补齐 1..7 -> 缺口全部补齐。
	var fill []SampleInput
	for i := int64(1); i <= 7; i++ {
		fill = append(fill, mk(i))
	}
	if _, err := recv.Ingest(ctx, "s2", fill); err != nil {
		t.Fatal(err)
	}
	st2, _ := st.GetStream(ctx, "s2")
	if st2.Status != model.StreamValidated {
		t.Fatalf("status = %s, want validated", st2.Status)
	}
}

// TestIngestGapFillRecoversSealable 覆盖缺口补齐后状态恢复的真实场景：
// 先写序号 1 与 3（中间缺 2 -> gap），再补写序号 2，缺口补齐后流必须
// 回到 validated，使后续封存可成功（回归：此前 ClearGap 条件恒假，
// 状态停留在 gap，封存被 ErrStreamGap 错误拒绝）。
func TestIngestGapFillRecoversSealable(t *testing.T) {
	recv, st, cleanup := newTestReceiver(t)
	defer cleanup()
	ctx := context.Background()

	stream, err := model.NewStream("s5", "fillmid", model.ModeSunPointing)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateStream(ctx, stream); err != nil {
		t.Fatal(err)
	}
	q := quaternion.Identity()
	base := 1_799_000_000.0
	mk := func(seq int64) SampleInput {
		return SampleInput{SourceSeq: seq, TimestampSec: base + float64(seq)*0.25,
			QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z}
	}
	// 先写 1 与 3 -> 序号 2 缺口。
	if _, err := recv.Ingest(ctx, "s5", []SampleInput{mk(1), mk(3)}); err != nil {
		t.Fatal(err)
	}
	gapSt, _ := st.GetStream(ctx, "s5")
	if gapSt.Status != model.StreamGap {
		t.Fatalf("after partial write status = %s, want gap", gapSt.Status)
	}
	// 补写 2 -> 缺口补齐，应回到可封存状态。
	if _, err := recv.Ingest(ctx, "s5", []SampleInput{mk(2)}); err != nil {
		t.Fatal(err)
	}
	filled, _ := st.GetStream(ctx, "s5")
	if filled.Status != model.StreamValidated {
		t.Fatalf("after fill status = %s, want validated", filled.Status)
	}
	// 封存必须成功（这是回归的真正症状：封存被错误拒绝）。
	if err := filled.Seal(); err != nil {
		t.Fatalf("seal after gap fill: %v", err)
	}
	if err := st.UpdateStream(ctx, filled); err != nil {
		t.Fatal(err)
	}
	sealed, _ := st.GetStream(ctx, "s5")
	if sealed.Status != model.StreamSealed {
		t.Fatalf("status = %s, want sealed", sealed.Status)
	}
}

func TestIngestRejectsZeroAndFuture(t *testing.T) {
	recv, st, cleanup := newTestReceiver(t)
	defer cleanup()
	ctx := context.Background()

	stream, _ := model.NewStream("s3", "guard", model.ModeSpin)
	if err := st.CreateStream(ctx, stream); err != nil {
		t.Fatal(err)
	}
	base := 1_799_000_000.0
	in := []SampleInput{
		{SourceSeq: 1, TimestampSec: base, QW: 0, QX: 0, QY: 0, QZ: 0},
		{SourceSeq: 2, TimestampSec: 1_800_000_000.0 + 99999, QW: 1, QX: 0, QY: 0, QZ: 0},
	}
	r, err := recv.Ingest(ctx, "s3", in)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Rejected) != 2 {
		t.Fatalf("rejected = %d, want 2 (%+v)", len(r.Rejected), r.Rejected)
	}
}

func TestIngestSealedRejected(t *testing.T) {
	recv, st, cleanup := newTestReceiver(t)
	defer cleanup()
	ctx := context.Background()

	stream, _ := model.NewStream("s4", "seal", model.ModeEarthPointing)
	if err := st.CreateStream(ctx, stream); err != nil {
		t.Fatal(err)
	}
	if err := stream.Seal(); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateStream(ctx, stream); err != nil {
		t.Fatal(err)
	}
	q := quaternion.Identity()
	_, err := recv.Ingest(ctx, "s4", []SampleInput{
		{SourceSeq: 1, TimestampSec: 1_799_000_000.0, QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z}})
	if err == nil {
		t.Fatal("expected ErrStreamSealed")
	}
}
