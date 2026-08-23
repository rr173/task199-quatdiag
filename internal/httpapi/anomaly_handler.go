package httpapi

import (
	"net/http"

	"task199-quatdiag/internal/model"
)

// handleListAnomalies GET /api/anomalies 查询异常段（按流/类型/状态过滤）。
func (h *Handler) handleListAnomalies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	segs, err := h.svc.ListAnomalies(r.Context(), q.Get("stream_id"), q.Get("kind"), q.Get("status"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if segs == nil {
		segs = []*model.AnomalySegment{}
	}
	writeJSON(w, http.StatusOK, segs)
}

// handleGetAnomaly GET /api/anomalies/{id} 异常段详情。
func (h *Handler) handleGetAnomaly(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	seg, err := h.svc.GetAnomaly(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seg)
}

// handleConfirmAnomaly POST /api/anomalies/{id}/confirm 确认异常段。
func (h *Handler) handleConfirmAnomaly(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	seg, err := h.svc.ConfirmAnomaly(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seg)
}

// handleIgnoreAnomaly POST /api/anomalies/{id}/ignore 忽略异常段。
func (h *Handler) handleIgnoreAnomaly(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	seg, err := h.svc.IgnoreAnomaly(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seg)
}

// handleArchiveAnomaly POST /api/anomalies/{id}/archive 归档异常段。
func (h *Handler) handleArchiveAnomaly(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	seg, err := h.svc.ArchiveAnomaly(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, seg)
}
