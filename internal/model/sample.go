package model

import (
	"fmt"
	"math"
	"time"
)

// NewAttitudeSample 构造姿态样本（初始 pending 态）。
// 拒绝全零四元数与非法时间戳；源序号须为正。
func NewAttitudeSample(streamID string, seq int64, ts float64, qw, qx, qy, qz float64) (*AttitudeSample, error) {
	if streamID == "" {
		return nil, fmt.Errorf("%w: stream id required", ErrInvalidInput)
	}
	if seq <= 0 {
		return nil, fmt.Errorf("%w: source seq must be positive", ErrInvalidInput)
	}
	if math.IsNaN(ts) || ts <= 0 {
		return nil, fmt.Errorf("%w: invalid timestamp", ErrInvalidInput)
	}
	if qw == 0 && qx == 0 && qy == 0 && qz == 0 {
		return nil, fmt.Errorf("%w: quaternion is all-zero", ErrZeroQuaternion)
	}
	if !allFinite(qw, qx, qy, qz) {
		return nil, fmt.Errorf("%w: quaternion contains NaN/Inf", ErrInvalidInput)
	}
	return &AttitudeSample{
		StreamID:    streamID,
		SourceSeq:   seq,
		TimestampSec: ts,
		QW:          qw,
		QX:          qx,
		QY:          qy,
		QZ:          qz,
		Status:      SamplePending,
		CreatedAt:   time.Now().UTC(),
	}, nil
}

// Clone 深拷贝样本（诊断流水线修改状态前使用）。
func (s *AttitudeSample) Clone() *AttitudeSample {
	c := *s
	return &c
}

func allFinite(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}
