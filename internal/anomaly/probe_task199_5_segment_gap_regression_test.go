package anomaly

import (
	"testing"

	"task199-quatdiag/internal/attitude"
	"task199-quatdiag/internal/model"
)

func TestBug05SegmenterDoesNotBridgeSequenceGap(t *testing.T) {
	verdicts := []attitude.SampleVerdict{
		{Seq: 1, Status: model.SampleNormFail, Reason: "bad"},
		{Seq: 3, Status: model.SampleNormFail, Reason: "bad"},
	}
	segs := NewSegmenter().Aggregate(verdicts, "gap", 1)
	if len(segs) != 2 || segs[0].StartSeq != 1 || segs[1].StartSeq != 3 {
		t.Fatalf("segments = %+v", segs)
	}
}
