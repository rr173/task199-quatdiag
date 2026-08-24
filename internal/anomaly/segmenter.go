// Package anomaly 异常区段管理：把逐样本判定聚合成连续区段，
// 并提供区段生命周期流转（观察 -> 确认/忽略 -> 归档）。
package anomaly

import (
	"task199-quatdiag/internal/attitude"
	"task199-quatdiag/internal/model"
)

// Segmenter 区段聚合器（无状态）。
type Segmenter struct{}

// NewSegmenter 构造区段聚合器。
func NewSegmenter() *Segmenter { return &Segmenter{} }

// segmentSpec 聚合中间态：同 kind 的连续 seq 聚为一个区段。
type segmentSpec struct {
	kind     model.SegmentKind
	startSeq int64
	endSeq   int64
	reason   string
}

// Aggregate 把校验判定聚合成异常段候选（仅异常样本成段）。
// 返回候选区段（observing 态）；valid/duplicate 样本不成段。
func (sg *Segmenter) Aggregate(verdicts []attitude.SampleVerdict, streamID string, thresholdVersion int) []*model.AnomalySegment {
	var segs []*model.AnomalySegment
	var cur *segmentSpec
	kindFor := func(st model.SampleStatus) (model.SegmentKind, bool) {
		switch st {
		case model.SampleNormFail:
			return model.KindNormDrift, true
		case model.SampleSignFlip:
			return model.KindSignFlip, true
		case model.SampleJump:
			return model.KindRateJump, true
		case model.SampleOutOfOrder:
			return model.KindOutOfOrder, true
		default:
			return "", false
		}
	}

	flush := func() {
		if cur == nil {
			return
		}
		seg := model.NewAnomalySegment(streamID, cur.kind, cur.startSeq, cur.endSeq,
			cur.reason, thresholdVersion)
		segs = append(segs, seg)
		cur = nil
	}

	for _, v := range verdicts {
		kind, isAnomaly := kindFor(v.Status)
		if !isAnomaly {
			flush()
			continue
		}
		// 仅当同类型且源序号严格连续（v.Seq == endSeq+1）时续接当前区段。
		// 两个异常样本源序号之间存在缺口时必须断段：跨越缺口的样本
		// 不属于同一段，否则会把两段独立异常误聚合成一个跨缺口区段。
		if cur != nil && cur.kind == kind && v.Seq == cur.endSeq+1 {
			cur.endSeq = v.Seq
			continue
		}
		flush()
		cur = &segmentSpec{kind: kind, startSeq: v.Seq, endSeq: v.Seq, reason: v.Reason}
	}
	flush()
	return segs
}
