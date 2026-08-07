package qq

import (
	"fmt"
	"log"
	"regexp"
	"sync"
)

type ApprovalResult struct {
	Allowed bool
	Reason  string
}

type ApprovalManager struct {
	mu           sync.RWMutex
	pendingTasks map[string]chan ApprovalResult
}

var GlobalApprovalMgr = &ApprovalManager{
	pendingTasks: make(map[string]chan ApprovalResult),
}

// WaitForApproval notifies the current QQ conversation and blocks until it is approved or rejected.
func (m *ApprovalManager) WaitForApproval(taskID, toolName, args string, reporter *Reporter) (bool, string) {
	ch := make(chan ApprovalResult, 1)
	m.mu.Lock()
	m.pendingTasks[taskID] = ch
	m.mu.Unlock()

	notice := fmt.Sprintf("高危操作审批请求\n工具: %s\n参数: %s\n任务 ID: %s\n\n请回复 approve %s 放行，或 reject %s 拒绝。", toolName, args, taskID, taskID, taskID)
	if reporter != nil {
		reporter.send(notice)
	} else {
		log.Printf("[QQ][Approval] 等待审批任务 %s，但没有可用的 QQ 会话", taskID)
	}

	result := <-ch
	m.mu.Lock()
	delete(m.pendingTasks, taskID)
	m.mu.Unlock()
	return result.Allowed, result.Reason
}

func (m *ApprovalManager) ResolveApproval(taskID string, allowed bool, reason string) {
	m.mu.RLock()
	ch, exists := m.pendingTasks[taskID]
	m.mu.RUnlock()
	if !exists {
		return
	}

	log.Printf("[QQ][Approval] 收到审批结果 (TaskID: %s, Allowed: %t)", taskID, allowed)
	ch <- ApprovalResult{Allowed: allowed, Reason: reason}
}

func IsDangerousCommand(toolName, args string) bool {
	if toolName != "bash" && toolName != "write_file" && toolName != "edit_file" {
		return false
	}
	if toolName != "bash" {
		return false
	}

	for _, pattern := range []string{`rm\s+-r`, `sudo\s+`, `drop\s+`, `>.*\.go`} {
		if matched, _ := regexp.MatchString(pattern, args); matched {
			return true
		}
	}
	return false
}
