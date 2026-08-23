package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"task199-quatdiag/internal/model"
)

// InsertSample 插入样本（UNIQUE(stream_id, source_seq) 幂等保护）。
// 返回 (inserted, error)：inserted=false 表示该 seq 已存在（重复）。
func (s *Store) InsertSample(ctx context.Context, smp *model.AttitudeSample) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO samples (stream_id, source_seq, timestamp_sec, qw, qx, qy, qz, status, reason, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		smp.StreamID, smp.SourceSeq, smp.TimestampSec, smp.QW, smp.QX, smp.QY, smp.QZ,
		string(smp.Status), smp.Reason, tsFormat(smp.CreatedAt))
	if err != nil {
		if isUniqueViolation(err) {
			return false, nil
		}
		return false, fmt.Errorf("insert sample: %w", err)
	}
	_ = res
	return true, nil
}

// GetSample 按流与源序号查询样本。
func (s *Store) GetSample(ctx context.Context, streamID string, seq int64) (*model.AttitudeSample, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, stream_id, source_seq, timestamp_sec, qw, qx, qy, qz, status, reason, created_at
		 FROM samples WHERE stream_id=? AND source_seq=?`, streamID, seq)
	smp, err := scanSample(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrStreamNotFound
	}
	return smp, err
}

// TxGetSample 在事务内按流与源序号查询样本。
func (s *Store) TxGetSample(ctx context.Context, tx *sql.Tx, streamID string, seq int64) (*model.AttitudeSample, error) {
	row := tx.QueryRowContext(ctx,
		`SELECT id, stream_id, source_seq, timestamp_sec, qw, qx, qy, qz, status, reason, created_at
		 FROM samples WHERE stream_id=? AND source_seq=?`, streamID, seq)
	smp, err := scanSample(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return smp, err
}

// TxInsertSample 在事务内插入样本；重复 seq 返回 (false, nil)。
func (s *Store) TxInsertSample(ctx context.Context, tx *sql.Tx, smp *model.AttitudeSample) (bool, error) {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO samples (stream_id, source_seq, timestamp_sec, qw, qx, qy, qz, status, reason, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		smp.StreamID, smp.SourceSeq, smp.TimestampSec, smp.QW, smp.QX, smp.QY, smp.QZ,
		string(smp.Status), smp.Reason, tsFormat(smp.CreatedAt))
	if err != nil {
		if isUniqueViolation(err) {
			return false, nil
		}
		return false, fmt.Errorf("tx insert sample: %w", err)
	}
	return true, nil
}

// TxCountSamples 在事务内统计流内样本数。
func (s *Store) TxCountSamples(ctx context.Context, tx *sql.Tx, streamID string) (int64, error) {
	var n int64
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM samples WHERE stream_id=?`, streamID).Scan(&n); err != nil {
		return 0, fmt.Errorf("tx count samples: %w", err)
	}
	return n, nil
}

// ListSamples 查询流内样本（按源序号升序，支持游标分页与状态过滤）。
func (s *Store) ListSamples(ctx context.Context, streamID string, afterSeq int64, limit int, status string) ([]*model.AttitudeSample, error) {
	q := `SELECT id, stream_id, source_seq, timestamp_sec, qw, qx, qy, qz, status, reason, created_at
	      FROM samples WHERE stream_id=?`
	args := []any{streamID}
	if afterSeq > 0 {
		q += ` AND source_seq > ?`
		args = append(args, afterSeq)
	}
	if status != "" {
		q += ` AND status = ?`
		args = append(args, status)
	}
	q += ` ORDER BY source_seq LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list samples: %w", err)
	}
	defer rows.Close()
	var out []*model.AttitudeSample
	for rows.Next() {
		smp, err := scanSample(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, smp)
	}
	return out, rows.Err()
}

// PendingSamplesAfter 取游标之后、状态为 pending 的样本（诊断输入，升序）。
func (s *Store) PendingSamplesAfter(ctx context.Context, streamID string, cursorSeq int64, limit int) ([]*model.AttitudeSample, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, stream_id, source_seq, timestamp_sec, qw, qx, qy, qz, status, reason, created_at
		 FROM samples WHERE stream_id=? AND source_seq > ? AND status='pending'
		 ORDER BY source_seq LIMIT ?`, streamID, cursorSeq, limit)
	if err != nil {
		return nil, fmt.Errorf("pending samples: %w", err)
	}
	defer rows.Close()
	var out []*model.AttitudeSample
	for rows.Next() {
		smp, err := scanSample(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, smp)
	}
	return out, rows.Err()
}

// MarkSamplesStatus 批量更新样本状态（诊断落定）。
func (s *Store) MarkSamplesStatus(ctx context.Context, streamID string, seqs []int64, status model.SampleStatus, reason string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()
	for _, seq := range seqs {
		if _, err := tx.ExecContext(ctx,
			`UPDATE samples SET status=?, reason=? WHERE stream_id=? AND source_seq=?`,
			string(status), reason, streamID, seq); err != nil {
			return fmt.Errorf("mark sample %d: %w", seq, err)
		}
	}
	return tx.Commit()
}

// CountSamples 统计流内样本数（按状态可选过滤）。
func (s *Store) CountSamples(ctx context.Context, streamID string, status model.SampleStatus) (int64, error) {
	var n int64
	q := `SELECT COUNT(*) FROM samples WHERE stream_id=?`
	args := []any{streamID}
	if status != "" {
		q += ` AND status=?`
		args = append(args, string(status))
	}
	if err := s.db.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count samples: %w", err)
	}
	return n, nil
}

func scanSample(r rowScanner) (*model.AttitudeSample, error) {
	var smp model.AttitudeSample
	var status, reason, ca string
	if err := r.Scan(&smp.ID, &smp.StreamID, &smp.SourceSeq, &smp.TimestampSec,
		&smp.QW, &smp.QX, &smp.QY, &smp.QZ, &status, &reason, &ca); err != nil {
		return nil, err
	}
	smp.Status = model.SampleStatus(status)
	smp.Reason = reason
	smp.CreatedAt, _ = tsParse(ca)
	return &smp, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && (contains(err.Error(), "UNIQUE") || contains(err.Error(), "unique constraint"))
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
