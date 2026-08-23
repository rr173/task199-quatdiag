package anomaly

import (
	"context"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

// Service 异常区段生命周期服务。
type Service struct {
	store *store.Store
}

// NewService 构造异常区段服务。
func NewService(st *store.Store) *Service { return &Service{store: st} }

// Get 按 ID 查询区段。
func (s *Service) Get(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	return s.store.GetSegment(ctx, id)
}

// List 查询区段（按流/类型/状态过滤，空值不过滤）。
func (s *Service) List(ctx context.Context, streamID, kind, status string) ([]*model.AnomalySegment, error) {
	return s.store.ListSegments(ctx, streamID, kind, status)
}

// Confirm 确认区段：observing -> confirmed。
func (s *Service) Confirm(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	seg, err := s.store.GetSegment(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := seg.Confirm(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSegmentStatus(ctx, id, seg.Status); err != nil {
		return nil, err
	}
	return seg, nil
}

// Ignore 忽略区段：observing -> ignored。
func (s *Service) Ignore(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	seg, err := s.store.GetSegment(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := seg.Ignore(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSegmentStatus(ctx, id, seg.Status); err != nil {
		return nil, err
	}
	return seg, nil
}

// Archive 归档区段：confirmed/ignored -> archived。
func (s *Service) Archive(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	seg, err := s.store.GetSegment(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := seg.Archive(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSegmentStatus(ctx, id, seg.Status); err != nil {
		return nil, err
	}
	return seg, nil
}

// CountByKind 按类型统计（用于快照摘要）。
func (s *Service) CountByKind(ctx context.Context, streamID string) (map[model.SegmentKind]int, error) {
	segs, err := s.store.ListSegments(ctx, streamID, "", "")
	if err != nil {
		return nil, err
	}
	out := map[model.SegmentKind]int{}
	for _, seg := range segs {
		if seg.Status == model.SegmentArchived {
			continue
		}
		out[seg.Kind]++
	}
	return out, nil
}

// DescribeKind 返回类型的中文可解释描述（异常原因说明）。
func DescribeKind(k model.SegmentKind) string {
	switch k {
	case model.KindNormDrift:
		return "四元数范数偏离单位圆，指示姿态解算器数值漂移或数据通道错误"
	case model.KindSignFlip:
		return "相邻样本四元数符号翻转（双覆盖），指示遥测符号约定不一致"
	case model.KindRateJump:
		return "角速度超过阈值上限，指示姿态突变或机动超限"
	case model.KindOutOfOrder:
		return "时间戳回退错序，指示数据重放或通道乱序"
	default:
		return "未知异常"
	}
}
