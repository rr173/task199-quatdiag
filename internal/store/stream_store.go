package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"task199-quatdiag/internal/model"
)

// CreateStream 插入遥测流。
func (s *Store) CreateStream(ctx context.Context, st *model.TelemetryStream) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO streams (id, name, mode, status, cursor_seq, last_seq, sample_cnt, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		st.ID, st.Name, string(st.Mode), string(st.Status), st.CursorSeq, st.LastSeq, st.SampleCnt,
		tsFormat(st.CreatedAt), tsFormat(st.UpdatedAt))
	if err != nil {
		return fmt.Errorf("insert stream: %w", err)
	}
	return nil
}

// GetStream 按 ID 查询遥测流。
func (s *Store) GetStream(ctx context.Context, id string) (*model.TelemetryStream, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, mode, status, cursor_seq, last_seq, sample_cnt, created_at, updated_at
		 FROM streams WHERE id = ?`, id)
	st, err := scanStream(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrStreamNotFound
	}
	return st, err
}

// ListStreams 列出全部遥测流（按创建时间升序）。
func (s *Store) ListStreams(ctx context.Context) ([]*model.TelemetryStream, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, mode, status, cursor_seq, last_seq, sample_cnt, created_at, updated_at
		 FROM streams ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list streams: %w", err)
	}
	defer rows.Close()
	var out []*model.TelemetryStream
	for rows.Next() {
		st, err := scanStream(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// UpdateStream 更新遥测流状态与游标。
func (s *Store) UpdateStream(ctx context.Context, st *model.TelemetryStream) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE streams SET status=?, cursor_seq=?, last_seq=?, sample_cnt=?, updated_at=?
		 WHERE id=?`,
		string(st.Status), st.CursorSeq, st.LastSeq, st.SampleCnt, tsFormat(st.UpdatedAt), st.ID)
	if err != nil {
		return fmt.Errorf("update stream: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrStreamNotFound
	}
	return nil
}

// TxGetStream 在事务内按 ID 查询遥测流（供 ingest 原子写入使用）。
func (s *Store) TxGetStream(ctx context.Context, tx *sql.Tx, id string) (*model.TelemetryStream, error) {
	row := tx.QueryRowContext(ctx,
		`SELECT id, name, mode, status, cursor_seq, last_seq, sample_cnt, created_at, updated_at
		 FROM streams WHERE id = ?`, id)
	st, err := scanStream(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrStreamNotFound
	}
	return st, err
}

// TxUpdateStream 在事务内更新遥测流。
func (s *Store) TxUpdateStream(ctx context.Context, tx *sql.Tx, st *model.TelemetryStream) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE streams SET status=?, cursor_seq=?, last_seq=?, sample_cnt=?, updated_at=?
		 WHERE id=?`,
		string(st.Status), st.CursorSeq, st.LastSeq, st.SampleCnt, tsFormat(st.UpdatedAt), st.ID)
	if err != nil {
		return fmt.Errorf("tx update stream: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrStreamNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStream(r rowScanner) (*model.TelemetryStream, error) {
	var st model.TelemetryStream
	var mode, status, ca, ua string
	if err := r.Scan(&st.ID, &st.Name, &mode, &status, &st.CursorSeq, &st.LastSeq, &st.SampleCnt, &ca, &ua); err != nil {
		return nil, err
	}
	st.Mode = model.AttitudeMode(mode)
	st.Status = model.StreamStatus(status)
	st.CreatedAt, _ = tsParse(ca)
	st.UpdatedAt, _ = tsParse(ua)
	return &st, nil
}
