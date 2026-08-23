package httpapi

import (
	"encoding/json"
	"net/http"

	"task199-quatdiag/internal/model"
)

// thresholdRequest 创建阈值版本请求体。
type thresholdRequest struct {
	NormTolerance   float64 `json:"norm_tolerance"`
	RateMaxDegSec   float64 `json:"rate_max_deg_per_sec"`
	SignFlipPolicy  string  `json:"sign_flip_policy"`
	Note            string  `json:"note,omitempty"`
}

// handleListThresholds GET /api/thresholds 列出阈值版本。
func (h *Handler) handleListThresholds(w http.ResponseWriter, r *http.Request) {
	tvs, err := h.svc.ListThresholds(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if tvs == nil {
		tvs = []*model.ThresholdVersion{}
	}
	writeJSON(w, http.StatusOK, tvs)
}

// handleGetActiveThreshold GET /api/thresholds/active 查询生效阈值。
func (h *Handler) handleGetActiveThreshold(w http.ResponseWriter, r *http.Request) {
	tv, err := h.svc.GetActiveThreshold(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tv)
}

// handleCreateThreshold POST /api/thresholds 创建阈值版本。
func (h *Handler) handleCreateThreshold(w http.ResponseWriter, r *http.Request) {
	var req thresholdRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, model.ErrInvalidInput)
		return
	}
	tv, err := h.svc.CreateThreshold(r.Context(), req.NormTolerance, req.RateMaxDegSec,
		req.SignFlipPolicy, req.Note)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, tv)
}

// handleActivateThreshold POST /api/thresholds/{id}/activate 激活阈值版本。
func (h *Handler) handleActivateThreshold(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	tv, err := h.svc.ActivateThreshold(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tv)
}
