package storage

import (
	"errors"
	"sync"
	"time"

	"probe-calibration/internal/model"
)

var (
	ErrProbeNotFound       = errors.New("探头不存在")
	ErrCalibrationNotFound = errors.New("校准记录不存在")
	ErrTaskNotFound        = errors.New("任务不存在")
)

// MemoryStore 基于内存的存储实现，并发安全
type MemoryStore struct {
	mu           sync.RWMutex
	probes       map[string]*model.Probe
	calibrations map[string]*model.Calibration
	tasks        map[string]*model.Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		probes:       make(map[string]*model.Probe),
		calibrations: make(map[string]*model.Calibration),
		tasks:        make(map[string]*model.Task),
	}
}

func (s *MemoryStore) CreateProbe(p *model.Probe) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.probes[p.ID]; exists {
		return errors.New("探头ID已存在")
	}
	s.probes[p.ID] = p
	return nil
}

func (s *MemoryStore) GetProbe(id string) (*model.Probe, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.probes[id]
	if !ok {
		return nil, ErrProbeNotFound
	}
	// 返回副本，避免外部修改
	cp := *p
	return &cp, nil
}

func (s *MemoryStore) ListProbes() []*model.Probe {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*model.Probe, 0, len(s.probes))
	for _, p := range s.probes {
		cp := *p
		result = append(result, &cp)
	}
	return result
}

func (s *MemoryStore) UpdateProbe(p *model.Probe) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.probes[p.ID]; !exists {
		return ErrProbeNotFound
	}
	s.probes[p.ID] = p
	return nil
}

func (s *MemoryStore) CreateCalibration(c *model.Calibration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.calibrations[c.ID]; exists {
		return errors.New("校准记录ID已存在")
	}
	s.calibrations[c.ID] = c
	return nil
}

func (s *MemoryStore) GetLatestCalibrationForProbe(probeID string) (*model.Calibration, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest *model.Calibration
	for _, c := range s.calibrations {
		if c.ProbeID != probeID {
			continue
		}
		// 选择“最新”的校准：PerformedAt 越晚越新；时间相同时按 ID 字典序保证
		// map 遍历顺序随机下的结果确定性。注意比较方向是 After（更晚），
		// 旧实现误用 Before 会取到最早记录而非最新记录。
		if latest == nil || c.PerformedAt.After(latest.PerformedAt) ||
			(c.PerformedAt.Equal(latest.PerformedAt) && c.ID > latest.ID) {
			latest = c
		}
	}
	if latest == nil {
		return nil, ErrCalibrationNotFound
	}
	cp := *latest
	return &cp, nil
}

func (s *MemoryStore) CreateTask(t *model.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tasks[t.ID]; exists {
		return errors.New("任务ID已存在")
	}
	s.tasks[t.ID] = t
	return nil
}

func (s *MemoryStore) GetTask(id string) (*model.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return nil, ErrTaskNotFound
	}
	cp := *t
	return &cp, nil
}

func (s *MemoryStore) UpdateTask(t *model.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tasks[t.ID]; !exists {
		return ErrTaskNotFound
	}
	s.tasks[t.ID] = t
	return nil
}

// AssignProbeToTask 原子操作：标记探头为占用，更新任务状态
func (s *MemoryStore) AssignProbeToTask(probeID, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.probes[probeID]
	if !ok {
		return ErrProbeNotFound
	}
	if p.AssignedTaskID != "" {
		return errors.New("探头已被占用")
	}
	t, ok := s.tasks[taskID]
	if !ok {
		return ErrTaskNotFound
	}
	p.AssignedTaskID = taskID
	t.AssignedProbeID = probeID
	t.Status = model.TaskStatusInProgress
	return nil
}

// ReleaseProbeFromTask 释放探头并完成任务
func (s *MemoryStore) ReleaseProbeFromTask(probeID, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.probes[probeID]
	if !ok {
		return ErrProbeNotFound
	}
	if p.AssignedTaskID != taskID {
		return errors.New("探头未分配给该任务")
	}
	t, ok := s.tasks[taskID]
	if !ok {
		return ErrTaskNotFound
	}
	p.AssignedTaskID = ""
	t.AssignedProbeID = ""
	t.Status = model.TaskStatusCompleted
	return nil
}

// 确保 time 被使用（用于可能的扩展）
var _ = time.Now
