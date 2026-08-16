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
	// 分配应失败
	_, err = svc.AssignProbe("t1")
	if err == nil {
		t.Fatal("期望分配失败，但成功")
	}
	if err != ErrProbeNotAvailable {
		t.Fatalf("期望 ErrProbeNotAvailable，得到 %v", err)
	}
}

func TestAssignProbeUsesLatestCalibrationResult(t *testing.T) {
	now := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)
	_, _ = svc.RegisterProbe("p1", "M1")
	_, _ = svc.RegisterTask("t1", "M1")
	_, _ = svc.RecordCalibration("old-pass", "p1", true, now.Add(24*time.Hour))

	svc.clock = mockClock{now: now.Add(time.Hour)}
	_, _ = svc.RecordCalibration("new-fail", "p1", false, now.Add(48*time.Hour))
	if _, err := svc.AssignProbe("t1"); err != ErrProbeNotAvailable {
		t.Fatalf("最近校准不合格时应拒绝分配, 实际 %v", err)
	}
}

// TestAssignProbe_LatestPassOverridesEarlierFail 镜像场景：先不合格、后合格且时间更晚，
// 最近校准合格时应允许分配（证明“取最新”而非“取最早/取不合格”）。
func TestAssignProbe_LatestPassOverridesEarlierFail(t *testing.T) {
	now := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)
	_, _ = svc.RegisterProbe("p1", "M1")
	_, _ = svc.RegisterTask("t1", "M1")
	// 先登记不合格（较早）
	_, _ = svc.RecordCalibration("old-fail", "p1", false, now.Add(24*time.Hour))
	// 再登记合格（较晚）
	svc.clock = mockClock{now: now.Add(time.Hour)}
	_, _ = svc.RecordCalibration("new-pass", "p1", true, now.Add(48*time.Hour))

	task, err := svc.AssignProbe("t1")
	if err != nil {
		t.Fatalf("最近校准合格时应允许分配, 实际 %v", err)
	}
	if task.AssignedProbeID != "p1" {
		t.Fatalf("期望分配 p1, 得到 %s", task.AssignedProbeID)
	}
}

// TestAssignProbe_ValidUntilBoundaryIsExpired 校验有效期边界判断一致性：
// 当 now == ValidUntil 时，校准视为已过期，AssignProbe 与 ListAvailableProbesByModel
// 行为应一致（均不可用）。
func TestAssignProbe_ValidUntilBoundaryIsExpired(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := setupService(now)
	_, _ = svc.RegisterProbe("p1", "M1")
	// ValidUntil 恰好等于 now
	_, _ = svc.RecordCalibration("c1", "p1", true, now)
	_, _ = svc.RegisterTask("t1", "M1")

	if _, err := svc.AssignProbe("t1"); err != ErrProbeNotAvailable {
		t.Fatalf("now==ValidUntil 应视为已过期并拒绝分配, 实际 %v", err)
	}
	available, err := svc.ListAvailableProbesByModel("M1")
	if err != nil {
		t.Fatal(err)
	}
	if len(available) != 0 {
		t.Fatalf("now==ValidUntil 时 ListAvailableProbesByModel 应返回空, 得到 %d 个", len(available))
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
