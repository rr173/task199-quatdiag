// Package attitude 姿态校验模块：对按源序号排序的样本流执行
// 归一化、符号连续与角速度上限三段校验，产出逐样本判定。
//
// 校验参考维护规则：
//   - valid 与 jump 样本更新参考四元数与参考时间戳；
//   - norm_fail 样本（数据不可信）不更新参考；
//   - sign_flip 在 warn 策略下经符号归一后更新参考，reject 策略下不更新。
package attitude

import (
	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/quaternion"
)

// Policy 校验策略（由阈值版本派生）。
type Policy struct {
	NormTolerance  float64
	RateMaxDegSec  float64
	SignFlipPolicy string // warn | reject
}

// SampleVerdict 单样本校验判定。
type SampleVerdict struct {
	Seq    int64
	Status model.SampleStatus
	Reason string
}

// Validator 姿态校验器（无状态，可并发复用）。
type Validator struct {
	policy Policy
}

// NewValidator 构造校验器。
func NewValidator(p Policy) *Validator { return &Validator{policy: p} }

// Policy 返回当前校验策略。
func (v *Validator) Policy() Policy { return v.policy }

// Validate 校验一批已排序样本（seq 升序）。
// 返回与输入等长的判定列表。
func (v *Validator) Validate(samples []*model.AttitudeSample) []SampleVerdict {
	out := make([]SampleVerdict, 0, len(samples))
	var lastQ *quaternion.Quaternion
	var lastTS float64
	hasRef := false

	for _, s := range samples {
		q := quaternion.Quaternion{W: s.QW, X: s.QX, Y: s.QY, Z: s.QZ}

		// 1) 时间戳错序（相对上一有效样本回退）。
		if hasRef && s.TimestampSec < lastTS {
			out = append(out, SampleVerdict{Seq: s.SourceSeq, Status: model.SampleOutOfOrder,
				Reason: "timestamp regresses"})
			continue
		}
		// 2) 归一化校验。
		nr := quaternion.CheckNorm(q, v.policy.NormTolerance)
		if !nr.OK {
			out = append(out, SampleVerdict{Seq: s.SourceSeq, Status: model.SampleNormFail,
				Reason: "norm deviation"} )
			continue
		}
		// 3) 符号连续校验（双覆盖）。
		if hasRef {
			sr := quaternion.CheckSign(q, *lastQ)
			if !sr.OK && v.policy.SignFlipPolicy == "reject" {
				out = append(out, SampleVerdict{Seq: s.SourceSeq, Status: model.SampleSignFlip,
					Reason: "sign flip rejected by policy"})
				continue
			}
			if !sr.OK {
				out = append(out, SampleVerdict{Seq: s.SourceSeq, Status: model.SampleSignFlip,
					Reason: "sign flip detected (warn)"})
				// warn 策略：符号归一化后作为新参考继续比较，样本判定不再变化。
				q = quaternion.SignNormalize(q, *lastQ)
				lastQ = &q
				lastTS = s.TimestampSec
				hasRef = true
				continue
			}
		}
		// 4) 角速度校验。
		if hasRef && s.TimestampSec > lastTS {
			rate, err := quaternion.EstimateAngularRate(*lastQ, q, s.TimestampSec-lastTS)
			if err == nil && rate > v.policy.RateMaxDegSec {
				out = append(out, SampleVerdict{Seq: s.SourceSeq, Status: model.SampleJump,
					Reason: "angular rate exceeds limit"})
				// jump 样本仍是合法姿态，更新参考继续比较。
				lastQ = &q
				lastTS = s.TimestampSec
				continue
			}
		}
		// 5) 有效。
		out = append(out, SampleVerdict{Seq: s.SourceSeq, Status: model.SampleValid, Reason: ""})
		lastQ = &q
		lastTS = s.TimestampSec
		hasRef = true
	}
	return out
}
