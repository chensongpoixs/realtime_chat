package session

import (
	"log/slog"
	"sync"
	"time"

	"realtime_chat/config"
	"realtime_chat/llm"
)

// Session 代表一个客户端会话
type Session struct {
	ID          string          // UUID
	VoiceMode   bool            // 实时语音模式开关
	Voice       string          // "female" | "male"
	Speed       float64         // TTS 语速
	ChatHistory []llm.Message   // 对话历史
	CreatedAt   time.Time
	LastActive  time.Time
}

// Manager 全局会话管理器
type Manager struct {
	sessions   sync.Map // map[string]*Session
	cfg        config.SessionConfig
	shutdownCh chan struct{}
}

// NewManager 创建会话管理器
func NewManager(cfg config.SessionConfig) *Manager {
	m := &Manager{
		cfg:        cfg,
		shutdownCh: make(chan struct{}),
	}
	go m.cleanupLoop()
	return m
}

// Create 创建新会话
func (m *Manager) Create(id string) *Session {
	s := &Session{
		ID:         id,
		VoiceMode:  false, // 默认文本模式
		Voice:      "female",
		Speed:      1.0,
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
	}
	m.sessions.Store(id, s)
	slog.Info("会话创建", "session_id", id)
	return s
}

// Get 获取会话
func (m *Manager) Get(id string) (*Session, bool) {
	v, ok := m.sessions.Load(id)
	if !ok {
		return nil, false
	}
	s := v.(*Session)
	s.LastActive = time.Now()
	return s, true
}

// Remove 移除会话
func (m *Manager) Remove(id string) {
	m.sessions.Delete(id)
	slog.Info("会话移除", "session_id", id)
}

// Count 返回活跃会话数
func (m *Manager) Count() int {
	count := 0
	m.sessions.Range(func(_, _ interface{}) bool {
		count++
		return true
	})
	return count
}

// CountStr 返回会话数的字符串表示
func (m *Manager) CountStr() string {
	return itoa(m.Count())
}

// Shutdown 关闭管理器
func (m *Manager) Shutdown() {
	close(m.shutdownCh)
}

// cleanupLoop 定期清理超时会话
func (m *Manager) cleanupLoop() {
	interval := time.Duration(m.cfg.CleanupInterval) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.cleanup()
		case <-m.shutdownCh:
			return
		}
	}
}

func (m *Manager) cleanup() {
	now := time.Now()
	timeout := time.Duration(m.cfg.IdleTimeout) * time.Second
	removed := 0

	m.sessions.Range(func(key, value interface{}) bool {
		s := value.(*Session)
		if now.Sub(s.LastActive) > timeout {
			m.sessions.Delete(key)
			removed++
		}
		return true
	})

	if removed > 0 {
		slog.Info("清理超时会话", "count", removed)
	}
}

// itoa 简单的整数转字符串
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
