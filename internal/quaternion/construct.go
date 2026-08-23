package quaternion

import "math"

// FromAxisAngle 从旋转轴（单位向量）与角度（弧度）构造四元数。
// q = (cos(θ/2), axis*sin(θ/2))。
func FromAxisAngle(axis [3]float64, angleRad float64) Quaternion {
	n := math.Sqrt(axis[0]*axis[0] + axis[1]*axis[1] + axis[2]*axis[2])
	if n == 0 {
		return Identity()
	}
	half := angleRad / 2
	s := math.Sin(half) / n
	return Quaternion{
		W: math.Cos(half),
		X: axis[0] * s,
		Y: axis[1] * s,
		Z: axis[2] * s,
	}
}

// FromEulerZXZ 从 ZXZ 欧拉角（弧度）构造四元数：q = Rz(ψ)·Rx(θ)·Rz(φ)。
func FromEulerZXZ(psi, theta, phi float64) Quaternion {
	qz1 := FromAxisAngle([3]float64{0, 0, 1}, psi)
	qx := FromAxisAngle([3]float64{1, 0, 0}, theta)
	qz2 := FromAxisAngle([3]float64{0, 0, 1}, phi)
	return qz1.Mul(qx).Mul(qz2)
}

// RotateByZ 绕 Z 轴旋转 angleRad 弧度（左乘：q' = q ⊗ Rz(angle)）。
// 用于生成连续旋转的遥测样本流。
func (q Quaternion) RotateByZ(angleRad float64) Quaternion {
	rz := FromAxisAngle([3]float64{0, 0, 1}, angleRad)
	return q.Mul(rz)
}

// RotateByAxis 绕任意单位轴旋转 angleRad 弧度。
func (q Quaternion) RotateByAxis(axis [3]float64, angleRad float64) Quaternion {
	return q.Mul(FromAxisAngle(axis, angleRad))
}

// Scale 对四元数做标量缩放（用于注入范数漂移样本）。
func (q Quaternion) Scale(f float64) Quaternion {
	return Quaternion{W: q.W * f, X: q.X * f, Y: q.Y * f, Z: q.Z * f}
}

// Negate 取负（用于注入符号翻转样本）。
func (q Quaternion) Negate() Quaternion {
	return Quaternion{W: -q.W, X: -q.X, Y: -q.Y, Z: -q.Z}
}
