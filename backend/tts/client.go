package tts

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"realtime_chat/config"
)

// Client TTS WebSocket 客户端
type Client struct {
	cfg     config.TTSConfig
	conn    *websocket.Conn
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	voice   string // 当前声音

	// 回调
	OnAudio func(pcm []byte)
	OnEnd   func()
}

// NewClient 创建 TTS 客户端
func NewClient(cfg config.TTSConfig) *Client {
	return &Client{
		cfg:   cfg,
		voice: cfg.DefaultVoice,
	}
}

// Connect 连接到 TTS 服务
func (c *Client) Connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return nil
	}

	c.ctx, c.cancel = context.WithCancel(ctx)

	dialer := websocket.Dialer{
		HandshakeTimeout: time.Duration(c.cfg.ConnectTimeout) * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // 允许自签名证书
		},
	}

	conn, _, err := dialer.DialContext(c.ctx, c.cfg.URL, nil)
	if err != nil {
		return err
	}

	c.conn = conn
	slog.Info("TTS 已连接", "url", c.cfg.URL)

	// 启动读循环
	go c.readLoop()

	return nil
}

// SetVoice 切换声音
func (c *Client) SetVoice(voice string) error {
	c.voice = voice
	slog.Info("TTS 发送配置", "voice", voice)
	return c.sendJSON(map[string]string{
		"type":  "config",
		"voice": voice,
	})
}

// Synthesize 合成文本为语音，返回音频通过 OnAudio 回调
// TTS 服务端协议: {"type":"text","data":"...","speed":1.0}
func (c *Client) Synthesize(text string, speed float64) error {
	if speed <= 0 {
		speed = c.cfg.DefaultSpeed
	}
	slog.Info("TTS 发送合成请求", "text_len", len(text), "speed", speed, "text_preview", text[:min(len(text), 50)])
	return c.sendJSON(map[string]interface{}{
		"type":  "text",
		"data":  text,
		"speed": speed,
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Close 关闭连接
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cancel != nil {
		c.cancel()
	}

	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
		slog.Info("TTS 连接已关闭")
	}
}

func (c *Client) sendJSON(msg interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil
	}
	return c.conn.WriteJSON(msg)
}

// readLoop 持续读取 TTS 音频和控制消息
func (c *Client) readLoop() {
	defer func() {
		c.mu.Lock()
		if c.conn != nil {
			c.conn.Close()
			c.conn = nil
		}
		c.mu.Unlock()
		slog.Info("TTS 读循环退出")
	}()

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
		}

		c.mu.Lock()
		conn := c.conn
		c.mu.Unlock()

		if conn == nil {
			return
		}

		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				slog.Warn("TTS 读取错误", "error", err)
			}
			return
		}

		if msgType == websocket.BinaryMessage {
			// 音频数据
			if c.OnAudio != nil {
				c.OnAudio(msg)
			}
			continue
		}

		// JSON 控制消息
		var ttsMsg struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(msg, &ttsMsg); err != nil {
			slog.Warn("TTS 消息解析失败", "error", err)
			continue
		}

		switch ttsMsg.Type {
		case "end":
			slog.Debug("TTS 合成完成")
			if c.OnEnd != nil {
				c.OnEnd()
			}
		case "info":
			slog.Info("TTS 信息", "message", ttsMsg.Message)
		case "error":
			slog.Warn("TTS 错误", "message", ttsMsg.Message)
		}
	}
}
