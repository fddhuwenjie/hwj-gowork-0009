package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"probe-calibration/internal/service"
)

type Handler struct {
	svc *service.ProbeService
}

func NewHandler(svc *service.ProbeService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/probes", h.handleProbes)
	mux.HandleFunc("/calibrations", h.handleCalibrations)
	mux.HandleFunc("/tasks", h.handleTasks)
	mux.HandleFunc("/tasks/", h.handleTaskAction)
}

func (h *Handler) handleProbes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.registerProbe(w, r)
	case http.MethodGet:
		h.listAvailableProbes(w, r)
	default:
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) registerProbe(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string `json:"id"`
		Model string `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "无效的请求体", http.StatusBadRequest)
		return
	}
	if req.ID == "" || req.Model == "" {
		http.Error(w, "id和model不能为空", http.StatusBadRequest)
		return
	}
	probe, err := h.svc.RegisterProbe(req.ID, req.Model)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusCreated, probe)
}

func (h *Handler) listAvailableProbes(w http.ResponseWriter, r *http.Request) {
	modelName := r.URL.Query().Get("model")
	if modelName == "" {
		http.Error(w, "缺少model参数", http.StatusBadRequest)
		return
	}
	probes, err := h.svc.ListAvailableProbesByModel(modelName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, probes)
}

func (h *Handler) handleCalibrations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID         string `json:"id"`
		ProbeID    string `json:"probe_id"`
		Qualified  bool   `json:"qualified"`
		ValidUntil string `json:"valid_until"` // RFC3339
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "无效的请求体", http.StatusBadRequest)
		return
	}
	if req.ID == "" || req.ProbeID == "" || req.ValidUntil == "" {
		http.Error(w, "id、probe_id、valid_until不能为空", http.StatusBadRequest)
		return
	}
	validUntil, err := time.Parse(time.RFC3339, req.ValidUntil)
	if err != nil {
		http.Error(w, "valid_until格式错误，应为RFC3339", http.StatusBadRequest)
		return
	}
	cal, err := h.svc.RecordCalibration(req.ID, req.ProbeID, req.Qualified, validUntil)
	if err != nil {
		// 区分探头不存在与其他错误
		status := http.StatusConflict
		if strings.Contains(err.Error(), "探头不存在") {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSON(w, http.StatusCreated, cal)
}

func (h *Handler) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID         string `json:"id"`
		ProbeModel string `json:"probe_model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "无效的请求体", http.StatusBadRequest)
		return
	}
	if req.ID == "" || req.ProbeModel == "" {
		http.Error(w, "id和probe_model不能为空", http.StatusBadRequest)
		return
	}
	task, err := h.svc.RegisterTask(req.ID, req.ProbeModel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (h *Handler) handleTaskAction(w http.ResponseWriter, r *http.Request) {
	// 路径 /tasks/{id}/assign 或 /tasks/{id}/complete
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	taskID := parts[0]
	action := parts[1]
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}
	var task interface{}
	var err error
	switch action {
	case "assign":
		task, err = h.svc.AssignProbe(taskID)
	case "complete":
		task, err = h.svc.CompleteTask(taskID)
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case strings.Contains(err.Error(), "不存在"):
			status = http.StatusNotFound
		case strings.Contains(err.Error(), "冲突") || strings.Contains(err.Error(), "已") || strings.Contains(err.Error(), "未"):
			status = http.StatusConflict
		case strings.Contains(err.Error(), "不可用"):
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
