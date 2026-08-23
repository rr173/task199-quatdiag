// Package httpapi HTTP 层：以 /api 前缀暴露全部 REST 接口，
// 统一 JSON 编码、错误映射与中间件（日志、panic 恢复、请求限流）。
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"task199-quatdiag/internal/model"
)

// errorBody 统一错误响应。
type errorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// writeJSON 写出 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// writeErr 写出错误响应（含领域错误到 HTTP 状态码映射）。
func writeErr(w http.ResponseWriter, err error) {
	status, code := mapError(err)
	writeJSON(w, status, errorBody{Error: err.Error(), Code: code})
}

// mapError 领域错误 -> HTTP 状态码/错误码。
func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, model.ErrInvalidInput),
		errors.Is(err, model.ErrEmptyBatch),
		errors.Is(err, model.ErrZeroQuaternion),
		errors.Is(err, model.ErrFutureTimestamp):
		return http.StatusBadRequest, "bad_request"
	case errors.Is(err, model.ErrStreamNotFound),
		errors.Is(err, model.ErrAnomalyNotFound),
		errors.Is(err, model.ErrThresholdNotFound),
		errors.Is(err, model.ErrSnapshotNotFound):
		return http.StatusNotFound, "not_found"
	case errors.Is(err, model.ErrStreamSealed),
		errors.Is(err, model.ErrSnapshotState):
		return http.StatusConflict, "conflict"
	case errors.Is(err, model.ErrSeqConflict):
		return http.StatusBadRequest, "bad_request"
	case errors.Is(err, model.ErrSeqPast),
		errors.Is(err, model.ErrStreamGap):
		return http.StatusConflict, "conflict"
	default:
		return http.StatusInternalServerError, "internal"
	}
}

// parseID 解析路径 ID。
func parseID(pathValue string) (int64, error) {
	var id int64
	if _, err := fmtSscan(pathValue, &id); err != nil {
		return 0, model.ErrInvalidInput
	}
	return id, nil
}
