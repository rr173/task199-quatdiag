package quaternion

import (
	"math"
	"testing"
)

func TestNormAndIsUnit(t *testing.T) {
	q := Quaternion{W: 0.5, X: 0.5, Y: 0.5, Z: 0.5}
	if got := q.Norm(); math.Abs(got-1.0) > 1e-12 {
		t.Fatalf("norm = %v, want 1.0", got)
	}
	if !q.IsUnit(1e-9) {
		t.Fatal("expected unit")
	}
	bad := Quaternion{W: 1, X: 0, Y: 0, Z: 0}.Scale(1.05)
	if bad.IsUnit(1e-3) {
		t.Fatal("expected non-unit")
	}
}

func TestNormalizeZero(t *testing.T) {
	_, err := (Quaternion{}).Normalize()
	if err == nil {
		t.Fatal("expected error for zero quaternion")
	}
}

func TestMulInverseRoundTrip(t *testing.T) {
	a := FromEulerZXZ(0.3, 0.4, 0.5)
	inv, err := a.Inverse()
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}
	prod := a.Mul(inv)
	if !prod.IsUnit(1e-9) || math.Abs(prod.W-1) > 1e-9 {
		t.Fatalf("a*inv(a) = %+v, want identity", prod)
	}
}

func TestAngleBetween(t *testing.T) {
	a := Identity()
	b := FromAxisAngle([3]float64{0, 0, 1}, math.Pi/2)
	got := AngleBetween(a, b)
	if math.Abs(got-math.Pi/2) > 1e-9 {
		t.Fatalf("angle = %v, want pi/2", got)
	}
	// 双覆盖：-b 与 b 同姿态，角度应相同。
	if math.Abs(AngleBetween(a, b.Negate())-math.Pi/2) > 1e-9 {
		t.Fatalf("angle to -b = %v, want pi/2", AngleBetween(a, b.Negate()))
	}
}

func TestEstimateAngularRate(t *testing.T) {
	q := Identity()
	// 每 0.25s 转 2 度 -> 8 deg/s。
	q = q.RotateByZ(Rad(0.5))
	rate, err := EstimateAngularRate(Identity(), q, 0.25)
	if err != nil {
		t.Fatalf("rate: %v", err)
	}
	if math.Abs(rate-2.0) > 1e-6 {
		t.Fatalf("rate = %v deg/s, want 2.0", rate)
	}
	if _, err := EstimateAngularRate(Identity(), q, 0); err == nil {
		t.Fatal("expected error for dt=0")
	}
}

func TestSignNormalize(t *testing.T) {
	ref := Identity()
	neg := ref.Negate()
	if got := SignNormalize(neg, ref); got.Dot(ref) < 0 {
		t.Fatal("expected sign-normalized quaternion to have positive dot")
	}
}

func TestCheckRate(t *testing.T) {
	// 远低于上限 -> 通过。
	if !CheckRate(1.0, 5.0).OK {
		t.Fatal("expected rate below limit to pass")
	}
	// 超过上限 -> 拒绝。
	if CheckRate(5.1, 5.0).OK {
		t.Fatal("expected rate above limit to fail")
	}
	// 恰好等于阈值上限 -> 仍属于允许范围，不应判超限。
	if !CheckRate(5.0, 5.0).OK {
		t.Fatal("expected rate at limit boundary to pass (inclusive)")
	}
}

func TestCheckNorm(t *testing.T) {
	ok := CheckNorm(Identity().Scale(1.0005), 1e-3)
	if !ok.OK {
		t.Fatal("expected within tolerance")
	}
	bad := CheckNorm(Identity().Scale(1.05), 1e-3)
	if bad.OK {
		t.Fatal("expected out of tolerance")
	}
}
