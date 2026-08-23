// Package quaternion 提供单位四元数运算与姿态诊断所需的数学原语：
// 范数校验、双覆盖符号归一、相对旋转角与角速度估计。
//
// 约定：
//   - 四元数表示为 q = w + x*i + y*j + z*k，标量分量在前。
//   - 姿态四元数应满足 |q| = 1；q 与 -q 表示同一姿态（双覆盖）。
//   - 相邻样本的相对旋转 q_rel = q_prev^-1 ⊗ q_cur，
//     旋转角 θ = 2*acos(|w_rel|)，角速度 ω = θ / Δt。
package quaternion

import (
	"fmt"
	"math"
)

// Quaternion 四元数（标量在前）。
type Quaternion struct {
	W, X, Y, Z float64
}

// Identity 返回单位四元数 (1,0,0,0)。
func Identity() Quaternion { return Quaternion{W: 1} }

// Norm 计算四元数范数。
func (q Quaternion) Norm() float64 {
	return math.Sqrt(q.W*q.W + q.X*q.X + q.Y*q.Y + q.Z*q.Z)
}

// IsUnit 判断是否为单位四元数（容差 tol 内）。
func (q Quaternion) IsUnit(tol float64) bool {
	return math.Abs(q.Norm()-1.0) <= tol
}

// Normalize 归一化为单位四元数；全零四元数返回错误。
func (q Quaternion) Normalize() (Quaternion, error) {
	n := q.Norm()
	if n == 0 || math.IsNaN(n) {
		return Quaternion{}, fmt.Errorf("zero or NaN norm")
	}
	inv := 1.0 / n
	return Quaternion{W: q.W * inv, X: q.X * inv, Y: q.Y * inv, Z: q.Z * inv}, nil
}

// Mul 四元数乘法（Hamilton 积）。
func (q Quaternion) Mul(r Quaternion) Quaternion {
	return Quaternion{
		W: q.W*r.W - q.X*r.X - q.Y*r.Y - q.Z*r.Z,
		X: q.W*r.X + q.X*r.W + q.Y*r.Z - q.Z*r.Y,
		Y: q.W*r.Y - q.X*r.Z + q.Y*r.W + q.Z*r.X,
		Z: q.W*r.Z + q.X*r.Y - q.Y*r.X + q.Z*r.W,
	}
}

// Conjugate 返回共轭四元数 (w, -x, -y, -z)。
func (q Quaternion) Conjugate() Quaternion {
	return Quaternion{W: q.W, X: -q.X, Y: -q.Y, Z: -q.Z}
}

// Inverse 返回逆四元数（单位四元数情形即共轭）。
func (q Quaternion) Inverse() (Quaternion, error) {
	n := q.Norm()
	if n == 0 {
		return Quaternion{}, fmt.Errorf("singular quaternion")
	}
	c := q.Conjugate()
	inv := 1.0 / (n * n)
	return Quaternion{W: c.W * inv, X: c.X * inv, Y: c.Y * inv, Z: c.Z * inv}, nil
}

// Dot 两四元数内积（符号检测：dot < 0 表示双覆盖翻转）。
func (q Quaternion) Dot(r Quaternion) float64 {
	return q.W*r.W + q.X*r.X + q.Y*r.Y + q.Z*r.Z
}

// AngleBetween 两单位四元数之间的最小旋转角（弧度，范围 [0, π]）。
// 先做符号归一保证角度取最短路径。
func AngleBetween(a, b Quaternion) float64 {
	d := a.Dot(b)
	if d < 0 {
		d = -d
	}
	if d > 1 {
		d = 1
	}
	return 2 * math.Acos(d)
}

// Deg 弧度转角度。
func Deg(rad float64) float64 { return rad * 180.0 / math.Pi }

// Rad 角度转弧度。
func Rad(deg float64) float64 { return deg * math.Pi / 180.0 }
