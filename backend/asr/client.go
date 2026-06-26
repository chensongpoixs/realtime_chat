package asr

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"realtime_chat/config"
	"realtime_chat/types"
)

// Client ASR WebSocket 客户端
type Client struct {
	cfg      config.ASRConfig
	conn     *websocket.Conn
	mu       sync.Mutex
	ctx      context.Context
	cancel   context.CancelFunc
	OnResult func(text string, isFinal bool)
}

// NewClient 创建 ASR 客户端
func NewClient(cfg config.ASRConfig) *Client {
	return &Client{cfg: cfg}
}

// Connect 连接到 ASR 服务
func (c *Client) Connect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return nil // 已连接
	}

	c.ctx, c.cancel = context.WithCancel(ctx)

	dialer := websocket.Dialer{
		HandshakeTimeout: time.Duration(c.cfg.ConnectTimeout) * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // 允许自签名证书
		},
	}

	conn, _, err := dialer.DialContext(c.ctx, c.cfg.URL, http.Header{})
	if err != nil {
		return err
	}

	c.conn = conn
	slog.Info("ASR 已连接", "url", c.cfg.URL)

	// 启动读循环
	go c.readLoop()

	return nil
}

// SendAudio 发送 PCM 音频数据
func (c *Client) SendAudio(pcm []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil // 未连接时静默丢弃
	}

	return c.conn.WriteMessage(websocket.BinaryMessage, pcm)
}

// SendEnd 发送结束信号
func (c *Client) SendEnd() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil
	}

	return c.conn.WriteJSON(types.ServerMessage{
		Type: "end",
	})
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
		slog.Info("ASR 连接已关闭")
	}
}

// readLoop 持续读取 ASR 转写结果
func (c *Client) readLoop() {
	defer func() {
		c.mu.Lock()
		if c.conn != nil {
			c.conn.Close()
			c.conn = nil
		}
		c.mu.Unlock()
		slog.Info("ASR 读循环退出")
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

		_, msg, err := conn.ReadMessage()
		if err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				slog.Warn("ASR 读取错误", "error", err)
			}
			return
		}

		var result types.ASRMessage
		if err := json.Unmarshal(msg, &result); err != nil {
			slog.Warn("ASR 消息解析失败", "error", err)
			continue
		}

		slog.Debug("ASR 收到转写", "text", result.Text, "partial", result.Partial)

		if result.Type == "transcription" && c.OnResult != nil {
			c.OnResult(result.Text, !result.Partial)
		}
	}
}
