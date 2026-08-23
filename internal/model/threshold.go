package model

import (
	"fmt"
	"time"
)

// NewThresholdVersion 构造新阈值版本（未激活，版本号由存储分配）。
func NewThresholdVersion(normTol, rateMax float64, policy, note string) (*ThresholdVersion, error) {
	if normTol <= 0 || normTol >= 1 {
		return nil, fmt.Errorf("%w: norm tolerance must be in (0,1)", ErrInvalidInput)
	}
	if rateMax <= 0 {
		return nil, fmt.Errorf("%w: angular rate max must be positive", ErrInvalidInput)
	}
	switch policy {
	case "warn", "reject":
	default:
		return nil, fmt.Errorf("%w: sign flip policy must be warn|reject", ErrInvalidInput)
	}
	return &ThresholdVersion{
		NormTolerance:        normTol,
		AngularRateMaxDegSec: rateMax,
		SignFlipPolicy:       policy,
		Active:               false,
		Note:                 note,
		CreatedAt:            time.Now().UTC(),
	}, nil
}

// DefaultThresholds 返回按姿态模式区分的初始阈值。
func DefaultThresholds(mode AttitudeMode) (normTol, rateMax float64) {
	normTol = 1e-3
	switch mode {
	case ModeSunPointing:
		rateMax = 5.0
	case ModeEarthPointing:
		rateMax = 8.0
	case ModeInertial:
		rateMax = 1.0
	case ModeSpin:
		rateMax = 60.0
	default:
		rateMax = 10.0
	}
	return normTol, rateMax
}
