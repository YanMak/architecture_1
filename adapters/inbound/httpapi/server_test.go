package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"lesson/adapters/inbound/httpapi"
	"lesson/adapters/outbound/repo/memory"
	"lesson/app"
)

func TestIncrementAndGet_E2E(t *testing.T) {
	repo := memory.New()
	uc := app.NewUseCases(repo)
	srv := httpapi.NewServer(uc)

	// 1) POST /counters/kitchen/increment {"by":3}
	body := []byte(`{"by":3}`)
	req := httptest.NewRequest(http.MethodPost, "/counters/kitchen/increment", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", w.Code, w.Body.String())
	}

	// 2) GET /counters/kitchen
	req2 := httptest.NewRequest(http.MethodGet, "/counters/kitchen", nil)
	w2 := httptest.NewRecorder()

	srv.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	var out struct {
		ID    string `json:"id"`
		Value int    `json:"value"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if out.ID != "kitchen" || out.Value != 3 {
		t.Fatalf("expected {id:kitchen,value:3}, got %+v", out)
	}

	// 3) Ошибка валидации: by=0 → 400
	req3 := httptest.NewRequest(http.MethodPost, "/counters/kitchen/increment", bytes.NewReader([]byte(`{"by":0}`)))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()

	srv.ServeHTTP(w3, req3)
	if w3.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w3.Code)
	}
}
