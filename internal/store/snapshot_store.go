package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task199-quatdiag/internal/model"
)

// InsertSnapshot 插入诊断快照，返回自增 ID。
func (s *Store) InsertSnapshot(ctx context.Context, snap *model.DiagnosisSnapshot) (int64, error) {
	segsJSON, err := model.SegmentsToJSON(snap.Segments)
	if err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO snapshots (stream_id, threshold_version, status, summary, segment_count, anomaly_samples, total_samples, segments_json, created_at, published_at, superseded_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		snap.StreamID, snap.ThresholdVersion, string(snap.Status), snap.Summary,
		snap.SegmentCount, snap.AnomalySamples, snap.TotalSamples, segsJSON,
		tsFormat(snap.CreatedAt), nullableTime(snap.PublishedAt), nullableInt64(snap.SupersededBy))
	if err != nil {
		return 0, fmt.Errorf("insert snapshot: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("snapshot last id: %w", err)
	}
	snap.ID = id
	return id, nil
}

// GetSnapshot 按 ID 查询诊断快照。
func (s *Store) GetSnapshot(ctx context.Context, id int64) (*model.DiagnosisSnapshot, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, stream_id, threshold_version, status, summary, segment_count, anomaly_samples, total_samples, segments_json, created_at, published_at, superseded_by
		 FROM snapshots WHERE id=?`, id)
	snap, err := scanSnapshot(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrSnapshotNotFound
	}
	return snap, err
}

// TxGetSnapshot 在事务内按 ID 查询诊断快照。
func (s *Store) TxGetSnapshot(ctx context.Context, tx *sql.Tx, id int64) (*model.DiagnosisSnapshot, error) {
	row := tx.QueryRowContext(ctx,
		`SELECT id, stream_id, threshold_version, status, summary, segment_count, anomaly_samples, total_samples, segments_json, created_at, published_at, superseded_by
		 FROM snapshots WHERE id=?`, id)
	snap, err := scanSnapshot(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrSnapshotNotFound
	}
	return snap, err
}

// ListSnapshots 列出快照（按流过滤可选）。
func (s *Store) ListSnapshots(ctx context.Context, streamID string) ([]*model.DiagnosisSnapshot, error) {
	q := `SELECT id, stream_id, threshold_version, status, summary, segment_count, anomaly_samples, total_samples, segments_json, created_at, published_at, superseded_by
	      FROM snapshots`
	args := []any{}
	if streamID != "" {
		q += ` WHERE stream_id=?`
		args = append(args, streamID)
	}
	q += ` ORDER BY id`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list snapshots: %w", err)
	}
	defer rows.Close()
	var out []*model.DiagnosisSnapshot
	for rows.Next() {
		snap, err := scanSnapshot(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, snap)
	}
	return out, rows.Err()
}

// UpdateSnapshot 更新快照（状态/明细/时间）。
func (s *Store) UpdateSnapshot(ctx context.Context, snap *model.DiagnosisSnapshot) error {
	return s.TxUpdateSnapshot(ctx, s.db, snap)
}

// TxUpdateSnapshot 在事务内更新快照（状态/明细/时间）。
func (s *Store) TxUpdateSnapshot(ctx context.Context, runner execer, snap *model.DiagnosisSnapshot) error {
	segsJSON, err := model.SegmentsToJSON(snap.Segments)
	if err != nil {
		return err
	}
	res, err := runner.ExecContext(ctx,
		`UPDATE snapshots SET status=?, summary=?, segment_count=?, anomaly_samples=?, total_samples=?, segments_json=?, published_at=?, superseded_by=?
		 WHERE id=?`,
		string(snap.Status), snap.Summary, snap.SegmentCount, snap.AnomalySamples, snap.TotalSamples,
		segsJSON, nullableTime(snap.PublishedAt), nullableInt64(snap.SupersededBy), snap.ID)
	if err != nil {
		return fmt.Errorf("update snapshot: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrSnapshotNotFound
	}
	return nil
}

// PublishedSnapshots 查询指定流已发布的快照（用于替代标记）。
func (s *Store) PublishedSnapshots(ctx context.Context, streamID string) ([]*model.DiagnosisSnapshot, error) {
	return s.TxPublishedSnapshots(ctx, s.db, streamID)
}

// TxPublishedSnapshots 在事务内查询指定流已发布的快照（用于替代标记）。
func (s *Store) TxPublishedSnapshots(ctx context.Context, runner queryer, streamID string) ([]*model.DiagnosisSnapshot, error) {
	rows, err := runner.QueryContext(ctx,
		`SELECT id, stream_id, threshold_version, status, summary, segment_count, anomaly_samples, total_samples, segments_json, created_at, published_at, superseded_by
		 FROM snapshots WHERE stream_id=? AND status='published' ORDER BY id`,
		streamID)
	if err != nil {
		return nil, fmt.Errorf("published snapshots: %w", err)
	}
	defer rows.Close()
	var out []*model.DiagnosisSnapshot
	for rows.Next() {
		snap, err := scanSnapshot(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, snap)
	}
	return out, rows.Err()
}

// execer 抽象 ExecContext，使 *sql.DB 与 *sql.Tx 均可复用同一实现。
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// queryer 抽象 QueryContext，使 *sql.DB 与 *sql.Tx 均可复用同一实现。
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func scanSnapshot(r rowScanner) (*model.DiagnosisSnapshot, error) {
	var snap model.DiagnosisSnapshot
	var status, summary, ca string
	var pa, sby sql.NullString
	var segsJSON string
	if err := r.Scan(&snap.ID, &snap.StreamID, &snap.ThresholdVersion, &status, &summary,
		&snap.SegmentCount, &snap.AnomalySamples, &snap.TotalSamples, &segsJSON, &ca, &pa, &sby); err != nil {
		return nil, err
	}
	snap.Status = model.SnapshotStatus(status)
	snap.Summary = summary
	snap.CreatedAt, _ = tsParse(ca)
	if pa.Valid {
		t, err := tsParse(pa.String)
		if err == nil {
			snap.PublishedAt = &t
		}
	}
	if sby.Valid {
		var v int64
		fmt.Sscanf(sby.String, "%d", &v)
		snap.SupersededBy = &v
	}
	segs, err := model.SegmentsFromJSON(segsJSON)
	if err != nil {
		return nil, err
	}
	snap.Segments = segs
	return &snap, nil
}

func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return tsFormat(*t)
}

func nullableInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}
