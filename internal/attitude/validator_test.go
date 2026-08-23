package attitude

import (
	"testing"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/quaternion"
)

func mkSample(seq int64, ts float64, q quaternion.Quaternion) *model.AttitudeSample {
	return &model.AttitudeSample{
		StreamID: "s", SourceSeq: seq, TimestampSec: ts,
		QW: q.W, QX: q.X, QY: q.Y, QZ: q.Z, Status: model.SamplePending,
	}
}

// 正常旋转流 + 注入符号翻转与范数漂移。
func TestValidateDetectsSignFlipAndNormDrift(t *testing.T) {
	v := NewValidator(Policy{NormTolerance: 1e-3, RateMaxDegSec: 5, SignFlipPolicy: "warn"})
	q := quaternion.Identity()
	samples := []*model.AttitudeSample{}
	base := 1000.0
	for seq := int64(1); seq <= 6; seq++ {
		q = q.RotateByZ(quaternion.Rad(0.5))
		cur := q
		if seq == 4 {
			cur = cur.Negate()
		}
		if seq == 5 {
			cur = cur.Scale(1.05)
		}
		samples = append(samples, mkSample(seq, base+float64(seq)*0.25, cur))
	}
	verdicts := v.Validate(samples)
	got := map[int64]model.SampleStatus{}
	for _, vd := range verdicts {
		got[vd.Seq] = vd.Status
	}
	if got[4] != model.SampleSignFlip {
		t.Fatalf("seq4 want sign_flip, got %s", got[4])
	}
	if got[5] != model.SampleNormFail {
		t.Fatalf("seq5 want norm_fail, got %s", got[5])
	}
	if got[1] != model.SampleValid || got[6] != model.SampleValid {
		t.Fatalf("seq1/6 want valid, got %s/%s", got[1], got[6])
	}
}

// 高角速度触发跳变。
func TestValidateDetectsRateJump(t *testing.T) {
	v := NewValidator(Policy{NormTolerance: 1e-3, RateMaxDegSec: 1, SignFlipPolicy: "warn"})
	q := quaternion.Identity()
	samples := []*model.AttitudeSample{}
	base := 1000.0
	for seq := int64(1); seq <= 3; seq++ {
		// 每 0.25s 转 5 度 -> 20 deg/s > 1 deg/s。
		q = q.RotateByZ(quaternion.Rad(5))
		samples = append(samples, mkSample(seq, base+float64(seq)*0.25, q))
	}
	verdicts := v.Validate(samples)
	if verdicts[1].Status != model.SampleJump {
		t.Fatalf("seq1 want jump, got %s", verdicts[1].Status)
	}
}

// 时间戳回退触发错序。
func TestValidateDetectsOutOfOrder(t *testing.T) {
	v := NewValidator(Policy{NormTolerance: 1e-3, RateMaxDegSec: 5, SignFlipPolicy: "warn"})
	q := quaternion.Identity()
	samples := []*model.AttitudeSample{
		mkSample(1, 1000.0, q),
		mkSample(2, 999.0, q.RotateByZ(quaternion.Rad(0.5))), // 时间回退
		mkSample(3, 1000.5, q.RotateByZ(quaternion.Rad(1.0))),
	}
	verdicts := v.Validate(samples)
	if verdicts[1].Status != model.SampleOutOfOrder {
		t.Fatalf("seq2 want out_of_order, got %s", verdicts[1].Status)
	}
}

// reject 策略下符号翻转不更新参考。
func TestValidateRejectPolicy(t *testing.T) {
	v := NewValidator(Policy{NormTolerance: 1e-3, RateMaxDegSec: 5, SignFlipPolicy: "reject"})
	q := quaternion.Identity()
	samples := []*model.AttitudeSample{
		mkSample(1, 1000.0, q),
		mkSample(2, 1000.25, q.Negate()),
	}
	verdicts := v.Validate(samples)
	if verdicts[1].Status != model.SampleSignFlip {
		t.Fatalf("seq2 want sign_flip under reject policy, got %s", verdicts[1].Status)
	}
}
