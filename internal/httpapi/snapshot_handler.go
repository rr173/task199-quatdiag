package httpapi

import (
	"encoding/json"
	"net/http"

	"task199-quatdiag/internal/model"
)

// snapshotRequest 创建快照草稿请求体。
type snapshotRequest struct {
	StreamID string `json:"stream_id"`
}

// handleListSnapshots GET /api/snapshots 列出快照（?stream_id= 过滤）。
func (h *Handler) handleListSnapshots(w http.ResponseWriter, r *http.Request) {
	streamID := r.URL.Query().Get("stream_id")
	snaps, err := h.svc.ListSnapshots(r.Context(), streamID)
	if err != nil {
		writeErr(w, err)
		return
	}
	if snaps == nil {
		snaps = []*model.DiagnosisSnapshot{}
	}
	writeJSON(w, http.StatusOK, snaps)
}

// handleCreateSnapshot POST /api/snapshots 创建快照草稿。
func (h *Handler) handleCreateSnapshot(w http.ResponseWriter, r *http.Request) {
	var req snapshotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	snap, err := h.svc.CreateSnapshot(r.Context(), req.StreamID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, snap)
}

// handleGetSnapshot GET /api/snapshots/{id} 快照详情。
func (h *Handler) handleGetSnapshot(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	snap, err := h.svc.GetSnapshot(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

// handlePublishSnapshot POST /api/snapshots/{id}/publish 发布快照。
func (h *Handler) handlePublishSnapshot(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	snap, err := h.svc.PublishSnapshot(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, snap)
}
