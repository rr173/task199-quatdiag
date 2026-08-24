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

// TestServiceSnapshotSupersede 验证同一流连续发布第二份诊断快照后，
// 第一份快照必须从 published 变为 superseded，且客户端只能看到唯一当前版本。
// 回归 bug：旧实现仅修改内存态快照却未持久化，导致数据库中两份快照均为 published。
func TestServiceSnapshotSupersede(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sup.db")
	ctx := context.Background()

	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()
	svc := New(st)

	base := svc.Now() - 7200
	if _, err := svc.RegisterStream(ctx, "sup-s", "sup", model.ModeSunPointing); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := svc.IngestSamples(ctx, "sup-s", genInputs(base, 40, 21, 31)); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if _, err := svc.Diagnose(ctx, "sup-s"); err != nil {
		t.Fatalf("diagnose: %v", err)
	}

	// 第一份快照发布。
	snap1, err := svc.CreateSnapshot(ctx, "sup-s")
	if err != nil {
		t.Fatalf("create snapshot1: %v", err)
	}
	pub1, err := svc.PublishSnapshot(ctx, snap1.ID)
	if err != nil {
		t.Fatalf("publish snapshot1: %v", err)
	}
	if pub1.Status != model.SnapshotPublished {
		t.Fatalf("snapshot1 status = %s, want published", pub1.Status)
	}

	// 第二份快照发布：应替代第一份。
	snap2, err := svc.CreateSnapshot(ctx, "sup-s")
	if err != nil {
		t.Fatalf("create snapshot2: %v", err)
	}
	pub2, err := svc.PublishSnapshot(ctx, snap2.ID)
	if err != nil {
		t.Fatalf("publish snapshot2: %v", err)
	}
	if pub2.Status != model.SnapshotPublished {
		t.Fatalf("snapshot2 status = %s, want published", pub2.Status)
	}

	// 重新从存储读取：第一份必须已变为 superseded 并指向第二份。
	restored1, err := svc.GetSnapshot(ctx, snap1.ID)
	if err != nil {
		t.Fatalf("get snapshot1: %v", err)
	}
	if restored1.Status != model.SnapshotSuperseded {
		t.Fatalf("snapshot1 status = %s, want superseded (old published snapshot must be replaced)", restored1.Status)
	}
	if restored1.SupersededBy == nil || *restored1.SupersededBy != snap2.ID {
		var got int64
		if restored1.SupersededBy != nil {
			got = *restored1.SupersededBy
		}
		t.Fatalf("snapshot1 superseded_by = %d, want %d", got, snap2.ID)
	}

	// 同一流只能有一个 published 快照。
	snaps, err := svc.ListSnapshots(ctx, "sup-s")
	if err != nil {
		t.Fatalf("list snapshots: %v", err)
	}
	var publishedCount int
	for _, s := range snaps {
		if s.Status == model.SnapshotPublished {
			publishedCount++
		}
	}
	if publishedCount != 1 {
		t.Fatalf("published snapshots = %d, want exactly 1 current version", publishedCount)
	}
}
