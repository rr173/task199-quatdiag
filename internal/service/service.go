// Package service 编排层：组装接收、校验、异常、阈值与快照能力，
// 对外暴露事务性的领域服务方法，供 HTTP 层调用。
package service

import (
	"time"

	"task199-quatdiag/internal/anomaly"
	"task199-quatdiag/internal/ingest"
	"task199-quatdiag/internal/snapshot"
	"task199-quatdiag/internal/store"
	"task199-quatdiag/internal/threshold"
)

// Service 领域服务聚合。
type Service struct {
	Store     *store.Store
	Receiver  *ingest.Receiver
	Locker    *ingest.StreamLocker
	Threshold *threshold.Service
	Anomaly   *anomaly.Service
	Snapshot  *snapshot.Service
	Now       func() float64 // wall clock 秒（可注入）
}

// New 构造聚合服务：单例共享 per-stream 锁表与墙钟。
func New(st *store.Store) *Service {
	locker := ingest.NewStreamLocker()
	now := func() float64 { return float64(time.Now().UnixNano()) / 1e9 }
	recv := ingest.NewReceiver(st, locker, now)
	return &Service{
		Store:     st,
		Receiver:  recv,
		Locker:    locker,
		Threshold: threshold.NewService(st),
		Anomaly:   anomaly.NewService(st),
		Snapshot:  snapshot.NewService(st),
		Now:       now,
	}
}
