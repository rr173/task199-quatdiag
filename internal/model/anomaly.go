package model

import (
	"fmt"
	"time"
)

// NewAnomalySegment 构造异常段（observing 初始态，绑定阈值版本）。
func NewAnomalySegment(streamID string, kind SegmentKind, startSeq, endSeq int64, reason string, thresholdVersion int) *AnomalySegment {
	now := time.Now().UTC()
	return &AnomalySegment{
		StreamID:         streamID,
		Kind:             kind,
		StartSeq:         startSeq,
		EndSeq:           endSeq,
		Count:            endSeq - startSeq + 1,
		Severity:         SeverityInfo,
		Status:           SegmentObserving,
		Reason:           reason,
		ThresholdVersion: thresholdVersion,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
}

// Extend 把区段尾部扩展到 endSeq（仅允许递增扩展）。
func (s *AnomalySegment) Extend(endSeq int64) {
	if endSeq > s.EndSeq {
		s.EndSeq = endSeq
		s.Count = s.EndSeq - s.StartSeq + 1
		s.UpdatedAt = time.Now().UTC()
	}
}

// Confirm 确认异常段：observing -> confirmed。
func (s *AnomalySegment) Confirm() error {
	if s.Status != SegmentObserving {
		return fmt.Errorf("%w: confirm requires observing state, got %s", ErrSnapshotState, s.Status)
	}
	s.Status = SegmentConfirmed
	s.UpdatedAt = time.Now().UTC()
	return nil
}

// Ignore 忽略异常段：observing -> ignored。
func (s *AnomalySegment) Ignore() error {
	if s.Status != SegmentObserving {
		return fmt.Errorf("%w: ignore requires observing state, got %s", ErrSnapshotState, s.Status)
	}
	s.Status = SegmentIgnored
	s.UpdatedAt = time.Now().UTC()
	return nil
}

// Archive 归档异常段：confirmed/ignored -> archived（终态）。
func (s *AnomalySegment) Archive() error {
	switch s.Status {
	case SegmentConfirmed, SegmentIgnored:
		s.Status = SegmentArchived
		s.UpdatedAt = time.Now().UTC()
		return nil
	default:
		return fmt.Errorf("%w: archive requires confirmed/ignored state, got %s", ErrSnapshotState, s.Status)
	}
}

// ValidSegmentKind 校验异常段类型是否合法。
func ValidSegmentKind(k SegmentKind) bool {
	switch k {
	case KindNormDrift, KindSignFlip, KindRateJump, KindOutOfOrder:
		return true
	default:
		return false
	}
}
