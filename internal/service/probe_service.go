package service

import (
	"errors"
	"time"

	"probe-calibration/internal/model"
	"probe-calibration/internal/storage"
)

// Clock 可注入时钟接口
type Clock interface {
	Now() time.Time
}

// RealClock 真实时钟
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

var (
	ErrProbeNotAvailable    = errors.New("探头不可用或不存在")
	ErrTaskAlreadyAssigned  = errors.New("任务已分配探头")
	ErrTaskNotAssigned      = errors.New("任务未分配探头")
	ErrTaskAlreadyCompleted = errors.New("任务已完成")
	ErrCalibrationExpired   = errors.New("校准已过期或不合格")
)

// ProbeService 业务服务
type ProbeService struct {
	store *storage.MemoryStore
	clock Clock
}

func NewProbeService(store *storage.MemoryStore, clock Clock) *ProbeService {
	return &ProbeService{store: store, clock: clock}
}

// RegisterProbe 登记探头
func (s *ProbeService) RegisterProbe(id, modelName string) (*model.Probe, error) {
	p := &model.Probe{ID: id, Model: modelName}
	if err := s.store.CreateProbe(p); err != nil {
		return nil, err
	}
	return p, nil
}

// RecordCalibration 登记校准记录
func (s *ProbeService) RecordCalibration(id, probeID string, qualified bool, validUntil time.Time) (*model.Calibration, error) {
	// 检查探头存在
	if _, err := s.store.GetProbe(probeID); err != nil {
		return nil, err
	}
	c := &model.Calibration{
		ID:          id,
		ProbeID:     probeID,
		Qualified:   qualified,
		PerformedAt: s.clock.Now(),
		ValidUntil:  validUntil,
	}
	if err := s.store.CreateCalibration(c); err != nil {
		return nil, err
	}
	return c, nil
}

// RegisterTask 登记检测任务
func (s *ProbeService) RegisterTask(id, probeModel string) (*model.Task, error) {
	t := &model.Task{
		ID:         id,
		ProbeModel: probeModel,
		Status:     model.TaskStatusPending,
	}
	if err := s.store.CreateTask(t); err != nil {
		return nil, err
	}
	return t, nil
}

// AssignProbe 为任务分配探头
func (s *ProbeService) AssignProbe(taskID string) (*model.Task, error) {
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return nil, err
	}
	if task.AssignedProbeID != "" {
		return nil, ErrTaskAlreadyAssigned
	}
	if task.Status == model.TaskStatusCompleted {
		return nil, ErrTaskAlreadyCompleted
	}

	// 查找可用探头：型号匹配、空闲、最近校准合格且未过期
	probes := s.store.ListProbes()
	now := s.clock.Now()
	for _, p := range probes {
		if p.Model != task.ProbeModel || p.AssignedTaskID != "" {
			continue
		}
		cal, err := s.store.GetLatestCalibrationForProbe(p.ID)
		if err != nil {
			continue // 没有校准记录，不可用
		}
		// 校准不合格，或已不在有效期内（now >= ValidUntil）即视为不可用。
		// 注意：不能给过期任何宽限期，否则检测会发生在校准有效期之外。
		// 此处与 ListAvailableProbesByModel 的判定保持一致（可用当且仅当 now.Before(ValidUntil)）。
		if !cal.Qualified || !now.Before(cal.ValidUntil) {
			continue // 校准不合格或已过期
		}
		// 找到可用探头，执行分配
		if err := s.store.AssignProbeToTask(p.ID, taskID); err != nil {
			// 并发冲突，继续尝试下一个
			continue
		}
		return s.store.GetTask(taskID)
	}
	return nil, ErrProbeNotAvailable
}

// CompleteTask 完成任务并释放探头
func (s *ProbeService) CompleteTask(taskID string) (*model.Task, error) {
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return nil, err
	}
	if task.AssignedProbeID == "" {
		return nil, ErrTaskNotAssigned
	}
	if task.Status == model.TaskStatusCompleted {
		return nil, ErrTaskAlreadyCompleted
	}
	if err := s.store.ReleaseProbeFromTask(task.AssignedProbeID, taskID); err != nil {
		return nil, err
	}
	return s.store.GetTask(taskID)
}

// ListAvailableProbesByModel 按型号查询可用探头
func (s *ProbeService) ListAvailableProbesByModel(modelName string) ([]*model.Probe, error) {
	probes := s.store.ListProbes()
	now := s.clock.Now()
	available := make([]*model.Probe, 0)
	for _, p := range probes {
		if p.Model != modelName || p.AssignedTaskID != "" {
			continue
		}
		cal, err := s.store.GetLatestCalibrationForProbe(p.ID)
		if err != nil {
			continue
		}
		if cal.Qualified && now.Before(cal.ValidUntil) {
			available = append(available, p)
		}
	}
	return available, nil
}
