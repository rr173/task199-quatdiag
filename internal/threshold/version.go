// Package threshold 阈值版本管理：创建、激活与策略派生。
// 阈值版本不可变；激活操作保证全局唯一 active 版本（事务内先清后置）。
package threshold

import (
	"context"
	"fmt"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

// Service 阈值版本服务。
type Service struct {
	store *store.Store
}

// NewService 构造阈值版本服务。
func NewService(st *store.Store) *Service { return &Service{store: st} }

// Create 创建新阈值版本（未激活，版本号自动 +1）。
func (s *Service) Create(ctx context.Context, normTol, rateMax float64, policy, note string) (*model.ThresholdVersion, error) {
	tv, err := model.NewThresholdVersion(normTol, rateMax, policy, note)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.InsertThresholdVersion(ctx, tv); err != nil {
		return nil, err
	}
	return tv, nil
}

// CreateDefaults 按姿态模式创建并激活首版阈值（流注册时调用）。
func (s *Service) CreateDefaults(ctx context.Context, mode model.AttitudeMode) (*model.ThresholdVersion, error) {
	normTol, rateMax := model.DefaultThresholds(mode)
	tv, err := s.Create(ctx, normTol, rateMax, "warn", "default thresholds for "+string(mode))
	if err != nil {
		return nil, err
	}
	if err := s.store.ActivateThreshold(ctx, tv.ID); err != nil {
		return nil, err
	}
	return tv, nil
}

// Active 查询当前生效阈值版本。
func (s *Service) Active(ctx context.Context) (*model.ThresholdVersion, error) {
	return s.store.GetActiveThreshold(ctx)
}

// List 列出全部阈值版本（版本号降序）。
func (s *Service) List(ctx context.Context) ([]*model.ThresholdVersion, error) {
	return s.store.ListThresholds(ctx)
}

// Activate 激活指定阈值版本。
func (s *Service) Activate(ctx context.Context, id int64) (*model.ThresholdVersion, error) {
	if _, err := s.store.GetThreshold(ctx, id); err != nil {
		return nil, err
	}
	if err := s.store.ActivateThreshold(ctx, id); err != nil {
		return nil, err
	}
	return s.store.GetThreshold(ctx, id)
}

// Get 按 ID 查询。
func (s *Service) Get(ctx context.Context, id int64) (*model.ThresholdVersion, error) {
	return s.store.GetThreshold(ctx, id)
}

// EnsureActive 确保存在 active 阈值（无则创建默认，兜底路径）。
func (s *Service) EnsureActive(ctx context.Context, mode model.AttitudeMode) error {
	if _, err := s.store.GetActiveThreshold(ctx); err == nil {
		return nil
	} else if err != model.ErrThresholdNotFound {
		return err
	}
	_, err := s.CreateDefaults(ctx, mode)
	if err != nil {
		return fmt.Errorf("ensure active threshold: %w", err)
	}
	return nil
}
