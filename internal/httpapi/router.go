package httpapi

import (
	"log"
	"net/http"

	"task199-quatdiag/internal/service"
)

// Handler HTTP 处理器聚合。
type Handler struct {
	svc    *service.Service
	logger *log.Logger
}

// NewHandler 构造 HTTP 处理器。
func NewHandler(svc *service.Service, logger *log.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

// Handler 组装路由（全部 /api 前缀，24 个端点）。
func (h *Handler) Handler() http.Handler {
	mux := http.NewServeMux()

	// 自检
	mux.HandleFunc("GET /api/health", h.handleHealth)

	// 遥测流
	mux.HandleFunc("POST /api/streams", h.handleCreateStream)
	mux.HandleFunc("GET /api/streams", h.handleListStreams)
	mux.HandleFunc("GET /api/streams/{id}", h.handleGetStream)
	mux.HandleFunc("POST /api/streams/{id}/seal", h.handleSealStream)
	mux.HandleFunc("POST /api/streams/{id}/samples", h.handleIngestSamples)
	mux.HandleFunc("GET /api/streams/{id}/samples", h.handleListSamples)
	mux.HandleFunc("GET /api/streams/{id}/samples/{seq}", h.handleGetSample)
	mux.HandleFunc("GET /api/streams/{id}/cursor", h.handleGetCursor)
	mux.HandleFunc("POST /api/streams/{id}/diagnose", h.handleDiagnose)

	// 异常段
	mux.HandleFunc("GET /api/anomalies", h.handleListAnomalies)
	mux.HandleFunc("GET /api/anomalies/{id}", h.handleGetAnomaly)
	mux.HandleFunc("POST /api/anomalies/{id}/confirm", h.handleConfirmAnomaly)
	mux.HandleFunc("POST /api/anomalies/{id}/ignore", h.handleIgnoreAnomaly)
	mux.HandleFunc("POST /api/anomalies/{id}/archive", h.handleArchiveAnomaly)

	// 阈值版本
	mux.HandleFunc("GET /api/thresholds", h.handleListThresholds)
	mux.HandleFunc("GET /api/thresholds/active", h.handleGetActiveThreshold)
	mux.HandleFunc("POST /api/thresholds", h.handleCreateThreshold)
	mux.HandleFunc("POST /api/thresholds/{id}/activate", h.handleActivateThreshold)

	// 诊断快照
	mux.HandleFunc("GET /api/snapshots", h.handleListSnapshots)
	mux.HandleFunc("POST /api/snapshots", h.handleCreateSnapshot)
	mux.HandleFunc("GET /api/snapshots/{id}", h.handleGetSnapshot)
	mux.HandleFunc("POST /api/snapshots/{id}/publish", h.handlePublishSnapshot)

	var root http.Handler = mux
	root = withRecover(h.logger, root)
	root = withLogging(h.logger, root)
	return root
}
