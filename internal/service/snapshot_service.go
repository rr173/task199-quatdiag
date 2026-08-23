package service

import (
	"context"

	"task199-quatdiag/internal/model"
)

// ListSnapshots 列出诊断快照（按流过滤可选）。
func (s *Service) ListSnapshots(ctx context.Context, streamID string) ([]*model.DiagnosisSnapshot, error) {
	return s.Snapshot.List(ctx, streamID)
}

// GetSnapshot 查询诊断快照详情。
func (s *Service) GetSnapshot(ctx context.Context, id int64) (*model.DiagnosisSnapshot, error) {
	return s.Snapshot.Get(ctx, id)
}

// CreateSnapshot 创建诊断快照草稿（冻结当前异常段）。
func (s *Service) CreateSnapshot(ctx context.Context, streamID string) (*model.DiagnosisSnapshot, error) {
	return s.Snapshot.Create(ctx, streamID)
}

// PublishSnapshot 发布快照草稿（旧发布快照被替代）。
func (s *Service) PublishSnapshot(ctx context.Context, id int64) (*model.DiagnosisSnapshot, error) {
	return s.Snapshot.Publish(ctx, id)
}

// PublishSnapshotRevision 创建并发布修订快照（迟到样本触发路径）。
func (s *Service) PublishSnapshotRevision(ctx context.Context, streamID string) (*model.DiagnosisSnapshot, error) {
	return s.Snapshot.PublishRevision(ctx, streamID)
}
