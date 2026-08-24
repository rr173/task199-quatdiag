package snapshot

import (
	"context"
	"database/sql"
	"fmt"

	"task199-quatdiag/internal/model"
)

// Publish 发布快照草稿：
//   - 该流已发布的旧快照全部标记 superseded（替代语义）并持久化；
//   - 草稿状态置为 published 并记录发布时间。
//
// 全程在单事务内完成：替代标记与发布要么一起成功，要么一起回滚，
// 避免出现旧快照仍为 published、新快照也为 published 的"多当前版本"状态。
func (s *Service) Publish(ctx context.Context, id int64) (*model.DiagnosisSnapshot, error) {
	var published *model.DiagnosisSnapshot
	err := s.store.ExecTx(ctx, func(tx *sql.Tx) error {
		snap, err := s.store.TxGetSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if snap.Status != model.SnapshotDraft {
			return fmt.Errorf("%w: snapshot %d is %s", model.ErrSnapshotState, id, snap.Status)
		}
		// 替代旧的已发布快照（含跨修订发布：所有仍为 published 的旧快照）。
		oldPubs, err := s.store.TxPublishedSnapshots(ctx, tx, snap.StreamID)
		if err != nil {
			return err
		}
		for _, old := range oldPubs {
			if old.ID == snap.ID {
				continue
			}
			if err := old.Supersede(snap.ID); err != nil {
				return fmt.Errorf("supersede snapshot %d: %w", old.ID, err)
			}
			if err := s.store.TxUpdateSnapshot(ctx, tx, old); err != nil {
				return fmt.Errorf("persist supersede snapshot %d: %w", old.ID, err)
			}
		}
		if err := snap.Publish(); err != nil {
			return err
		}
		if err := s.store.TxUpdateSnapshot(ctx, tx, snap); err != nil {
			return err
		}
		published = snap
		return nil
	})
	if err != nil {
		return nil, err
	}
	return published, nil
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
