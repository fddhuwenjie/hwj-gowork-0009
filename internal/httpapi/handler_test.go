package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"probe-calibration/internal/service"
	"probe-calibration/internal/storage"
)

type mockClock struct {
	now time.Time
}

func (m mockClock) Now() time.Time { return m.now }

func setupHandler(now time.Time) *Handler {
	store := storage.NewMemoryStore()
	svc := service.NewProbeService(store, mockClock{now: now})
	return NewHandler(svc)
}

func TestRegisterProbeHandler(t *testing.T) {
	h := setupHandler(time.Now())
	body := `{"id":"p1","model":"M1"}`
	req := httptest.NewRequest(http.MethodPost, "/probes", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("期望 201，得到 %d", w.Code)
	}
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["id"] != "p1" || resp["model"] != "M1" {
		t.Fatalf("响应内容错误: %v", resp)
	}
}

func TestAssignProbeHandler_Success(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	h := setupHandler(now)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// 登记探头
	req1 := httptest.NewRequest(http.MethodPost, "/probes", bytes.NewBufferString(`{"id":"p1","model":"M1"}`))
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req1)

	// 登记校准
	req2 := httptest.NewRequest(http.MethodPost, "/calibrations", bytes.NewBufferString(`{"id":"c1","probe_id":"p1","qualified":true,"valid_until":"2024-12-31T00:00:00Z"}`))
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)

	// 登记任务
	req3 := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"id":"t1","probe_model":"M1"}`))
	w3 := httptest.NewRecorder()
	mux.ServeHTTP(w3, req3)

	// 分配
	req4 := httptest.NewRequest(http.MethodPost, "/tasks/t1/assign", nil)
	w4 := httptest.NewRecorder()
	mux.ServeHTTP(w4, req4)

	if w4.Code != http.StatusOK {
		t.Fatalf("期望 200，得到 %d, body: %s", w4.Code, w4.Body.String())
	}
}
