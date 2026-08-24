package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"task199-quatdiag/internal/model"
)

// InsertThresholdVersion 插入新阈值版本；version 号自动 = max+1。
func (s *Store) InsertThresholdVersion(ctx context.Context, tv *model.ThresholdVersion) (int64, error) {
	var maxVer sql.NullInt64
	if err := s.db.QueryRowContext(ctx,
		`SELECT MAX(version) FROM threshold_versions`).Scan(&maxVer); err != nil {
		return 0, fmt.Errorf("max version: %w", err)
	}
	ver := 1
	if maxVer.Valid {
		ver = int(maxVer.Int64) + 1
	}
	tv.Version = ver
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO threshold_versions (version, norm_tolerance, rate_max_deg_sec, sign_flip_policy, active, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		tv.Version, tv.NormTolerance, tv.AngularRateMaxDegSec, tv.SignFlipPolicy, boolToInt(tv.Active), tv.Note, tsFormat(tv.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("insert threshold: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("threshold last id: %w", err)
	}
	tv.ID = id
	return id, nil
}

// GetThreshold 按 ID 查询阈值版本。
func (s *Store) GetThreshold(ctx context.Context, id int64) (*model.ThresholdVersion, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, version, norm_tolerance, rate_max_deg_sec, sign_flip_policy, active, note, created_at
		 FROM threshold_versions WHERE id=?`, id)
	tv, err := scanThreshold(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrThresholdNotFound
	}
	return tv, err
}

// GetActiveThreshold 查询当前生效阈值版本；无则返回 ErrThresholdNotFound。
func (s *Store) GetActiveThreshold(ctx context.Context) (*model.ThresholdVersion, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, version, norm_tolerance, rate_max_deg_sec, sign_flip_policy, active, note, created_at
		 FROM threshold_versions WHERE active=1 ORDER BY version DESC LIMIT 1`)
	tv, err := scanThreshold(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrThresholdNotFound
	}
	return tv, err
}

// ListThresholds 列出全部阈值版本（按版本号降序）。
func (s *Store) ListThresholds(ctx context.Context) ([]*model.ThresholdVersion, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, version, norm_tolerance, rate_max_deg_sec, sign_flip_policy, active, note, created_at
		 FROM threshold_versions ORDER BY version DESC`)
	if err != nil {
		return nil, fmt.Errorf("list thresholds: %w", err)
	}
	defer rows.Close()
	var out []*model.ThresholdVersion
	for rows.Next() {
		tv, err := scanThreshold(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, tv)
	}
	return out, rows.Err()
}

// ActivateThreshold 激活指定阈值版本（事务内先清空 active，再置位）。
//
// 失败路径必须保持当前 active 阈值生效：当目标版本不存在时，第二条
// UPDATE 命中 0 行，返回 ErrThresholdNotFound 触发事务回滚，从而撤销
// 已执行的第一条清空 active 的 UPDATE，已有 active 标记得以保留。
func (s *Store) ActivateThreshold(ctx context.Context, id int64) error {
	return s.ExecTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE threshold_versions SET active=0 WHERE active=1`); err != nil {
			return fmt.Errorf("clear active: %w", err)
		}
		res, err := tx.ExecContext(ctx,
			`UPDATE threshold_versions SET active=1 WHERE id=?`, id)
		if err != nil {
			return fmt.Errorf("activate: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			// 目标版本不存在：回滚事务，保留此前生效的 active 阈值。
			return model.ErrThresholdNotFound
		}
		return nil
	})
}

func scanThreshold(r rowScanner) (*model.ThresholdVersion, error) {
	var tv model.ThresholdVersion
	var policy, note, ca string
	var active int
	if err := r.Scan(&tv.ID, &tv.Version, &tv.NormTolerance, &tv.AngularRateMaxDegSec,
		&policy, &active, &note, &ca); err != nil {
		return nil, err
	}
	tv.SignFlipPolicy = policy
	tv.Active = active == 1
	tv.Note = note
	tv.CreatedAt, _ = tsParse(ca)
	return &tv, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
