package service

import (
	"context"

	"task199-quatdiag/internal/model"
)

// ListAnomalies 查询异常段（按流/类型/状态过滤，空值不过滤）。
func (s *Service) ListAnomalies(ctx context.Context, streamID, kind, status string) ([]*model.AnomalySegment, error) {
	return s.Anomaly.List(ctx, streamID, kind, status)
}

// GetAnomaly 查询异常段详情。
func (s *Service) GetAnomaly(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	return s.Anomaly.Get(ctx, id)
}

// ConfirmAnomaly 确认异常段（observing -> confirmed）。
func (s *Service) ConfirmAnomaly(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	return s.Anomaly.Confirm(ctx, id)
}

// IgnoreAnomaly 忽略异常段（observing -> ignored）。
func (s *Service) IgnoreAnomaly(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	return s.Anomaly.Ignore(ctx, id)
}

// ArchiveAnomaly 归档异常段（confirmed/ignored -> archived）。
func (s *Service) ArchiveAnomaly(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	return s.Anomaly.Archive(ctx, id)
}
