package httpapi

import (
	"net/http"
	"testing"

	"task199-quatdiag/internal/model"
)

func TestBug07SequenceConflictMapsToConflict(t *testing.T) {
	status, code := mapError(model.ErrSeqConflict)
	if status != http.StatusConflict || code != "conflict" { t.Fatalf("mapping = %d/%s", status, code) }
}
