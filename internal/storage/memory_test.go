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

// TestGetLatestCalibrationForProbe_NewerOverwritesOlder 复现并锁定“最近校准未生效”问题：
// 先登记合格（较早）记录，再新增不合格（较晚）记录，取到的“最新”必须是后者。
// 同时验证插入顺序无关——即便先插较晚记录，结果仍为较晚记录。
func TestGetLatestCalibrationForProbe_NewerOverwritesOlder(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	oldPass := &model.Calibration{ID: "old-pass", ProbeID: "p1", Qualified: true, PerformedAt: now, ValidUntil: now.Add(24 * time.Hour)}
	newFail := &model.Calibration{ID: "new-fail", ProbeID: "p1", Qualified: false, PerformedAt: now.Add(time.Hour), ValidUntil: now.Add(48 * time.Hour)}

	cases := []struct {
		name  string
		order []*model.Calibration
	}{
		{"old-first", []*model.Calibration{oldPass, newFail}},
		{"new-first", []*model.Calibration{newFail, oldPass}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := NewMemoryStore()
			for _, c := range tc.order {
				if err := store.CreateCalibration(c); err != nil {
					t.Fatal(err)
				}
			}
			latest, err := store.GetLatestCalibrationForProbe("p1")
			if err != nil {
				t.Fatal(err)
			}
			if latest.ID != "new-fail" {
				t.Fatalf("最新记录应为 new-fail（较晚时间），得到 %s", latest.ID)
			}
			if latest.Qualified {
				t.Fatal("最新记录应为不合格，但取到合格记录")
			}
		})
	}
}

// TestGetLatestCalibrationForProbe_TieBreakDeterministic 校准时间相同时，
// 按 ID 字典序打破平局，保证 map 随机遍历下结果仍确定。
func TestGetLatestCalibrationForProbe_TieBreakDeterministic(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	ca := &model.Calibration{ID: "ca", ProbeID: "p1", PerformedAt: now, ValidUntil: now.Add(time.Hour)}
	cb := &model.Calibration{ID: "cb", ProbeID: "p1", PerformedAt: now, ValidUntil: now.Add(time.Hour)}
	// 多轮创建以打乱可能的插入顺序，结果应始终一致
	for _, order := range [][]*model.Calibration{{ca, cb}, {cb, ca}} {
		store := NewMemoryStore()
		_ = store.CreateCalibration(order[0])
		_ = store.CreateCalibration(order[1])
		latest, err := store.GetLatestCalibrationForProbe("p1")
		if err != nil {
			t.Fatal(err)
		}
		if latest.ID != "cb" {
			t.Fatalf("相同时间应按 ID 取较大者 cb，得到 %s", latest.ID)
		}
	}
}
