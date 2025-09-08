package integration

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// LogEntry 日志条目
type LogEntry struct {
	Timestamp time.Time              `json:"@timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"content"`
	Caller    string                 `json:"caller"`
	TaskID    string                 `json:"task_id,omitempty"`
	Fields    map[string]interface{} `json:"-"` // 其他字段
}

// LogCollector 日志收集器
type LogCollector struct {
	logs       map[string][]LogEntry // taskID -> logs
	allLogs    []LogEntry            // 所有日志
	mu         sync.RWMutex
	logFile    *os.File
	logReader  *bufio.Scanner
	stopChan   chan struct{}
	isRunning  bool
}

// NewLogCollector 创建新的日志收集器
func NewLogCollector() *LogCollector {
	return &LogCollector{
		logs:     make(map[string][]LogEntry),
		allLogs:  make([]LogEntry, 0),
		stopChan: make(chan struct{}),
	}
}

// StartCollecting 开始收集日志
func (lc *LogCollector) StartCollecting(logSource io.Reader) {
	lc.mu.Lock()
	if lc.isRunning {
		lc.mu.Unlock()
		return
	}
	lc.isRunning = true
	lc.mu.Unlock()

	lc.logReader = bufio.NewScanner(logSource)
	
	go lc.collectLoop()
}

// StartCollectingFromFile 从文件开始收集日志
func (lc *LogCollector) StartCollectingFromFile(logFilePath string) error {
	file, err := os.Open(logFilePath)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	
	lc.logFile = file
	lc.StartCollecting(file)
	return nil
}

// StopCollecting 停止收集日志
func (lc *LogCollector) StopCollecting() {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	if !lc.isRunning {
		return
	}

	close(lc.stopChan)
	lc.isRunning = false

	if lc.logFile != nil {
		lc.logFile.Close()
		lc.logFile = nil
	}
}

// collectLoop 日志收集循环
func (lc *LogCollector) collectLoop() {
	for {
		select {
		case <-lc.stopChan:
			return
		default:
			if lc.logReader.Scan() {
				line := lc.logReader.Text()
				if entry := lc.parseLogLine(line); entry != nil {
					lc.addLogEntry(*entry)
				}
			} else {
				// 没有更多日志，稍等一下
				time.Sleep(100 * time.Millisecond)
			}
		}
	}
}

// parseLogLine 解析日志行
func (lc *LogCollector) parseLogLine(line string) *LogEntry {
	if strings.TrimSpace(line) == "" {
		return nil
	}

	var entry LogEntry
	
	// 尝试解析JSON格式的日志
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		// 如果不是JSON格式，尝试解析普通文本格式
		return lc.parseTextLogLine(line)
	}

	// 解析其他字段
	var rawEntry map[string]interface{}
	if err := json.Unmarshal([]byte(line), &rawEntry); err == nil {
		entry.Fields = make(map[string]interface{})
		for key, value := range rawEntry {
			switch key {
			case "@timestamp", "level", "content", "caller", "task_id":
				// 这些字段已经在结构体中定义
				continue
			default:
				entry.Fields[key] = value
			}
		}
		
		// 尝试从字段中提取task_id
		if entry.TaskID == "" {
			if taskID, ok := rawEntry["task_id"].(string); ok {
				entry.TaskID = taskID
			}
		}
	}

	return &entry
}

// parseTextLogLine 解析文本格式的日志行
func (lc *LogCollector) parseTextLogLine(line string) *LogEntry {
	// 简单的文本日志解析
	// 格式: [时间] [级别] 消息
	parts := strings.SplitN(line, " ", 3)
	if len(parts) < 3 {
		return &LogEntry{
			Timestamp: time.Now(),
			Level:     "unknown",
			Message:   line,
			Fields:    make(map[string]interface{}),
		}
	}

	// 尝试解析时间戳
	timestamp := time.Now()
	if len(parts[0]) > 2 {
		timeStr := strings.Trim(parts[0], "[]")
		if t, err := time.Parse("2006-01-02T15:04:05.000Z07:00", timeStr); err == nil {
			timestamp = t
		}
	}

	// 解析级别
	level := strings.Trim(parts[1], "[]")
	
	// 消息
	message := parts[2]

	return &LogEntry{
		Timestamp: timestamp,
		Level:     level,
		Message:   message,
		Fields:    make(map[string]interface{}),
	}
}

// addLogEntry 添加日志条目
func (lc *LogCollector) addLogEntry(entry LogEntry) {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	// 添加到所有日志
	lc.allLogs = append(lc.allLogs, entry)

	// 如果有task_id，添加到对应的任务日志
	if entry.TaskID != "" {
		if _, exists := lc.logs[entry.TaskID]; !exists {
			lc.logs[entry.TaskID] = make([]LogEntry, 0)
		}
		lc.logs[entry.TaskID] = append(lc.logs[entry.TaskID], entry)
	}
}

// GetTaskLogs 获取指定任务的日志
func (lc *LogCollector) GetTaskLogs(taskID string) []LogEntry {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	if logs, exists := lc.logs[taskID]; exists {
		// 返回副本
		result := make([]LogEntry, len(logs))
		copy(result, logs)
		return result
	}

	return []LogEntry{}
}

// GetAllLogs 获取所有日志
func (lc *LogCollector) GetAllLogs() []LogEntry {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	// 返回副本
	result := make([]LogEntry, len(lc.allLogs))
	copy(result, lc.allLogs)
	return result
}

// GetLogsContaining 获取包含指定内容的日志
func (lc *LogCollector) GetLogsContaining(content string) []LogEntry {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	var result []LogEntry
	for _, entry := range lc.allLogs {
		if strings.Contains(entry.Message, content) {
			result = append(result, entry)
		}
	}

	return result
}

// GetLogsByLevel 获取指定级别的日志
func (lc *LogCollector) GetLogsByLevel(level string) []LogEntry {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	var result []LogEntry
	for _, entry := range lc.allLogs {
		if strings.EqualFold(entry.Level, level) {
			result = append(result, entry)
		}
	}

	return result
}

// GetLogsSince 获取指定时间之后的日志
func (lc *LogCollector) GetLogsSince(since time.Time) []LogEntry {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	var result []LogEntry
	for _, entry := range lc.allLogs {
		if entry.Timestamp.After(since) {
			result = append(result, entry)
		}
	}

	return result
}

// ClearLogs 清空所有日志
func (lc *LogCollector) ClearLogs() {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	lc.logs = make(map[string][]LogEntry)
	lc.allLogs = make([]LogEntry, 0)
}

// GetLogCount 获取日志数量
func (lc *LogCollector) GetLogCount() int {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	return len(lc.allLogs)
}

// GetTaskLogCount 获取指定任务的日志数量
func (lc *LogCollector) GetTaskLogCount(taskID string) int {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	if logs, exists := lc.logs[taskID]; exists {
		return len(logs)
	}

	return 0
}

// WaitForLog 等待包含指定内容的日志出现
func (lc *LogCollector) WaitForLog(content string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	
	for time.Now().Before(deadline) {
		logs := lc.GetLogsContaining(content)
		if len(logs) > 0 {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	
	return false
}

// WaitForTaskLog 等待指定任务的日志出现
func (lc *LogCollector) WaitForTaskLog(taskID, content string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	
	for time.Now().Before(deadline) {
		logs := lc.GetTaskLogs(taskID)
		for _, log := range logs {
			if strings.Contains(log.Message, content) {
				return true
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	
	return false
}
