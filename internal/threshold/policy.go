package threshold

import (
	"task199-quatdiag/internal/attitude"
	"task199-quatdiag/internal/model"
)

// ToPolicy 把阈值版本派生为姿态校验策略。
func ToPolicy(tv *model.ThresholdVersion) attitude.Policy {
	return attitude.Policy{
		NormTolerance:  tv.NormTolerance,
		RateMaxDegSec:  tv.AngularRateMaxDegSec,
		SignFlipPolicy: tv.SignFlipPolicy,
	}
}

// DefaultPolicy 返回姿态模式的默认策略（未落库的兜底值）。
func DefaultPolicy(mode model.AttitudeMode) attitude.Policy {
	normTol, rateMax := model.DefaultThresholds(mode)
	return attitude.Policy{
		NormTolerance:  normTol,
		RateMaxDegSec:  rateMax,
		SignFlipPolicy: "warn",
	}
}
