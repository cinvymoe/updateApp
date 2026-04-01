package command

import (
	"sort"
	"sync"
	"time"
	"upgrade-server/internal/config"

	"github.com/google/uuid"
)

// Queue 命令队列
type Queue struct {
	commands map[string][]*Command // deviceID -> commands
	mu       sync.RWMutex
	config   *config.Config
	onSave   func(*Command) // 保存到数据库的回调
}

// NewQueue 创建命令队列
func NewQueue(cfg *config.Config) *Queue {
	return &Queue{
		commands: make(map[string][]*Command),
		config:   cfg,
	}
}

// SetSaveCallback 设置保存回调
func (q *Queue) SetSaveCallback(callback func(*Command)) {
	q.onSave = callback
}

// AddCommand 添加命令
func (q *Queue) AddCommand(deviceID, cmdType string, params map[string]interface{}, priority int) (*Command, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	// 检查是否已存在相同类型的待处理命令
	for _, existingCmd := range q.commands[deviceID] {
		if existingCmd.Type == cmdType && existingCmd.Status == StatusPending {
			// 相同类型的命令已存在，返回现有命令
			return existingCmd, nil
		}
	}

	now := time.Now()
	expiresAt := now.Add(time.Duration(q.config.CommandQueue.DefaultCommandTimeout) * time.Second)

	cmd := &Command{
		ID:        uuid.New().String(),
		DeviceID:  deviceID,
		Type:      cmdType,
		Params:    params,
		Priority:  priority,
		Status:    StatusPending,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	}

	q.commands[deviceID] = append(q.commands[deviceID], cmd)

	// 保存到数据库
	if q.onSave != nil {
		q.onSave(cmd)
	}

	return cmd, nil
}

// GetPendingCommands 获取待发送的命令
func (q *Queue) GetPendingCommands(deviceID string) []*Command {
	q.mu.Lock()
	defer q.mu.Unlock()

	var pending []*Command
	now := time.Now()

	for _, cmd := range q.commands[deviceID] {
		if cmd.Status == StatusPending && now.Before(cmd.ExpiresAt) {
			pending = append(pending, cmd)
		}
	}

	// 按优先级排序
	sort.Slice(pending, func(i, j int) bool {
		if pending[i].Priority != pending[j].Priority {
			return pending[i].Priority > pending[j].Priority
		}
		return pending[i].CreatedAt.Before(pending[j].CreatedAt)
	})

	return pending
}

// MarkAsSent 标记命令为已发送
func (q *Queue) MarkAsSent(commandIDs []string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	now := time.Now()
	for deviceID, cmds := range q.commands {
		for i := range cmds {
			for _, id := range commandIDs {
				if cmds[i].ID == id {
					cmds[i].Status = StatusSent
					cmds[i].SentAt = &now
					// 更新数据库
					if q.onSave != nil {
						q.onSave(cmds[i])
					}
				}
			}
		}
		q.commands[deviceID] = cmds
	}
}

// UpdateStatus 更新命令状态
func (q *Queue) UpdateStatus(commandID, status, message string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	now := time.Now()
	for deviceID, cmds := range q.commands {
		for i := range cmds {
			if cmds[i].ID == commandID {
				cmds[i].Status = status
				cmds[i].ExecutedAt = &now
				cmds[i].Result = message

				// 更新数据库
				if q.onSave != nil {
					q.onSave(cmds[i])
				}

				// 如果是终态，从队列移除
				if status == StatusSuccess || status == StatusFailed {
					q.commands[deviceID] = append(cmds[:i], cmds[i+1:]...)
				}
				return nil
			}
		}
	}
	return nil
}

// GetCommand 获取命令
func (q *Queue) GetCommand(commandID string) (*Command, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()

	for _, cmds := range q.commands {
		for _, cmd := range cmds {
			if cmd.ID == commandID {
				return cmd, true
			}
		}
	}
	return nil, false
}

// ListCommands 列出设备的所有命令
func (q *Queue) ListCommands(deviceID string) []*Command {
	q.mu.RLock()
	defer q.mu.RUnlock()

	cmds := q.commands[deviceID]
	result := make([]*Command, len(cmds))
	copy(result, cmds)
	return result
}

// CancelCommand 取消命令
func (q *Queue) CancelCommand(commandID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	for deviceID, cmds := range q.commands {
		for i := range cmds {
			if cmds[i].ID == commandID {
				if cmds[i].Status == StatusPending {
					cmds[i].Status = StatusCancelled
					q.commands[deviceID] = append(cmds[:i], cmds[i+1:]...)
					return nil
				}
			}
		}
	}
	return nil
}

// CleanupExpired 清理过期命令
func (q *Queue) CleanupExpired() {
	ticker := time.NewTicker(time.Duration(q.config.CommandQueue.CommandCleanupInterval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		q.mu.Lock()
		now := time.Now()

		for deviceID, cmds := range q.commands {
			var active []*Command
			for _, cmd := range cmds {
				if cmd.Status == StatusPending && now.After(cmd.ExpiresAt) {
					cmd.Status = StatusExpired
				} else if cmd.Status != StatusSuccess && cmd.Status != StatusFailed && cmd.Status != StatusExpired {
					active = append(active, cmd)
				}
			}
			q.commands[deviceID] = active
		}
		q.mu.Unlock()
	}
}
