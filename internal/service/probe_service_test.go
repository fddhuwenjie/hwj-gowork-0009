package service

import (
	"testing"
	"time"

	"probe-calibration/internal/model"
	"probe-calibration/internal/storage"
)

type mockClock struct {
	now time.Time
}

func (m mockClock) Now() time.Time { return m.now }

func setupService(now time.Time) (*ProbeService, *storage.MemoryStore) {
	store := storage.NewMemoryStore()
	svc := NewProbeService(store, mockClock{now: now})
	return svc, store
}

func TestAssignProbe_CalibrationExpired(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)

	// 登记探头
	_, err := svc.RegisterProbe("p1", "M1")
	if err != nil {
		t.Fatal(err)
	}
	// 校准已过期
	_, err = svc.RecordCalibration("c1", "p1", true, now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	// 登记任务
	_, err = svc.RegisterTask("t1", "M1")
	if err != nil {
		t.Fatal(err)
	}
	// 分配应失败：校准已过期（即便只过期一小时），不应给予宽限期
	_, err = svc.AssignProbe("t1")
	if err == nil {
		t.Fatal("期望分配失败，但成功")
	}
	if err != ErrProbeNotAvailable {
		t.Fatalf("期望 ErrProbeNotAvailable，得到 %v", err)
	}
}

// TestAssignProbe_CalibrationJustExpiredByOneHour 复现过期宽限问题：
// 校准刚过期一小时（远小于一天），必须被拒绝，不能被分配。
func TestAssignProbe_CalibrationJustExpiredByOneHour(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)

	_, _ = svc.RegisterProbe("p1", "M1")
	// 有效期截止到 1 小时前
	_, _ = svc.RecordCalibration("c1", "p1", true, now.Add(-time.Hour))
	_, _ = svc.RegisterTask("t1", "M1")

	task, err := svc.AssignProbe("t1")
	if err == nil {
		t.Fatalf("校准已过期1小时，分配应被拒绝，但成功分配到探头 %s", task.AssignedProbeID)
	}
	if err != ErrProbeNotAvailable {
		t.Fatalf("期望 ErrProbeNotAvailable，得到 %v", err)
	}
}

// TestAssignProbe_CalibrationExpiredByLessThanOneDay 确保过期不足一天的也会被拒绝，
// 而不是只有"过期超过一天"才拒绝。
func TestAssignProbe_CalibrationExpiredByLessThanOneDay(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)

	_, _ = svc.RegisterProbe("p1", "M1")
	// 有效期截止到 2 小时前（小于一天）
	_, _ = svc.RecordCalibration("c1", "p1", true, now.Add(-2*time.Hour))
	_, _ = svc.RegisterTask("t1", "M1")

	if _, err := svc.AssignProbe("t1"); err != ErrProbeNotAvailable {
		t.Fatalf("校准过期不足一天应被拒绝，期望 ErrProbeNotAvailable，得到 %v", err)
	}
}

// TestAssignProbe_ValidCalibration 确认未过期且合格的校准可被正常分配。
func TestAssignProbe_ValidCalibration(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)

	_, _ = svc.RegisterProbe("p1", "M1")
	// 合格且有效期在未来
	_, _ = svc.RecordCalibration("c1", "p1", true, now.Add(24*time.Hour))
	_, _ = svc.RegisterTask("t1", "M1")

	task, err := svc.AssignProbe("t1")
	if err != nil {
		t.Fatalf("未过期且合格的探头应可分配，得到错误 %v", err)
	}
	if task.AssignedProbeID != "p1" {
		t.Fatalf("期望分配 p1，得到 %s", task.AssignedProbeID)
	}
}

// TestAssignProbe_UnqualifiedCalibration 确认不合格的校准即便未过期也被拒绝。
func TestAssignProbe_UnqualifiedCalibration(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)

	_, _ = svc.RegisterProbe("p1", "M1")
	// 校准不合格，但有效期在未来
	_, _ = svc.RecordCalibration("c1", "p1", false, now.Add(24*time.Hour))
	_, _ = svc.RegisterTask("t1", "M1")

	if _, err := svc.AssignProbe("t1"); err == nil {
		t.Fatal("不合格校准的探头应被拒绝，但分配成功")
	}
}

func TestAssignProbe_OccupiedConflict(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)

	_, _ = svc.RegisterProbe("p1", "M1")
	_, _ = svc.RegisterProbe("p2", "M1")
	_, _ = svc.RecordCalibration("c1", "p1", true, now.Add(24*time.Hour))
	_, _ = svc.RecordCalibration("c2", "p2", true, now.Add(24*time.Hour))

	_, _ = svc.RegisterTask("t1", "M1")
	_, _ = svc.RegisterTask("t2", "M1")

	// 第一个任务分配成功
	_, err := svc.AssignProbe("t1")
	if err != nil {
		t.Fatal(err)
	}
	// 第二个任务应该分配到另一个探头，如果只有一个探头则失败，这里有两个探头应该成功
	task2, err := svc.AssignProbe("t2")
	if err != nil {
		t.Fatal(err)
	}
	if task2.AssignedProbeID == "" {
		t.Fatal("第二个任务应成功分配探头")
	}
	// 再次为已完成分配的任务分配，应失败
	_, err = svc.AssignProbe("t1")
	if err == nil {
		t.Fatal("期望失败，但成功")
	}
}

func TestCompleteTask_ReleaseProbe(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, store := setupService(now)

	_, _ = svc.RegisterProbe("p1", "M1")
	_, _ = svc.RecordCalibration("c1", "p1", true, now.Add(24*time.Hour))
	_, _ = svc.RegisterTask("t1", "M1")

	task, err := svc.AssignProbe("t1")
	if err != nil {
		t.Fatal(err)
	}
	probeID := task.AssignedProbeID
	// 探头应被占用
	p, _ := store.GetProbe(probeID)
	if p.AssignedTaskID != "t1" {
		t.Fatal("探头未被正确占用")
	}
	// 完成任务
	completedTask, err := svc.CompleteTask("t1")
	if err != nil {
		t.Fatal(err)
	}
	if completedTask.Status != model.TaskStatusCompleted {
		t.Fatal("任务状态应为 completed")
	}
	// 探头应被释放
	p, _ = store.GetProbe(probeID)
	if p.AssignedTaskID != "" {
		t.Fatal("探头未被释放")
	}
}

func TestListAvailableProbesByModel_Filter(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)

	_, _ = svc.RegisterProbe("p1", "M1")
	_, _ = svc.RegisterProbe("p2", "M1")
	_, _ = svc.RegisterProbe("p3", "M2")

	_, _ = svc.RecordCalibration("c1", "p1", true, now.Add(time.Hour))
	_, _ = svc.RecordCalibration("c2", "p2", true, now.Add(time.Hour))
	_, _ = svc.RecordCalibration("c3", "p3", true, now.Add(time.Hour))

	// 占用 p1
	_, _ = svc.RegisterTask("t1", "M1")
	_, _ = svc.AssignProbe("t1")

	available, err := svc.ListAvailableProbesByModel("M1")
	if err != nil {
		t.Fatal(err)
	}
	if len(available) != 1 {
		t.Fatalf("期望1个可用探头，得到 %d", len(available))
	}
	if available[0].ID != "p2" {
		t.Fatalf("期望 p2，得到 %s", available[0].ID)
	}
}
