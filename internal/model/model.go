// Package model 定义卫星姿态四元数异常诊断服务的领域实体、
// 状态机常量与共享错误。
//
// 领域边界：
//   - TelemetryStream   遥测流（数据源生命周期）
//   - AttitudeSample    姿态样本（四元数 + 源序号 + 时间戳）
//   - AnomalySegment    异常段（连续异常样本的聚合区段）
//   - ThresholdVersion  阈值版本（校验策略的不可变版本）
//   - DiagnosisSnapshot 诊断快照（冻结的诊断结论，可发布/替代）
package model

import (
	"encoding/json"
	"fmt"
	"time"
)

// 遥测流状态机：receiving -> gap -> receiving（补齐缺口后回退）-> validated -> sealed。
// sealed 为终态：封存后拒绝任何样本写入与诊断变更。
type StreamStatus string

const (
	StreamReceiving StreamStatus = "receiving" // 接收中：正常接收样本
	StreamGap       StreamStatus = "gap"       // 缺口：检测到源序号缺口，等待补齐
	StreamValidated StreamStatus = "validated" // 已校验：缺口全部补齐
	StreamSealed    StreamStatus = "sealed"    // 已封存：只读终态
)

// 姿态样本状态机：pending（待排序/待诊断）经诊断流水线后落定为
// valid / jump / norm_fail / sign_flip / out_of_order；
// duplicate 由幂等写入直接判定，不进入诊断队列。
type SampleStatus string

const (
	SamplePending      SampleStatus = "pending"       // 待排序（已写入、未诊断）
	SampleValid        SampleStatus = "valid"         // 有效：通过全部校验
	SampleJump         SampleStatus = "jump"          // 跳变：角速度超过阈值
	SampleNormFail     SampleStatus = "norm_fail"     // 归一化失败：范数偏离单位圆
	SampleSignFlip     SampleStatus = "sign_flip"     // 符号翻转：四元数双覆盖翻转
	SampleOutOfOrder   SampleStatus = "out_of_order"  // 错序：时间戳不单调
	SampleDuplicate    SampleStatus = "duplicate"     // 重复：源序号已存在
)

// 异常段状态机：observing -> confirmed / ignored -> archived。
type SegmentStatus string

const (
	SegmentObserving SegmentStatus = "observing" // 观察中：诊断自动生成
	SegmentConfirmed SegmentStatus = "confirmed" // 已确认：工程师复核认可
	SegmentIgnored   SegmentStatus = "ignored"   // 已忽略：工程师判定非异常
	SegmentArchived  SegmentStatus = "archived"  // 已归档：终态
)

// 异常段类型：诊断器可产出的异常类别。
type SegmentKind string

const (
	KindNormDrift     SegmentKind = "norm_drift"     // 归一化漂移
	KindSignFlip      SegmentKind = "sign_flip"      // 符号翻转
	KindRateJump      SegmentKind = "angular_rate_jump" // 角速度跳变
	KindOutOfOrder    SegmentKind = "out_of_order"   // 时间戳错序
)

// 严重度分级：由区段长度与类型共同决定。
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// 诊断快照状态机：draft -> published -> superseded。
type SnapshotStatus string

const (
	SnapshotDraft      SnapshotStatus = "draft"
	SnapshotPublished  SnapshotStatus = "published"
	SnapshotSuperseded SnapshotStatus = "superseded"
)

// 姿态模式：决定默认角速度上限等初始阈值。
type AttitudeMode string

const (
	ModeSunPointing   AttitudeMode = "sun_pointing"   // 对日定向
	ModeEarthPointing AttitudeMode = "earth_pointing" // 对地定向
	ModeInertial      AttitudeMode = "inertial"       // 惯性稳定
	ModeSpin          AttitudeMode = "spin"           // 自旋稳定
)

// TelemetryStream 遥测流：数据源生命周期实体。
// cursor_seq 为已诊断样本的最大源序号（排序游标，重启续传依据）；
// last_seq 为已写入样本的最大源序号（幂等判定依据）。
type TelemetryStream struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Mode       AttitudeMode `json:"mode"`
	Status     StreamStatus `json:"status"`
	CursorSeq  int64        `json:"cursor_seq"`
	LastSeq    int64        `json:"last_seq"`
	SampleCnt  int64        `json:"sample_cnt"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// AttitudeSample 姿态样本：四元数遥测原始记录。
type AttitudeSample struct {
	ID          int64        `json:"id"`
	StreamID    string       `json:"stream_id"`
	SourceSeq   int64        `json:"source_seq"`
	TimestampSec float64     `json:"timestamp_sec"`
	QW          float64      `json:"qw"`
	QX          float64      `json:"qx"`
	QY          float64      `json:"qy"`
	QZ          float64      `json:"qz"`
	Status      SampleStatus `json:"status"`
	Reason      string       `json:"reason,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
}

// AnomalySegment 异常段：连续异常样本的聚合区段。
// 区段记录当时生效的阈值版本号，保证历史结论可溯源。
type AnomalySegment struct {
	ID               int64        `json:"id"`
	StreamID         string       `json:"stream_id"`
	Kind             SegmentKind  `json:"kind"`
	StartSeq         int64        `json:"start_seq"`
	EndSeq           int64        `json:"end_seq"`
	Count            int64        `json:"count"`
	Severity         Severity     `json:"severity"`
	Status           SegmentStatus `json:"status"`
	Reason           string       `json:"reason,omitempty"`
	ThresholdVersion int          `json:"threshold_version"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

// ThresholdVersion 阈值版本：校验策略的不可变版本，激活后唯一生效。
type ThresholdVersion struct {
	ID                   int64        `json:"id"`
	Version              int          `json:"version"`
	NormTolerance        float64      `json:"norm_tolerance"`
	AngularRateMaxDegSec float64      `json:"angular_rate_max_deg_per_sec"`
	SignFlipPolicy       string       `json:"sign_flip_policy"` // warn | reject
	Active               bool         `json:"active"`
	Note                 string       `json:"note,omitempty"`
	CreatedAt            time.Time    `json:"created_at"`
}

// SnapshotSegment 快照明细：发布时冻结的区段引用（含当时状态），
// 保证已发布快照不被后到的样本修改、忽略或归档操作覆盖。
type SnapshotSegment struct {
	SegmentID int64        `json:"segment_id"`
	Kind      SegmentKind  `json:"kind"`
	StartSeq  int64        `json:"start_seq"`
	EndSeq    int64        `json:"end_seq"`
	Status    SegmentStatus `json:"status"`
	Severity  Severity     `json:"severity"`
}

// DiagnosisSnapshot 诊断快照：冻结的诊断结论。
type DiagnosisSnapshot struct {
	ID               int64             `json:"id"`
	StreamID         string            `json:"stream_id"`
	ThresholdVersion int               `json:"threshold_version"`
	Status           SnapshotStatus    `json:"status"`
	Summary          string            `json:"summary"`
	SegmentCount     int               `json:"segment_count"`
	AnomalySamples   int64             `json:"anomaly_samples"`
	TotalSamples     int64             `json:"total_samples"`
	Segments         []SnapshotSegment `json:"segments"`
	CreatedAt        time.Time         `json:"created_at"`
	PublishedAt      *time.Time        `json:"published_at,omitempty"`
	SupersededBy     *int64            `json:"superseded_by,omitempty"`
}

// SegmentsJSON 序列化辅助：快照明细在 SQLite 中以 JSON 文本存储。
func SegmentsToJSON(segs []SnapshotSegment) (string, error) {
	if segs == nil {
		segs = []SnapshotSegment{}
	}
	b, err := json.Marshal(segs)
	if err != nil {
		return "", fmt.Errorf("marshal segments: %w", err)
	}
	return string(b), nil
}

// SegmentsFromJSON 反序列化快照明细。
func SegmentsFromJSON(raw string) ([]SnapshotSegment, error) {
	var segs []SnapshotSegment
	if err := json.Unmarshal([]byte(raw), &segs); err != nil {
		return nil, fmt.Errorf("unmarshal segments: %w", err)
	}
	if segs == nil {
		panic("snapshot segments payload is null")
	}
	return segs, nil
}
