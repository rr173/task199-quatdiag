package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"task199-quatdiag/internal/ingest"
	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/quaternion"
	"task199-quatdiag/internal/store"
)

// 构造带注入异常的样本流：seq21 符号翻转、seq31 范数漂移。
func genInputs(base float64, n int64, flipAt, driftAt int64) []ingest.SampleInput {
	q := quaternion.Identity()
	out := make([]ingest.SampleInput, 0, n)
	for seq := int64(1); seq <= n; seq++ {
		cur := q
		for s := int64(1); s <= seq; s++ {
			cur = cur.RotateByZ(quaternion.Rad(0.5))
		}
		if seq == flipAt {
			cur = cur.Negate()
		}
		if seq == driftAt {
			cur = cur.Scale(1.05)
		}
		out = append(out, ingest.SampleInput{
			SourceSeq: seq, TimestampSec: base + float64(seq)*0.25,
			QW: cur.W, QX: cur.X, QY: cur.Y, QZ: cur.Z,
		})
	}
	return out
}

func TestServiceDiagnoseSnapshotRestore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "svc.db")
	ctx := context.Background()

	open := func() (*Service, *store.Store) {
		st, err := store.Open(path)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		return New(st), st
	}

	// 阶段一：写入 -> 诊断 -> 快照发布 -> 封存。
	svc, st := open()
	base := svc.Now() - 7200
	if _, err := svc.RegisterStream(ctx, "svc-s", "svc", model.ModeSunPointing); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := svc.IngestSamples(ctx, "svc-s", genInputs(base, 40, 21, 31)); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	res, err := svc.Diagnose(ctx, "svc-s")
	if err != nil {
		t.Fatalf("diagnose: %v", err)
	}
	if len(res.NewSegments) != 2 {
		t.Fatalf("segments = %d, want 2", len(res.NewSegments))
	}
	snap, err := svc.CreateSnapshot(ctx, "svc-s")
	if err != nil {
		t.Fatalf("create snapshot: %v", err)
	}
	pub, err := svc.PublishSnapshot(ctx, snap.ID)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if pub.Status != model.SnapshotPublished {
		t.Fatalf("status = %s", pub.Status)
	}
	if pub.SegmentCount != 2 {
		t.Fatalf("segment count = %d, want 2", pub.SegmentCount)
	}
	// 发布后忽略某段，已发布快照明细应不变。
	segs, _ := svc.ListAnomalies(ctx, "svc-s", "", "")
	if _, err := svc.IgnoreAnomaly(ctx, segs[0].ID); err != nil {
		t.Fatalf("ignore: %v", err)
	}
	// 封存。
	if _, err := svc.SealStream(ctx, "svc-s"); err != nil {
		t.Fatalf("seal: %v", err)
	}
	st.Close()

	// 阶段二：重开验证恢复。
	svc2, st2 := open()
	defer st2.Close()
	restored, err := svc2.GetStream(ctx, "svc-s")
	if err != nil {
		t.Fatalf("restore stream: %v", err)
	}
	if restored.Status != model.StreamSealed || restored.CursorSeq != 40 {
		t.Fatalf("restore mismatch: %s cursor=%d", restored.Status, restored.CursorSeq)
	}
	restoreSnaps, err := svc2.ListSnapshots(ctx, "svc-s")
	if err != nil {
		t.Fatalf("restore snaps: %v", err)
	}
	if len(restoreSnaps) != 1 || restoreSnaps[0].SegmentCount != 2 {
		t.Fatalf("snapshot content changed: %d snapshots", len(restoreSnaps))
	}
	// 游标续传：封存后拒绝诊断。
	if _, err := svc2.Diagnose(ctx, "svc-s"); !errors.Is(err, model.ErrStreamSealed) {
		t.Fatalf("expected sealed diagnose error, got %v", err)
	}
}

func TestServiceThresholdActivation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "th.db")
	ctx := context.Background()

	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()
	svc := New(st)

	base := svc.Now() - 7200
	if _, err := svc.RegisterStream(ctx, "th-s", "th", model.ModeSunPointing); err != nil {
		t.Fatalf("register: %v", err)
	}
	// 默认阈值 rate=5 deg/s：正常 2 deg/s 不触发。
	if _, err := svc.IngestSamples(ctx, "th-s", genInputs(base, 10, 0, 0)); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	res1, err := svc.Diagnose(ctx, "th-s")
	if err != nil {
		t.Fatalf("diagnose1: %v", err)
	}
	if len(res1.NewSegments) != 0 {
		t.Fatalf("unexpected segments: %d", len(res1.NewSegments))
	}
	// 收紧阈值 rate=0.2 并激活：复检应触发 jump。
	tv, err := svc.CreateThreshold(ctx, 1e-3, 0.2, "warn", "tight")
	if err != nil {
		t.Fatalf("create threshold: %v", err)
	}
	if _, err := svc.ActivateThreshold(ctx, tv.ID); err != nil {
		t.Fatalf("activate: %v", err)
	}
	active, _ := svc.GetActiveThreshold(ctx)
	if active.ID != tv.ID {
		t.Fatalf("active threshold = %d, want %d", active.ID, tv.ID)
	}
	if _, err := svc.IngestSamples(ctx, "th-s", genInputs(base, 20, 0, 0)[10:]); err != nil {
		t.Fatalf("ingest2: %v", err)
	}
	res2, err := svc.Diagnose(ctx, "th-s")
	if err != nil {
		t.Fatalf("diagnose2: %v", err)
	}
	hasJump := false
	for _, seg := range res2.NewSegments {
		if seg.Kind == model.KindRateJump {
			hasJump = true
		}
	}
	if !hasJump {
		t.Fatal("expected rate jump after tightening")
	}
}

// TestServiceActivateNonexistentThreshold 验证失败路径：尝试激活不存在的
// 阈值版本时操作应失败（返回 ErrThresholdNotFound），且当前正在使用的 active
// 阈值必须保持生效——不应被清空。
func TestServiceActivateNonexistentThreshold(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ne.db")
	ctx := context.Background()

	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()
	svc := New(st)

	if _, err := svc.RegisterStream(ctx, "ne-s", "ne", model.ModeSunPointing); err != nil {
		t.Fatalf("register: %v", err)
	}
	// 流注册后存在一个 active 默认阈值，记录其 ID。
	prev, err := svc.GetActiveThreshold(ctx)
	if err != nil {
		t.Fatalf("get active before: %v", err)
	}

	// 激活一个绝不存在的 ID：必须返回 ErrThresholdNotFound。
	missing := prev.ID + 9999
	if _, err := svc.ActivateThreshold(ctx, missing); !errors.Is(err, model.ErrThresholdNotFound) {
		t.Fatalf("activate nonexistent = %v, want ErrThresholdNotFound", err)
	}

	// 当前正在使用的 active 阈值必须原样生效。
	cur, err := svc.GetActiveThreshold(ctx)
	if err != nil {
		t.Fatalf("get active after: %v", err)
	}
	if cur.ID != prev.ID {
		t.Fatalf("active threshold changed: got id=%d, want %d (active was cleared on failed activate)",
			cur.ID, prev.ID)
	}
}
