package service

import (
	"context"

	"task199-quatdiag/internal/ingest"
	"task199-quatdiag/internal/model"
)

// IngestSamples 批量写入姿态样本（幂等，按流序列化）。
func (s *Service) IngestSamples(ctx context.Context, streamID string, inputs []ingest.SampleInput) (*ingest.WriteReceipt, error) {
	return s.Receiver.Ingest(ctx, streamID, inputs)
}

// ListSamples 查询流内样本（按源序号升序，支持游标分页与状态过滤）。
func (s *Service) ListSamples(ctx context.Context, streamID string, afterSeq int64, limit int, status string) ([]*model.AttitudeSample, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return s.Store.ListSamples(ctx, streamID, afterSeq, limit, status)
}

// GetSample 查询单样本。
func (s *Service) GetSample(ctx context.Context, streamID string, seq int64) (*model.AttitudeSample, error) {
	return s.Store.GetSample(ctx, streamID, seq)
}

// GetCursor 查询流当前诊断游标。
func (s *Service) GetCursor(ctx context.Context, streamID string) (int64, error) {
	return s.Receiver.Cursor(ctx, streamID)
}
