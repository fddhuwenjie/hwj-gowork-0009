package storage

import (
	"testing"
	"time"

	"probe-calibration/internal/model"
)

func TestAssignProbeToTask_And_Release(t *testing.T) {
	store := NewMemoryStore()
	probe := &model.Probe{ID: "p1", Model: "M1"}
	task := &model.Task{ID: "t1", ProbeModel: "M1", Status: model.TaskStatusPending}
	_ = store.CreateProbe(probe)
	_ = store.CreateTask(task)

	err := store.AssignProbeToTask("p1", "t1")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := store.GetProbe("p1")
	if p.AssignedTaskID != "t1" {
		t.Fatal("探头未正确分配")
	}
	tsk, _ := store.GetTask("t1")
	if tsk.AssignedProbeID != "p1" || tsk.Status != model.TaskStatusInProgress {
		t.Fatal("任务状态未更新")
	}

	err = store.ReleaseProbeFromTask("p1", "t1")
	if err != nil {
		t.Fatal(err)
	}
	p, _ = store.GetProbe("p1")
	if p.AssignedTaskID != "" {
		t.Fatal("探头未释放")
	}
	tsk, _ = store.GetTask("t1")
	if tsk.Status != model.TaskStatusCompleted {
		t.Fatal("任务未完成")
	}
}

func TestGetLatestCalibrationForProbe(t *testing.T) {
	store := NewMemoryStore()
	now := time.Now()
	c1 := &model.Calibration{ID: "c1", ProbeID: "p1", PerformedAt: now, ValidUntil: now.Add(time.Hour)}
	c2 := &model.Calibration{ID: "c2", ProbeID: "p1", PerformedAt: now.Add(time.Minute), ValidUntil: now.Add(2 * time.Hour)}
	_ = store.CreateCalibration(c1)
	_ = store.CreateCalibration(c2)
	latest, err := store.GetLatestCalibrationForProbe("p1")
	if err != nil {
		t.Fatal(err)
	}
	if latest.ID != "c2" {
		t.Fatalf("期望 c2，得到 %s", latest.ID)
	}
}
