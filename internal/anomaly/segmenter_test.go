package anomaly

import (
	"testing"

	"task199-quatdiag/internal/attitude"
	"task199-quatdiag/internal/model"
)

func TestComputeSeverity(t *testing.T) {
	cases := []struct {
		count int64
		want  model.Severity
	}{
		{1, model.SeverityInfo},
		{2, model.SeverityWarning},
		{3, model.SeverityWarning},
		{4, model.SeverityCritical},
		{100, model.SeverityCritical},
	}
	for _, c := range cases {
		if got := ComputeSeverity(c.count); got != c.want {
			t.Fatalf("severity(%d) = %s, want %s", c.count, got, c.want)
		}
	}
}

func TestSegmenterAggregatesRuns(t *testing.T) {
	sg := NewSegmenter()
	verdicts := []attitude.SampleVerdict{
		{Seq: 1, Status: model.SampleValid},
		{Seq: 2, Status: model.SampleNormFail, Reason: "a"},
		{Seq: 3, Status: model.SampleNormFail, Reason: "a"},
		{Seq: 4, Status: model.SampleValid},
		{Seq: 5, Status: model.SampleSignFlip, Reason: "b"},
		{Seq: 6, Status: model.SampleValid},
		{Seq: 7, Status: model.SampleNormFail, Reason: "c"},
	}
	segs := sg.Aggregate(verdicts, "stream-x", 3)
	if len(segs) != 3 {
		t.Fatalf("want 3 segments, got %d", len(segs))
	}
	if segs[0].Kind != model.KindNormDrift || segs[0].StartSeq != 2 || segs[0].EndSeq != 3 {
		t.Fatalf("seg0 = %+v", segs[0])
	}
	if segs[1].Kind != model.KindSignFlip || segs[1].Count != 1 {
		t.Fatalf("seg1 = %+v", segs[1])
	}
	if segs[2].Kind != model.KindNormDrift || segs[2].StartSeq != 7 {
		t.Fatalf("seg2 = %+v", segs[2])
	}
}

// TestSegmenterSplitsOnSeqGap 验证同类型异常样本源序号中间存在缺口时，
// 必须形成两个独立异常段，不能被合并成跨越缺口的单个区段。
func TestSegmenterSplitsOnSeqGap(t *testing.T) {
	sg := NewSegmenter()
	verdicts := []attitude.SampleVerdict{
		{Seq: 2, Status: model.SampleNormFail, Reason: "a"},
		{Seq: 3, Status: model.SampleNormFail, Reason: "a"},
		// 源序号缺口：4..9 缺失，中间没有任何判定样本。
		{Seq: 10, Status: model.SampleNormFail, Reason: "a"},
		{Seq: 11, Status: model.SampleNormFail, Reason: "a"},
	}
	segs := sg.Aggregate(verdicts, "stream-gap", 3)
	if len(segs) != 2 {
		t.Fatalf("want 2 segments split by seq gap, got %d", len(segs))
	}
	if segs[0].Kind != model.KindNormDrift || segs[0].StartSeq != 2 || segs[0].EndSeq != 3 {
		t.Fatalf("seg0 = %+v", segs[0])
	}
	if segs[1].Kind != model.KindNormDrift || segs[1].StartSeq != 10 || segs[1].EndSeq != 11 {
		t.Fatalf("seg1 = %+v", segs[1])
	}
}

func TestSegmentLifecycle(t *testing.T) {
	seg := model.NewAnomalySegment("s", model.KindRateJump, 10, 12, "r", 1)
	if seg.Status != model.SegmentObserving {
		t.Fatalf("initial status = %s", seg.Status)
	}
	if err := seg.Confirm(); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	// 已确认不能再 confirm。
	if err := seg.Confirm(); err == nil {
		t.Fatal("expected error re-confirming")
	}
	if err := seg.Archive(); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if seg.Status != model.SegmentArchived {
		t.Fatalf("status = %s, want archived", seg.Status)
	}
}
