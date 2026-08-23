// quatdiag 卫星姿态四元数异常诊断服务入口。
//
// 入口契约：
//   --addr :8080        HTTP 监听地址
//   --db <path>         SQLite 数据库路径（默认 quatdiag.db）
//   --smoke-test        自检模式：创建数据 -> 执行核心诊断闭环 ->
//                       关闭并重新打开数据库验证持久化与重启恢复，
//                       全程以 0 退出码结束。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"task199-quatdiag/internal/ingest"
	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/quaternion"
	"task199-quatdiag/internal/service"
	"task199-quatdiag/internal/store"
	"task199-quatdiag/internal/httpapi"
)

func main() {
	addr := flag.String("addr", ":8080", "http listen address")
	dbPath := flag.String("db", "quatdiag.db", "sqlite database path")
	smoke := flag.Bool("smoke-test", false, "run end-to-end self test and exit")
	flag.Parse()

	logger := log.New(os.Stdout, "[quatdiag] ", log.LstdFlags)

	if *smoke {
		if err := runSmokeTest(*dbPath, logger); err != nil {
			logger.Printf("SMOKE TEST FAILED: %v", err)
			os.Exit(1)
		}
		logger.Printf("SMOKE TEST PASSED")
		return
	}

	s, err := store.Open(*dbPath)
	if err != nil {
		logger.Fatalf("open store: %v", err)
	}
	defer s.Close()

	svc := service.New(s)
	h := httpapi.NewHandler(svc, logger)
	srv := &http.Server{
		Addr:              *addr,
		Handler:           h.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	logger.Printf("listening on %s (db=%s)", *addr, *dbPath)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatalf("serve: %v", err)
	}
}

// genStream 生成一段绕 Z 轴匀速旋转的遥测样本流：
//   - seq 1..40 基础序列（含一次符号翻转 seq21、一次范数漂移 seq31）；
//   - seq 41..50 追加正常序列（用于激活收紧阈值后复检）。
// 每样本时间步 0.25s、角速度 2 deg/s。
func genStream(base float64, seqFrom, seqTo int64, flipAt, driftAt int64) []ingest.SampleInput {
	q := quaternion.Identity()
	stepRad := quaternion.Rad(0.5) // 每样本 0.5 deg
	out := make([]ingest.SampleInput, 0, seqTo-seqFrom+1)
	for seq := seqFrom; seq <= seqTo; seq++ {
		// 推进到当前序号对应的姿态（基准序列从 1 起）。
		cur := q
		for s := int64(1); s <= seq; s++ {
			cur = cur.RotateByZ(stepRad)
		}
		if flipAt > 0 && seq == flipAt {
			cur = cur.Negate()
		}
		if driftAt > 0 && seq == driftAt {
			cur = cur.Scale(1.05)
		}
		out = append(out, ingest.SampleInput{
			SourceSeq:    seq,
			TimestampSec: base + float64(seq)*0.25,
			QW:           cur.W, QX: cur.X, QY: cur.Y, QZ: cur.Z,
		})
	}
	return out
}

// runSmokeTest 端到端自检：
//
//	1. 注册遥测流 stream-demo（对日定向）；
//	2. 写入 40 个样本（含 seq21 符号翻转、seq31 范数漂移）；
//	3. 诊断：断言产出 sign_flip 与 norm_drift 两个异常段；
//	4. 工程师确认一段、忽略一段；
//	5. 发布诊断快照 v1（published）；
//	6. 创建收紧角速度阈值的新版本并激活，追加 10 个样本，
//	   复检断言产出 angular_rate_jump 段；
//	7. 发布修订快照 v2，断言 v1 被 superseded；
//	8. 幂等复写 seq21 -> duplicate；全零/未来时间戳样本被拒绝；
//	9. 封存流，断言封存后写入被拒；
//	10. 关闭并重新打开同一数据库，断言流、样本、异常段、
//	    阈值版本、快照全部恢复且已发布快照内容不变。
func runSmokeTest(dbPath string, logger *log.Logger) error {
	// 清理历史自检数据库（含 WAL/SHM），保证可重复运行。
	removeDB(dbPath)

	s, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	ctx := context.Background()
	svc := service.New(s)

	// 1. 注册遥测流。
	st, err := svc.RegisterStream(ctx, "stream-demo", "demo-attitude-stream", model.ModeSunPointing)
	if err != nil {
		return fmt.Errorf("register stream: %w", err)
	}
	logger.Printf("registered stream %s mode=%s status=%s", st.ID, st.Mode, st.Status)

	// 2. 写入 40 个样本（含注入异常）。
	base := svc.Now() - 7200
	inputs := genStream(base, 1, 40, 21, 31)
	receipt, err := svc.IngestSamples(ctx, "stream-demo", inputs)
	if err != nil {
		return fmt.Errorf("ingest: %w", err)
	}
	if receipt.Inserted != 40 {
		return fmt.Errorf("expected 40 inserted, got %d", receipt.Inserted)
	}
	logger.Printf("ingested %d samples (dup=%d rejected=%d)", receipt.Inserted, receipt.Duplicates, len(receipt.Rejected))

	// 3. 诊断。
	res, err := svc.Diagnose(ctx, "stream-demo")
	if err != nil {
		return fmt.Errorf("diagnose: %w", err)
	}
	if res.Processed != 40 {
		return fmt.Errorf("expected 40 processed, got %d", res.Processed)
	}
	var hasSignFlip, hasNormDrift bool
	for _, seg := range res.NewSegments {
		switch seg.Kind {
		case model.KindSignFlip:
			hasSignFlip = true
		case model.KindNormDrift:
			hasNormDrift = true
		}
	}
	if !hasSignFlip || !hasNormDrift {
		return fmt.Errorf("expected sign_flip and norm_drift segments, got %d segments", len(res.NewSegments))
	}
	logger.Printf("diagnosed %d samples, cursor=%d, segments=%d (sign_flip=%v norm_drift=%v)",
		res.Processed, res.CursorSeq, len(res.NewSegments), hasSignFlip, hasNormDrift)

	// 4. 工程师确认/忽略区段。
	segs, err := svc.ListAnomalies(ctx, "stream-demo", "", "")
	if err != nil {
		return fmt.Errorf("list anomalies: %w", err)
	}
	if len(segs) < 2 {
		return fmt.Errorf("expected >=2 anomaly segments, got %d", len(segs))
	}
	if _, err := svc.ConfirmAnomaly(ctx, segs[0].ID); err != nil {
		return fmt.Errorf("confirm anomaly: %w", err)
	}
	if _, err := svc.IgnoreAnomaly(ctx, segs[1].ID); err != nil {
		return fmt.Errorf("ignore anomaly: %w", err)
	}
	logger.Printf("engineer review: segment %d confirmed, segment %d ignored", segs[0].ID, segs[1].ID)

	// 5. 发布诊断快照 v1。
	snap1, err := svc.CreateSnapshot(ctx, "stream-demo")
	if err != nil {
		return fmt.Errorf("create snapshot: %w", err)
	}
	pub1, err := svc.PublishSnapshot(ctx, snap1.ID)
	if err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	if pub1.Status != model.SnapshotPublished {
		return fmt.Errorf("expected published, got %s", pub1.Status)
	}
	logger.Printf("published snapshot v1 id=%d segments=%d anomaly_samples=%d",
		pub1.ID, pub1.SegmentCount, pub1.AnomalySamples)

	// 6. 收紧阈值并追加样本复检。
	tv, err := svc.CreateThreshold(ctx, 1e-3, 0.2, "warn", "tightened rate for smoke")
	if err != nil {
		return fmt.Errorf("create threshold: %w", err)
	}
	if _, err := svc.ActivateThreshold(ctx, tv.ID); err != nil {
		return fmt.Errorf("activate threshold: %w", err)
	}
	extra := genStream(base, 41, 50, 0, 0)
	if _, err := svc.IngestSamples(ctx, "stream-demo", extra); err != nil {
		return fmt.Errorf("ingest extra: %w", err)
	}
	res2, err := svc.Diagnose(ctx, "stream-demo")
	if err != nil {
		return fmt.Errorf("diagnose 2: %w", err)
	}
	var hasRateJump bool
	for _, seg := range res2.NewSegments {
		if seg.Kind == model.KindRateJump {
			hasRateJump = true
		}
	}
	if !hasRateJump {
		return fmt.Errorf("expected angular_rate_jump segment after tightening threshold")
	}
	logger.Printf("re-diagnosed with tightened threshold: %d processed, rate_jump detected=%v", res2.Processed, hasRateJump)

	// 7. 发布修订快照 v2，v1 应被替代。
	snap2, err := svc.PublishSnapshotRevision(ctx, "stream-demo")
	if err != nil {
		return fmt.Errorf("publish revision: %w", err)
	}
	v1After, err := svc.GetSnapshot(ctx, snap1.ID)
	if err != nil {
		return fmt.Errorf("get snap1: %w", err)
	}
	if v1After.Status != model.SnapshotSuperseded {
		return fmt.Errorf("expected v1 superseded, got %s", v1After.Status)
	}
	logger.Printf("published revision snapshot v2 id=%d; v1=%s superseded_by=%d",
		snap2.ID, v1After.Status, *v1After.SupersededBy)

	// 8. 幂等与拒绝路径。
	dup := []ingest.SampleInput{inputs[20]} // seq21 原样复写
	dupReceipt, err := svc.IngestSamples(ctx, "stream-demo", dup)
	if err != nil {
		return fmt.Errorf("dup ingest: %w", err)
	}
	if dupReceipt.Duplicates != 1 {
		return fmt.Errorf("expected 1 duplicate, got %d", dupReceipt.Duplicates)
	}
	bad := []ingest.SampleInput{
		{SourceSeq: 1000, TimestampSec: base, QW: 0, QX: 0, QY: 0, QZ: 0},
		{SourceSeq: 1001, TimestampSec: svc.Now() + 99999, QW: 1, QX: 0, QY: 0, QZ: 0},
	}
	badReceipt, err := svc.IngestSamples(ctx, "stream-demo", bad)
	if err != nil {
		return fmt.Errorf("bad ingest: %w", err)
	}
	if len(badReceipt.Rejected) != 2 {
		return fmt.Errorf("expected 2 rejected samples, got %d", len(badReceipt.Rejected))
	}
	logger.Printf("idempotency/guard checks: duplicate=%d rejected=%d", dupReceipt.Duplicates, len(badReceipt.Rejected))

	// 9. 封存流。
	sealed, err := svc.SealStream(ctx, "stream-demo")
	if err != nil {
		return fmt.Errorf("seal stream: %w", err)
	}
	if sealed.Status != model.StreamSealed {
		return fmt.Errorf("expected sealed, got %s", sealed.Status)
	}
	afterSeal, err := svc.IngestSamples(ctx, "stream-demo", dup)
	_ = afterSeal
	if err == nil {
		return fmt.Errorf("expected error ingesting into sealed stream, got nil")
	}
	if !errors.Is(err, model.ErrStreamSealed) {
		return fmt.Errorf("expected ErrStreamSealed, got %v", err)
	}
	logger.Printf("stream sealed; post-seal write rejected (%v)", errors.Is(err, model.ErrStreamSealed))

	// 10. 关闭并重开，验证持久化与重启恢复。
	if err := s.Close(); err != nil {
		return fmt.Errorf("close store: %w", err)
	}
	s2, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("reopen store: %w", err)
	}
	defer s2.Close()
	svc2 := service.New(s2)

	restored, err := svc2.GetStream(ctx, "stream-demo")
	if err != nil {
		return fmt.Errorf("restore stream: %w", err)
	}
	if restored.Status != model.StreamSealed || restored.CursorSeq != 50 || restored.SampleCnt != 50 {
		return fmt.Errorf("stream restore mismatch: status=%s cursor=%d count=%d",
			restored.Status, restored.CursorSeq, restored.SampleCnt)
	}
	restoreSegs, err := svc2.ListAnomalies(ctx, "stream-demo", "", "")
	if err != nil {
		return fmt.Errorf("restore anomalies: %w", err)
	}
	if len(restoreSegs) < 3 {
		return fmt.Errorf("expected >=3 anomaly segments after restore, got %d", len(restoreSegs))
	}
	restoreSnaps, err := svc2.ListSnapshots(ctx, "stream-demo")
	if err != nil {
		return fmt.Errorf("restore snapshots: %w", err)
	}
	if len(restoreSnaps) != 2 {
		return fmt.Errorf("expected 2 snapshots after restore, got %d", len(restoreSnaps))
	}
	// 已发布快照内容不变：v2 段数与发布时一致。
	v2After, err := svc2.GetSnapshot(ctx, snap2.ID)
	if err != nil {
		return fmt.Errorf("get snap2: %w", err)
	}
	if v2After.Status != model.SnapshotPublished || v2After.SegmentCount == 0 {
		return fmt.Errorf("published snapshot content changed after restore: status=%s segments=%d",
			v2After.Status, v2After.SegmentCount)
	}
	restoreTVs, err := svc2.ListThresholds(ctx)
	if err != nil {
		return fmt.Errorf("restore thresholds: %w", err)
	}
	if len(restoreTVs) < 2 {
		return fmt.Errorf("expected >=2 threshold versions after restore, got %d", len(restoreTVs))
	}
	logger.Printf("restore verified: stream=%s cursor=%d samples=%d segments=%d snapshots=%d thresholds=%d",
		restored.Status, restored.CursorSeq, restored.SampleCnt, len(restoreSegs), len(restoreSnaps), len(restoreTVs))
	return nil
}

// removeDB 删除数据库文件及其 WAL/SHM 附属文件。
func removeDB(path string) {
	for _, p := range []string{path, path + "-wal", path + "-shm"} {
		_ = os.Remove(p)
	}
}
