// Package store 提供 SQLite 持久化：建表迁移与各实体的 CRUD。
//
// 持久化清单：
//   - streams            遥测流（含排序游标 cursor_seq / last_seq）
//   - samples            姿态样本原始记录
//   - anomaly_segments   异常段
//   - threshold_versions 阈值版本（active 唯一）
//   - snapshots          诊断快照（含冻结区段 JSON）
//
// 重启恢复路径：打开同一数据库文件即恢复全部状态；
// 诊断游标存于 streams.cursor_seq，重启后从游标继续处理未诊断样本。
package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Store 数据库句柄。
type Store struct {
	db *sql.DB
}

// Open 打开（必要时创建）SQLite 数据库并执行迁移。
// 采用 WAL 模式与 busy_timeout，支持多连接并发读写。
func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir db dir: %w", err)
		}
	}
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// 验证连接可达并应用迁移。
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db}, nil
}

// Close 关闭数据库。
func (s *Store) Close() error { return s.db.Close() }

// DB 暴露底层句柄（供事务使用）。
func (s *Store) DB() *sql.DB { return s.db }

// ExecTx 在事务中执行 fn，失败回滚。
func (s *Store) ExecTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// migrate 建表迁移（幂等：IF NOT EXISTS）。
func migrate(ctx context.Context, db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS streams (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL,
			mode        TEXT NOT NULL,
			status      TEXT NOT NULL,
			cursor_seq  INTEGER NOT NULL DEFAULT 0,
			last_seq    INTEGER NOT NULL DEFAULT 0,
			sample_cnt  INTEGER NOT NULL DEFAULT 0,
			created_at  TEXT NOT NULL,
			updated_at  TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS samples (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			stream_id    TEXT NOT NULL,
			source_seq   INTEGER NOT NULL,
			timestamp_sec REAL NOT NULL,
			qw REAL NOT NULL, qx REAL NOT NULL, qy REAL NOT NULL, qz REAL NOT NULL,
			status       TEXT NOT NULL,
			reason       TEXT NOT NULL DEFAULT '',
			created_at   TEXT NOT NULL,
			UNIQUE(stream_id, source_seq)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_samples_stream_seq ON samples(stream_id, source_seq)`,
		`CREATE INDEX IF NOT EXISTS idx_samples_status ON samples(stream_id, status)`,
		`CREATE TABLE IF NOT EXISTS anomaly_segments (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			stream_id   TEXT NOT NULL,
			kind        TEXT NOT NULL,
			start_seq   INTEGER NOT NULL,
			end_seq     INTEGER NOT NULL,
			count       INTEGER NOT NULL,
			severity    TEXT NOT NULL,
			status      TEXT NOT NULL,
			reason      TEXT NOT NULL DEFAULT '',
			threshold_version INTEGER NOT NULL,
			created_at  TEXT NOT NULL,
			updated_at  TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_segments_stream ON anomaly_segments(stream_id)`,
		`CREATE TABLE IF NOT EXISTS threshold_versions (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			version     INTEGER NOT NULL UNIQUE,
			norm_tolerance REAL NOT NULL,
			rate_max_deg_sec REAL NOT NULL,
			sign_flip_policy TEXT NOT NULL,
			active      INTEGER NOT NULL DEFAULT 0,
			note        TEXT NOT NULL DEFAULT '',
			created_at  TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS snapshots (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			stream_id   TEXT NOT NULL,
			threshold_version INTEGER NOT NULL,
			status      TEXT NOT NULL,
			summary     TEXT NOT NULL,
			segment_count INTEGER NOT NULL DEFAULT 0,
			anomaly_samples INTEGER NOT NULL DEFAULT 0,
			total_samples INTEGER NOT NULL DEFAULT 0,
			segments_json TEXT NOT NULL DEFAULT '[]',
			created_at  TEXT NOT NULL,
			published_at TEXT,
			superseded_by INTEGER
		)`,
		`CREATE INDEX IF NOT EXISTS idx_snapshots_stream ON snapshots(stream_id)`,
	}
	for _, st := range stmts {
		if _, err := db.ExecContext(ctx, st); err != nil {
			return fmt.Errorf("exec %q: %w", firstWord(st), err)
		}
	}
	return nil
}

func firstWord(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '(' || s[i] == '\t' || s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}

// tsFormat / tsParse 统一时间戳存储格式（UTC RFC3339Nano）。
func tsFormat(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }
func tsParse(s string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, s)
}

// nowUTC 当前 UTC 时间（供存储层状态更新时间）。
func nowUTC() time.Time { return time.Now().UTC() }
