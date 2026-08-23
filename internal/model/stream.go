package model

import (
	"fmt"
	"strings"
	"time"
)

// ValidStreamStatus 校验遥测流状态是否合法。
func ValidStreamStatus(s StreamStatus) bool {
	switch s {
	case StreamReceiving, StreamGap, StreamValidated, StreamSealed:
		return true
	default:
		return false
	}
}

// ValidAttitudeMode 校验姿态模式是否受支持。
func ValidAttitudeMode(m AttitudeMode) bool {
	switch m {
	case ModeSunPointing, ModeEarthPointing, ModeInertial, ModeSpin:
		return true
	default:
		return false
	}
}

// NewStream 构造新遥测流（receiving 初始态，游标为 0）。
func NewStream(id, name string, mode AttitudeMode) (*TelemetryStream, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: stream id required", ErrInvalidInput)
	}
	if !ValidAttitudeMode(mode) {
		return nil, fmt.Errorf("%w: unsupported attitude mode %q", ErrInvalidInput, mode)
	}
	now := time.Now().UTC()
	return &TelemetryStream{
		ID:        id,
		Name:      name,
		Mode:      mode,
		Status:    StreamReceiving,
		CursorSeq: 0,
		LastSeq:   0,
		SampleCnt: 0,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Seal 封存流：仅允许从 receiving/gap/validated 封存，封存后不可再变更。
// 若存在未补齐缺口，返回 ErrStreamGap 阻止封存，避免诊断结论残缺。
func (s *TelemetryStream) Seal() error {
	if s.Status == StreamSealed {
		return fmt.Errorf("%w: already sealed", ErrStreamSealed)
	}
	if s.Status == StreamGap {
		return fmt.Errorf("%w: seal requires gap-free stream", ErrStreamGap)
	}
	s.Status = StreamSealed
	s.UpdatedAt = time.Now().UTC()
	return nil
}

// NoteGap 标记流存在序号缺口。
func (s *TelemetryStream) NoteGap() {
	if s.Status == StreamReceiving {
		s.Status = StreamGap
		s.UpdatedAt = time.Now().UTC()
	}
}

// ClearGap 缺口补齐后回退接收态；若无任何样本可标记为 validated。
func (s *TelemetryStream) ClearGap() {
	if s.Status == StreamGap {
		if s.SampleCnt == 0 {
			s.Status = StreamReceiving
		} else {
			s.Status = StreamValidated
		}
		s.UpdatedAt = time.Now().UTC()
	}
}

// AdvanceCursor 推进诊断游标（单调递增约束）。
func (s *TelemetryStream) AdvanceCursor(seq int64) {
	if seq > s.CursorSeq {
		s.CursorSeq = seq
		s.UpdatedAt = time.Now().UTC()
	}
}
