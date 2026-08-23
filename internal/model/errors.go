package model

import "errors"

// 领域错误：service 层将错误映射为 HTTP 状态码。
var (
	// ErrStreamNotFound 遥测流不存在。
	ErrStreamNotFound = errors.New("stream not found")
	// ErrStreamSealed 遥测流已封存，禁止修改。
	ErrStreamSealed = errors.New("stream sealed: modification rejected")
	// ErrStreamGap 遥测流存在未补齐的源序号缺口。
	ErrStreamGap = errors.New("stream has unfilled source gap")
	// ErrSeqConflict 源序号冲突：同一序号写入不同内容。
	ErrSeqConflict = errors.New("source seq conflict: content differs from existing sample")
	// ErrSeqPast 源序号落后于当前已写入序号（重复且内容一致应走幂等路径）。
	ErrSeqPast = errors.New("source seq already written")
	// ErrZeroQuaternion 四元数全零：无姿态意义。
	ErrZeroQuaternion = errors.New("zero quaternion rejected")
	// ErrFutureTimestamp 样本时间戳晚于系统时间容差。
	ErrFutureTimestamp = errors.New("timestamp in future beyond tolerance")
	// ErrTimestampRegress 时间戳早于同流前一已诊断样本（错序）。
	ErrTimestampRegress = errors.New("timestamp regresses against prior sample")
	// ErrThresholdNotFound 阈值版本不存在。
	ErrThresholdNotFound = errors.New("threshold version not found")
	// ErrSnapshotNotFound 诊断快照不存在。
	ErrSnapshotNotFound = errors.New("snapshot not found")
	// ErrSnapshotCorrupt 诊断快照持久化明细损坏。
	ErrSnapshotCorrupt = errors.New("snapshot payload corrupt")
	// ErrSnapshotState 快照状态不允许该操作（如重复发布、替代非发布态快照）。
	ErrSnapshotState = errors.New("snapshot state does not allow operation")
	// ErrAnomalyNotFound 异常段不存在。
	ErrAnomalyNotFound = errors.New("anomaly segment not found")
	// ErrInvalidInput 请求输入非法（参数缺失/越界）。
	ErrInvalidInput = errors.New("invalid input")
	// ErrEmptyBatch 批量写入为空。
	ErrEmptyBatch = errors.New("empty sample batch")
)
