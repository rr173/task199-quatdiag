package service

import (
	"context"
	"fmt"

	"task199-quatdiag/internal/model"
)

// RegisterStream 注册遥测流并初始化默认阈值版本（激活）。
func (s *Service) RegisterStream(ctx context.Context, id, name string, mode model.AttitudeMode) (*model.TelemetryStream, error) {
	st, err := model.NewStream(id, name, mode)
	if err != nil {
		return nil, err
	}
	if err := s.Store.CreateStream(ctx, st); err != nil {
		return nil, err
	}
	// 初始化默认阈值（每流共享全局阈值版本表，模式仅影响默认值）。
	if err := s.Threshold.EnsureActive(ctx, mode); err != nil {
		return nil, fmt.Errorf("init thresholds: %w", err)
	}
	return st, nil
}

// GetStream 查询遥测流。
func (s *Service) GetStream(ctx context.Context, id string) (*model.TelemetryStream, error) {
	return s.Store.GetStream(ctx, id)
}

// ListStreams 列出全部遥测流。
func (s *Service) ListStreams(ctx context.Context) ([]*model.TelemetryStream, error) {
	return s.Store.ListStreams(ctx)
}

// SealStream 封存遥测流：要求无缺口（gap 态拒绝），封存后只读。
func (s *Service) SealStream(ctx context.Context, id string) (*model.TelemetryStream, error) {
	s.Locker.Lock(id)
	defer s.Locker.Unlock(id)
	st, err := s.Store.GetStream(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := st.Seal(); err != nil {
		return nil, err
	}
	if err := s.Store.UpdateStream(ctx, st); err != nil {
		return nil, err
	}
	return st, nil
}
