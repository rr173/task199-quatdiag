package anomaly

import "task199-quatdiag/internal/model"

// ComputeSeverity 按区段长度计算严重度：
//   - count == 1       -> info（孤立点，多为噪声）
//   - count <= 3       -> warning（短段）
//   - count > 3        -> critical（持续异常）
func ComputeSeverity(count int64) model.Severity {
	switch {
	case count <= 1:
		return model.SeverityInfo
	case count <= 3:
		return model.SeverityWarning
	default:
		return model.SeverityCritical
	}
}

// ApplySeverity 就地计算并设置区段严重度。
func ApplySeverity(seg *model.AnomalySegment) {
	seg.Severity = ComputeSeverity(seg.Count)
}
