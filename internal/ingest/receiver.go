// Package ingest 接收模块：遥测样本的幂等写入、源序号推进、
// 缺口检测与按流序列化锁。
//
// 并发契约：多源（多流）可并行写入；同一流内写入与诊断共享
// per-stream 互斥锁，保证 LastSeq / CursorSeq 的读-改-写原子性。
package ingest

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"sync"
	"time"

	"task199-quatdiag/internal/model"
	"task199-quatdiag/internal/store"
)

// StreamLocker 按流互斥锁表：同流串行、跨流并行。
type StreamLocker struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

// NewStreamLocker 构造空锁表。
func NewStreamLocker() *StreamLocker {
	return &StreamLocker{locks: make(map[string]*sync.Mutex)}
}

// Lock 获取指定流的锁（首次访问时惰性创建）。
func (l *StreamLocker) Lock(streamID string) {
	l.mu.Lock()
	m, ok := l.locks[streamID]
	if !ok {
		m = &sync.Mutex{}
		l.locks[streamID] = m
	}
	l.mu.Unlock()
	m.Lock()
}

// Unlock 释放指定流的锁。
func (l *StreamLocker) Unlock(streamID string) {
	l.mu.Lock()
	m, ok := l.locks[streamID]
	l.mu.Unlock()
	if ok {
		m.Unlock()
	}
}

// SampleInput 待写入样本（API 输入形态）。
type SampleInput struct {
	SourceSeq    int64   `json:"source_seq"`
	TimestampSec float64 `json:"timestamp_sec"`
	QW           float64 `json:"qw"`
	QX           float64 `json:"qx"`
	QY           float64 `json:"qy"`
	QZ           float64 `json:"qz"`
}

// Reject 单样本拒绝原因。
type Reject struct {
	SourceSeq int64  `json:"source_seq"`
	Code      string `json:"code"` // zero | future | conflict | out_of_order
	Reason    string `json:"reason"`
}

// WriteReceipt 批量写入结果。
type WriteReceipt struct {
	StreamID   string   `json:"stream_id"`
	Inserted   int      `json:"inserted"`
	Duplicates int      `json:"duplicates"`
	Rejected   []Reject `json:"rejected,omitempty"`
}

// Receiver 样本接收器：幂等写入 + 游标推进 + 缺口检测。
type Receiver struct {
	store     *store.Store
	locker    *StreamLocker
	now       func() float64 // wall clock 秒（可注入便于测试）
	futureTol float64        // 未来时间容差（秒）
}

// NewReceiver 构造接收器。now 为墙钟秒；nil 时用 time.Now。
func NewReceiver(st *store.Store, locker *StreamLocker, now func() float64) *Receiver {
	if now == nil {
		now = func() float64 { return float64(time.Now().UnixNano()) / 1e9 }
	}
	return &Receiver{store: st, locker: locker, now: now, futureTol: 60.0}
}

// SetFutureTolerance 设置未来时间容差（秒），供测试收紧。
func (r *Receiver) SetFutureTolerance(sec float64) { r.futureTol = sec }

// Ingest 批量写入样本（事务内原子完成）：
//   - 已封存流整体拒绝（ErrStreamSealed）；
//   - 全零四元数、未来时间戳按单样本拒绝；
//   - 同源序号重复（内容一致）幂等跳过；
//   - 同源序号冲突（内容不一致）拒绝；
//   - 插入后若源序号存在空洞，流置 gap 态；空洞补齐后回退。
func (r *Receiver) Ingest(ctx context.Context, streamID string, inputs []SampleInput) (*WriteReceipt, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("%w: %s", model.ErrEmptyBatch, streamID)
	}
	r.locker.Lock(streamID)
	defer r.locker.Unlock(streamID)

	sorted := make([]SampleInput, len(inputs))
	copy(sorted, inputs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].SourceSeq < sorted[j].SourceSeq })

	receipt := &WriteReceipt{StreamID: streamID}
	now := r.now()

	err := r.store.ExecTx(ctx, func(tx *sql.Tx) error {
		st, err := r.store.TxGetStream(ctx, tx, streamID)
		if err != nil {
			return err
		}
		if st.Status == model.StreamSealed {
			return fmt.Errorf("%w: stream %s", model.ErrStreamSealed, streamID)
		}

		maxSeq := st.LastSeq
		anyInserted := false
		for _, in := range sorted {
			// 全零四元数拒绝。
			if in.QW == 0 && in.QX == 0 && in.QY == 0 && in.QZ == 0 {
				receipt.Rejected = append(receipt.Rejected, Reject{
					SourceSeq: in.SourceSeq, Code: "zero", Reason: "zero quaternion"})
				continue
			}
			// 未来时间戳拒绝。
			if in.TimestampSec > now+r.futureTol {
				receipt.Rejected = append(receipt.Rejected, Reject{
					SourceSeq: in.SourceSeq, Code: "future", Reason: "timestamp beyond tolerance"})
				continue
			}
			// 已存在判定。
			existing, err := r.store.TxGetSample(ctx, tx, streamID, in.SourceSeq)
			if err != nil {
				return err
			}
			if existing != nil {
				if sampleEqual(existing, in) {
					receipt.Duplicates++
				} else {
					receipt.Rejected = append(receipt.Rejected, Reject{
						SourceSeq: in.SourceSeq, Code: "conflict",
						Reason: "same source seq with different content"})
				}
				continue
			}
			smp, err := model.NewAttitudeSample(streamID, in.SourceSeq, in.TimestampSec,
				in.QW, in.QX, in.QY, in.QZ)
			if err != nil {
				receipt.Rejected = append(receipt.Rejected, Reject{
					SourceSeq: in.SourceSeq, Code: "invalid", Reason: err.Error()})
				continue
			}
			if _, err := r.store.TxInsertSample(ctx, tx, smp); err != nil {
				return err
			}
			receipt.Inserted++
			anyInserted = true
			if in.SourceSeq > maxSeq {
				maxSeq = in.SourceSeq
			}
		}

		// 缺口检测：序号从 1 起连续 <=> count == maxSeq。
		// 存在空洞（count < maxSeq）即置 gap 态；补齐后自动回退。
		cnt, err := r.store.TxCountSamples(ctx, tx, streamID)
		if err != nil {
			return err
		}
		gap := anyInserted && cnt != maxSeq
		if maxSeq == 0 {
			gap = false
		}

		// 更新流：last_seq 推进；gap 置位/清位。
		st.LastSeq = maxSeq
		st.SampleCnt = cnt
		if gap {
			st.NoteGap()
		} else if st.Status == model.StreamGap {
			// 缺口补齐判定：序号从 1 起连续 <=> count == maxSeq。
			// cnt 不可能大于 maxSeq（样本数不会超过最大序号），
			// 故补齐的唯一标志是 cnt == maxSeq（且流非空）。
			if maxSeq > 0 && cnt == maxSeq {
				st.ClearGap()
			}
		}
		return r.store.TxUpdateStream(ctx, tx, st)
	})
	if err != nil {
		return nil, err
	}
	return receipt, nil
}

// sampleEqual 判定重复写入内容是否一致（四元数与时间戳精确相等）。
func sampleEqual(a *model.AttitudeSample, b SampleInput) bool {
	return a.QW == b.QW && a.QX == b.QX && a.QY == b.QY && a.QZ == b.QZ &&
		a.TimestampSec == b.TimestampSec
}

// Cursor 读取流当前诊断游标。
func (r *Receiver) Cursor(ctx context.Context, streamID string) (int64, error) {
	st, err := r.store.GetStream(ctx, streamID)
	if err != nil {
		return 0, err
	}
	return st.CursorSeq, nil
}

// AdvanceCursor 推进诊断游标（单调递增）。
func (r *Receiver) AdvanceCursor(ctx context.Context, streamID string, seq int64) error {
	r.locker.Lock(streamID)
	defer r.locker.Unlock(streamID)
	st, err := r.store.GetStream(ctx, streamID)
	if err != nil {
		return err
	}
	st.AdvanceCursor(seq)
	return r.store.UpdateStream(ctx, st)
}

// LastSeq 读取流已写入最大序号。
func (r *Receiver) LastSeq(ctx context.Context, streamID string) (int64, error) {
	st, err := r.store.GetStream(ctx, streamID)
	if err != nil {
		return 0, err
	}
	return st.LastSeq, nil
}
