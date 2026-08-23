package model

import (
	"fmt"
	"time"
)

// NewDiagnosisSnapshot 构造诊断快照草稿。
func NewDiagnosisSnapshot(streamID string, thresholdVersion int, summary string, totalSamples int64) *DiagnosisSnapshot {
	return &DiagnosisSnapshot{
		StreamID:         streamID,
		ThresholdVersion: thresholdVersion,
		Status:           SnapshotDraft,
		Summary:          summary,
		SegmentCount:     0,
		AnomalySamples:   0,
		TotalSamples:     totalSamples,
		Segments:         []SnapshotSegment{},
		CreatedAt:        time.Now().UTC(),
	}
}

// Publish 发布快照：draft -> published。
func (s *DiagnosisSnapshot) Publish() error {
	if s.Status != SnapshotDraft {
		return fmt.Errorf("%w: publish requires draft state, got %s", ErrSnapshotState, s.Status)
	}
	now := time.Now().UTC()
	s.Status = SnapshotPublished
	s.PublishedAt = &now
	return nil
}

// Supersede 被新快照替代：published -> superseded。
func (s *DiagnosisSnapshot) Supersede(newID int64) error {
	if s.Status != SnapshotPublished {
		return fmt.Errorf("%w: supersede requires published state, got %s", ErrSnapshotState, s.Status)
	}
	s.Status = SnapshotSuperseded
	s.SupersededBy = &newID
	return nil
}

// SetSegments 冻结区段明细并汇总统计（发布前调用一次）。
func (s *DiagnosisSnapshot) SetSegments(segs []SnapshotSegment, anomalySamples int64) {
	s.Segments = segs
	s.SegmentCount = len(segs)
	s.AnomalySamples = anomalySamples
}
