package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task199-quatdiag/internal/service"
	"task199-quatdiag/internal/store"
)

func TestRouterHealthAndStreamLifecycle(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "httpapi.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	handler := NewHandler(service.New(st), log.New(io.Discard, "", 0)).Handler()
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := server.Client().Get(server.URL + "/api/health")
	if err != nil {
		t.Fatalf("health request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		t.Fatalf("health status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var health struct {
		Service string `json:"service"`
		Status  string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		resp.Body.Close()
		t.Fatalf("decode health: %v", err)
	}
	resp.Body.Close()
	if health.Service != "task199-quatdiag" || health.Status != "ok" {
		t.Fatalf("health = %+v", health)
	}

	body, err := json.Marshal(map[string]string{
		"id": "http-stream", "name": "HTTP stream", "mode": "sun_pointing",
	})
	if err != nil {
		t.Fatalf("marshal stream: %v", err)
	}
	resp, err = server.Client().Post(server.URL+"/api/streams", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create stream request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create stream status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	var stream struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&stream); err != nil {
		t.Fatalf("decode stream: %v", err)
	}
	if stream.ID != "http-stream" || stream.Status != "receiving" {
		t.Fatalf("stream = %+v", stream)
	}
}
