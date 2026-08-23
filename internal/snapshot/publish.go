package snapshot

import (
	"context"
	"fmt"

	"task199-quatdiag/internal/model"
)

// Publish 发布快照草稿：
//   - 该流已发布的旧快照全部标记 superseded（替代语义）；
//   - 草稿状态置为 published 并记录发布时间。
func (s *Service) Publish(ctx context.Context, id int64) (*model.DiagnosisSnapshot, error) {
	snap, err := s.store.GetSnapshot(ctx, id)
	if err != nil {
		return nil, err
	}
	if snap.Status != model.SnapshotDraft {
		return nil, fmt.Errorf("%w: snapshot %d is %s", model.ErrSnapshotState, id, snap.Status)
	}
	// 替代旧的已发布快照。
	published, err := s.store.PublishedSnapshots(ctx, snap.StreamID)
	if err != nil {
		return nil, err
	}
	for _, old := range published {
		if old.ID == snap.ID {
			continue
		}
		if err := old.Supersede(snap.ID); err != nil {
			return nil, fmt.Errorf("supersede snapshot %d: %w", old.ID, err)
		}
		if err := s.store.UpdateSnapshot(ctx, old); err != nil {
			return nil, err
		}
	}
	if err := snap.Publish(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSnapshot(ctx, snap); err != nil {
		return nil, err
	}
	return snap, nil
}

// PublishRevision 便捷入口：创建基于当前状态的修订快照并立即发布
// （用于"迟到样本触发修订快照"语义）。
func (s *Service) PublishRevision(ctx context.Context, streamID string) (*model.DiagnosisSnapshot, error) {
	snap, err := s.Create(ctx, streamID)
	if err != nil {
		return nil, err
	}
	return s.Publish(ctx, snap.ID)
}

// Get 按 ID 查询快照。
func (s *Service) Get(ctx context.Context, id int64) (*model.DiagnosisSnapshot, error) {
	return s.store.GetSnapshot(ctx, id)
}

// List 列出快照（按流过滤可选）。
func (s *Service) List(ctx context.Context, streamID string) ([]*model.DiagnosisSnapshot, error) {
	return s.store.ListSnapshots(ctx, streamID)
}
