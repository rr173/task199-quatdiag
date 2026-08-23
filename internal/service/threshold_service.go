package service

import (
	"context"

	"task199-quatdiag/internal/model"
)

// ListThresholds 列出全部阈值版本。
func (s *Service) ListThresholds(ctx context.Context) ([]*model.ThresholdVersion, error) {
	return s.Threshold.List(ctx)
}

// GetActiveThreshold 查询当前生效阈值版本。
func (s *Service) GetActiveThreshold(ctx context.Context) (*model.ThresholdVersion, error) {
	return s.Threshold.Active(ctx)
}

// CreateThreshold 创建新阈值版本（未激活）。
func (s *Service) CreateThreshold(ctx context.Context, normTol, rateMax float64, policy, note string) (*model.ThresholdVersion, error) {
	return s.Threshold.Create(ctx, normTol, rateMax, policy, note)
}

// ActivateThreshold 激活阈值版本（唯一 active）。
func (s *Service) ActivateThreshold(ctx context.Context, id int64) (*model.ThresholdVersion, error) {
	return s.Threshold.Activate(ctx, id)
}
