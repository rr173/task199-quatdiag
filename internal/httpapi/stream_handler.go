package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"task199-quatdiag/internal/model"
)

// streamRequest 注册流请求体。
type streamRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Mode string `json:"mode"`
}

// handleCreateStream POST /api/streams 注册遥测流。
func (h *Handler) handleCreateStream(w http.ResponseWriter, r *http.Request) {
	var req streamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	st, err := h.svc.RegisterStream(r.Context(), req.ID, req.Name, model.AttitudeMode(req.Mode))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

// handleListStreams GET /api/streams 列出遥测流。
func (h *Handler) handleListStreams(w http.ResponseWriter, r *http.Request) {
	streams, err := h.svc.ListStreams(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if streams == nil {
		streams = []*model.TelemetryStream{}
	}
	writeJSON(w, http.StatusOK, streams)
}

// handleGetStream GET /api/streams/{id} 查询遥测流。
func (h *Handler) handleGetStream(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.GetStream(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// handleSealStream POST /api/streams/{id}/seal 封存遥测流。
func (h *Handler) handleSealStream(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.SealStream(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// handleGetCursor GET /api/streams/{id}/cursor 查询诊断游标。
func (h *Handler) handleGetCursor(w http.ResponseWriter, r *http.Request) {
	cursor, err := h.svc.GetCursor(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"stream_id":  r.PathValue("id"),
		"cursor_seq": cursor,
		"queried_at": time.Now().UTC(),
	})
}
