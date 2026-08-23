package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"task199-quatdiag/internal/model"
)

// InsertSegment 插入异常段，返回自增 ID。
func (s *Store) InsertSegment(ctx context.Context, seg *model.AnomalySegment) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO anomaly_segments (stream_id, kind, start_seq, end_seq, count, severity, status, reason, threshold_version, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		seg.StreamID, string(seg.Kind), seg.StartSeq, seg.EndSeq, seg.Count, string(seg.Severity),
		string(seg.Status), seg.Reason, seg.ThresholdVersion, tsFormat(seg.CreatedAt), tsFormat(seg.UpdatedAt))
	if err != nil {
		return 0, fmt.Errorf("insert segment: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("segment last id: %w", err)
	}
	seg.ID = id
	return id, nil
}

// GetSegment 按 ID 查询异常段。
func (s *Store) GetSegment(ctx context.Context, id int64) (*model.AnomalySegment, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, stream_id, kind, start_seq, end_seq, count, severity, status, reason, threshold_version, created_at, updated_at
		 FROM anomaly_segments WHERE id=?`, id)
	seg, err := scanSegment(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrAnomalyNotFound
	}
	return seg, err
}

// ListSegments 查询异常段（按流/类型/状态过滤）。
func (s *Store) ListSegments(ctx context.Context, streamID, kind, status string) ([]*model.AnomalySegment, error) {
	q := `SELECT id, stream_id, kind, start_seq, end_seq, count, severity, status, reason, threshold_version, created_at, updated_at
	      FROM anomaly_segments WHERE 1=1`
	args := []any{}
	if streamID != "" {
		q += ` AND stream_id=?`
		args = append(args, streamID)
	}
	if kind != "" {
		q += ` AND kind=?`
		args = append(args, kind)
	}
	if status != "" {
		q += ` AND status=?`
		args = append(args, status)
	}
	q += ` ORDER BY id`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list segments: %w", err)
	}
	defer rows.Close()
	var out []*model.AnomalySegment
	for rows.Next() {
		seg, err := scanSegment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, seg)
	}
	return out, rows.Err()
}

// UpdateSegmentStatus 更新异常段状态。
func (s *Store) UpdateSegmentStatus(ctx context.Context, id int64, status model.SegmentStatus) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE anomaly_segments SET status=?, updated_at=? WHERE id=?`,
		string(status), tsFormat(nowUTC()), id)
	if err != nil {
		return fmt.Errorf("update segment: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrAnomalyNotFound
	}
	return nil
}

// OverlapsExisting 检查流内是否存在与给定序号区间相交的同类型区段
// （用于诊断幂等：避免重复生成覆盖同一样本的区段）。
func (s *Store) OverlapsExisting(ctx context.Context, streamID string, kind model.SegmentKind, startSeq, endSeq int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM anomaly_segments
		 WHERE stream_id=? AND kind=? AND status IN ('observing','confirmed')
		   AND start_seq <= ? AND end_seq >= ?`,
		streamID, string(kind), endSeq, startSeq).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("overlap check: %w", err)
	}
	return n > 0, nil
}

func scanSegment(r rowScanner) (*model.AnomalySegment, error) {
	var seg model.AnomalySegment
	var kind, severity, status, reason, ca, ua string
	if err := r.Scan(&seg.ID, &seg.StreamID, &kind, &seg.StartSeq, &seg.EndSeq, &seg.Count,
		&severity, &status, &reason, &seg.ThresholdVersion, &ca, &ua); err != nil {
		return nil, err
	}
	seg.Kind = model.SegmentKind(kind)
	seg.Severity = model.Severity(severity)
	seg.Status = model.SegmentStatus(status)
	seg.Reason = reason
	seg.CreatedAt, _ = tsParse(ca)
	seg.UpdatedAt, _ = tsParse(ua)
	return &seg, nil
}
