package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"task199-quatdiag/internal/ingest"
	"task199-quatdiag/internal/model"
)

// handleIngestSamples POST /api/streams/{id}/samples 批量写入样本。
func (h *Handler) handleIngestSamples(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Samples []ingest.SampleInput `json:"samples"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	if len(req.Samples) == 0 {
		writeErr(w, model.ErrEmptyBatch)
		return
	}
	receipt, err := h.svc.IngestSamples(r.Context(), r.PathValue("id"), req.Samples)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, receipt)
}

// handleListSamples GET /api/streams/{id}/samples 查询样本（分页+状态过滤）。
func (h *Handler) handleListSamples(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	afterSeq, _ := strconv.ParseInt(q.Get("after_seq"), 10, 64)
	limit, _ := strconv.Atoi(q.Get("limit"))
	status := q.Get("status")
	samples, err := h.svc.ListSamples(r.Context(), r.PathValue("id"), afterSeq, limit, status)
	if err != nil {
		writeErr(w, err)
		return
	}
	if samples == nil {
		samples = []*model.AttitudeSample{}
	}
	writeJSON(w, http.StatusOK, samples)
}

// handleGetSample GET /api/streams/{id}/samples/{seq} 查询单样本。
func (h *Handler) handleGetSample(w http.ResponseWriter, r *http.Request) {
	seq, err := strconv.ParseInt(r.PathValue("seq"), 10, 64)
	if err != nil || seq <= 0 {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	smp, err := h.svc.GetSample(r.Context(), r.PathValue("id"), seq)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, smp)
}

// handleDiagnose POST /api/streams/{id}/diagnose 触发诊断流水线。
func (h *Handler) handleDiagnose(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Diagnose(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
