package quaternion

import (
	"fmt"
	"math"
)

// CheckResult 单项校验结果。
type CheckResult struct {
	OK     bool
	Metric float64 // 度量值（范数偏差 / 角速度 deg/s / 内积）
	Limit  float64 // 阈值界限
}

// CheckNorm 校验单位范数：|norm - 1| <= tol 通过。
// 返回范数偏差（绝对值）。
func CheckNorm(q Quaternion, tol float64) CheckResult {
	n := q.Norm()
	dev := math.Abs(n - 1.0)
	return CheckResult{OK: dev <= tol, Metric: dev, Limit: tol}
}

// CheckSign 校验符号连续：与参考四元数 ref 的内积非负即通过。
// 内积为负表示双覆盖符号翻转（q 与 -q 同姿态，但遥测应保持一致符号约定）。
func CheckSign(q, ref Quaternion) CheckResult {
	d := q.Dot(ref)
	return CheckResult{OK: d >= 0, Metric: d, Limit: 0}
}

// SignNormalize 把 q 归一化为与 ref 同号（点积为正）：
// 若内积为负则取负，保证姿态比较走最短路径。
func SignNormalize(q, ref Quaternion) Quaternion {
	if q.Dot(ref) < 0 {
		return Quaternion{W: -q.W, X: -q.X, Y: -q.Y, Z: -q.Z}
	}
	return q
}

// EstimateAngularRate 估计两样本间的角速度（度/秒）。
//   - qPrev 上一有效样本（须为单位四元数），qCur 当前样本（内部先归一）。
//   - dt 时间间隔（秒），必须 > 0。
//
// 公式：q_rel = qPrev^-1 ⊗ qCur；θ = 2*acos(|w_rel|)；ω = θ / dt。
func EstimateAngularRate(qPrev, qCur Quaternion, dt float64) (float64, error) {
	if dt <= 0 {
		return 0, fmt.Errorf("non-positive dt %v", dt)
	}
	prev, err := qPrev.Normalize()
	if err != nil {
		return 0, fmt.Errorf("normalize prev: %w", err)
	}
	cur, err := qCur.Normalize()
	if err != nil {
		return 0, fmt.Errorf("normalize cur: %w", err)
	}
	// 符号归一：避免因双覆盖翻转把角速度估计为接近 360 deg/s。
	cur = SignNormalize(cur, prev)
	inv, err := prev.Inverse()
	if err != nil {
		return 0, fmt.Errorf("inverse prev: %w", err)
	}
	rel := inv.Mul(cur)
	theta := 2 * math.Acos(math.Min(1, math.Max(-1, rel.W)))
	return Deg(theta) / dt, nil
}

// CheckRate 校验角速度上限：rate <= max 通过（含上限，恰好等于阈值不算超限）。
func CheckRate(rateDegSec, maxDegSec float64) CheckResult {
	return CheckResult{OK: rateDegSec <= maxDegSec, Metric: rateDegSec, Limit: maxDegSec}
}
