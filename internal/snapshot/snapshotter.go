// Package snapshot 诊断快照：把流在某一阈值版本下的诊断结论冻结为
// 不可变快照，支持草稿 -> 发布 -> 替代的生命周期。
//
// 不变量：已发布快照的内容（区段明细、统计）在后到的样本写入、
// 区段忽略/归档等操作下保持不变；新结论通过发布修订快照表达，
// 旧快照被标记为 superseded。
package snapshot

import (
	"context"
	"fmt"
	"strings"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

// Service 快照服务。
type Service struct {
	store *store.Store
}

// NewService 构造快照服务。
func NewService(st *store.Store) *Service { return &Service{store: st} }

// Create 创建快照草稿：
//   - 引用流当前总样本数与生效阈值版本；
//   - 聚合该流全部未归档异常段为冻结明细；
//   - 生成按类型统计的摘要。
func (s *Service) Create(ctx context.Context, streamID string) (*model.DiagnosisSnapshot, error) {
	st, err := s.store.GetStream(ctx, streamID)
	if err != nil {
		return nil, err
	}
	tv, err := s.store.GetActiveThreshold(ctx)
	if err != nil {
		return nil, fmt.Errorf("active threshold required: %w", err)
	}
	segs, err := s.store.ListSegments(ctx, streamID, "", "")
	if err != nil {
		return nil, err
	}
	active := make([]*model.AnomalySegment, 0, len(segs))
	for _, seg := range segs {
		if seg.Status != model.SegmentArchived {
			active = append(active, seg)
		}
	}
	frozen := Freeze(active)
	snap := model.NewDiagnosisSnapshot(streamID, tv.Version,
		BuildSummary(streamID, frozen), st.SampleCnt)
	var anomalySamples int64
	for _, f := range frozen {
		anomalySamples += f.EndSeq - f.StartSeq + 1
	}
	snap.SetSegments(frozen, anomalySamples)
	if _, err := s.store.InsertSnapshot(ctx, snap); err != nil {
		return nil, err
	}
	return snap, nil
}

// BuildSummary 生成快照摘要：按类型统计未归档异常段。
func BuildSummary(streamID string, frozen []model.SnapshotSegment) string {
	counts := map[model.SegmentKind]int{}
	for _, f := range frozen {
		counts[f.Kind]++
	}
	parts := []string{}
	for _, k := range []model.SegmentKind{
		model.KindNormDrift, model.KindSignFlip, model.KindRateJump, model.KindOutOfOrder,
	} {
		if n := counts[k]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s:%d", k, n))
		}
	}
	if len(parts) == 0 {
		return fmt.Sprintf("stream %s: no anomaly segments", streamID)
	}
	return fmt.Sprintf("stream %s: %s", streamID, strings.Join(parts, ", "))
}
