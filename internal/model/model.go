package model

import "time"

// Probe 表示无损检测探头
type Probe struct {
	ID            string `json:"id"`
	Model         string `json:"model"`
	AssignedTaskID string `json:"assigned_task_id,omitempty"` // 空表示空闲
}

// Calibration 表示探头校准记录
type Calibration struct {
	ID         string    `json:"id"`
	ProbeID    string    `json:"probe_id"`
	Qualified  bool      `json:"qualified"`
	PerformedAt time.Time `json:"performed_at"`
	ValidUntil time.Time `json:"valid_until"`
}

// Task 表示检测任务
type Task struct {
	ID              string `json:"id"`
	ProbeModel      string `json:"probe_model"`
	AssignedProbeID string `json:"assigned_probe_id,omitempty"` // 空表示未分配
	Status          string `json:"status"` // pending, in_progress, completed
}

const (
	TaskStatusPending    = "pending"
	TaskStatusInProgress = "in_progress"
	TaskStatusCompleted  = "completed"
)
