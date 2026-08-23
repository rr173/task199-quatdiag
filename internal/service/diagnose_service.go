package service

import (
	"context"
	"fmt"

	"task199-quatdiag/internal/anomaly"
	"task199-quatdiag/internal/attitude"
	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/threshold"
)

// DiagnoseResult 单次诊断结果。
type DiagnoseResult struct {
	StreamID    string                  `json:"stream_id"`
	Processed   int                     `json:"processed"`
	CursorSeq   int64                   `json:"cursor_seq"`
	Valid       int                     `json:"valid"`
	NewSegments []*model.AnomalySegment `json:"new_segments"`
}

// Diagnose 对流的未诊断样本执行姿态校验并聚合异常段：
//   - 读取 active 阈值派生校验策略；
//   - 取游标之后的 pending 样本（按源序号升序）；
//   - 逐样本执行归一化/符号/角速度校验；
//   - 异常样本聚合成区段（与既有未归档区段去重）并落库；
//   - 推进诊断游标（重启续传依据）。
//
// 已封存流拒绝诊断（封存即终态）。
func (s *Service) Diagnose(ctx context.Context, streamID string) (*DiagnoseResult, error) {
	s.Locker.Lock(streamID)
	defer s.Locker.Unlock(streamID)

	st, err := s.Store.GetStream(ctx, streamID)
	if err != nil {
		return nil, err
	}
	if st.Status == model.StreamSealed {
		return nil, fmt.Errorf("%w: diagnose on sealed stream", model.ErrStreamSealed)
	}
	tv, err := s.Threshold.Active(ctx)
	if err != nil {
		return nil, fmt.Errorf("active threshold required: %w", err)
	}
	policy := threshold.ToPolicy(tv)

	samples, err := s.Store.PendingSamplesAfter(ctx, streamID, st.CursorSeq, 2000)
	if err != nil {
		return nil, err
	}
	if len(samples) == 0 {
		return &DiagnoseResult{StreamID: streamID, CursorSeq: st.CursorSeq, NewSegments: nil}, nil
	}

	// 1) 校验。
	validator := attitude.NewValidator(policy)
	verdicts := validator.Validate(samples)

	// 2) 样本状态落定。
	var validSeqs, anomalySeqs []int64
	seqStatus := map[int64]model.SampleStatus{}
	seqReason := map[int64]string{}
	for _, v := range verdicts {
		seqStatus[v.Seq] = v.Status
		seqReason[v.Seq] = v.Reason
		if v.Status == model.SampleValid {
			validSeqs = append(validSeqs, v.Seq)
		} else {
			anomalySeqs = append(anomalySeqs, v.Seq)
		}
	}
	if len(validSeqs) > 0 {
		if err := s.Store.MarkSamplesStatus(ctx, streamID, validSeqs, model.SampleValid, ""); err != nil {
			return nil, err
		}
	}
	for seq, stt := range seqStatus {
		if stt == model.SampleValid {
			continue
		}
		if err := s.Store.MarkSamplesStatus(ctx, streamID, []int64{seq}, stt, seqReason[seq]); err != nil {
			return nil, err
		}
	}

	// 3) 区段聚合与去重落库。
	segm := anomaly.NewSegmenter()
	candidates := segm.Aggregate(verdicts, streamID, tv.Version)
	var newSegs []*model.AnomalySegment
	for _, cand := range candidates {
		overlap, err := s.Store.OverlapsExisting(ctx, streamID, cand.Kind, cand.StartSeq, cand.EndSeq)
		if err != nil {
			return nil, err
		}
		if overlap {
			continue
		}
		anomaly.ApplySeverity(cand)
		cand.Reason = anomaly.DescribeKind(cand.Kind) + "; " + cand.Reason
		if _, err := s.Store.InsertSegment(ctx, cand); err != nil {
			return nil, err
		}
		newSegs = append(newSegs, cand)
	}

	// 4) 推进游标。
	maxSeq := samples[len(samples)-1].SourceSeq
	st.AdvanceCursor(maxSeq)
	if err := s.Store.UpdateStream(ctx, st); err != nil {
		return nil, err
	}

	return &DiagnoseResult{
		StreamID:    streamID,
		Processed:   len(samples),
		CursorSeq:   maxSeq,
		Valid:       len(validSeqs),
		NewSegments: newSegs,
	}, nil
}
