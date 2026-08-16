package main

import (
	"log"
	"net/http"
	"time"

	"probe-calibration/internal/httpapi"
	"probe-calibration/internal/service"
	"probe-calibration/internal/storage"
)

func main() {
	store := storage.NewMemoryStore()
	clock := &service.RealClock{}
	svc := service.NewProbeService(store, clock)
	handler := httpapi.NewHandler(svc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	addr := ":8080"
	log.Printf("服务启动，监听 %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// 确保 time 被使用，避免未使用导入（实际已使用）
var _ = time.Now
