package httpapi

import (
	"net/http"
	"time"
)

// handleHealth GET /api/health 自检：报告服务与数据库健康状态。
func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	dbErr := ""
	if err := h.svc.Store.DB().PingContext(r.Context()); err != nil {
		dbErr = err.Error()
	}
	status := "ok"
	if dbErr != "" {
		status = "degraded"
	}
	// 附加活跃统计（尽力而为）。
	streamCount := 0
	if streams, err := h.svc.ListStreams(r.Context()); err == nil {
		streamCount = len(streams)
	}
	activeVer := 0
	if tv, err := h.svc.GetActiveThreshold(r.Context()); err == nil {
		activeVer = tv.Version
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service":                  "task199-quatdiag",
		"status":                   status,
		"time":                     time.Now().UTC(),
		"db":                       map[string]any{"status": map[bool]string{true: "ok", false: "error"}[dbErr == ""], "error": dbErr},
		"stream_count":             streamCount,
		"active_threshold_version": activeVer,
	})
}
