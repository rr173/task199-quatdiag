package snapshot

import (
	"task199-quatdiag/internal/model"
)

// Freeze 把异常段冻结为快照明细：拷贝段 ID、类型、序号区间、
// 严重度与**当时状态**。冻结后即使源段被忽略/归档，
// 已冻结明细保持不变（已发布快照不可变）。
func Freeze(segs []*model.AnomalySegment) []model.SnapshotSegment {
	if len(segs) == 0 {
		return nil
	}
	out := make([]model.SnapshotSegment, 0, len(segs))
	for _, seg := range segs {
		out = append(out, model.SnapshotSegment{
			SegmentID: seg.ID,
			Kind:      seg.Kind,
			StartSeq:  seg.StartSeq,
			EndSeq:    seg.EndSeq,
			Status:    seg.Status,
			Severity:  seg.Severity,
		})
	}
	return out
}
