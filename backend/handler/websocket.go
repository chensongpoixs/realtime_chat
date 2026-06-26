package handler

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"realtime_chat/config"
	"realtime_chat/pipeline"
	"realtime_chat/session"
	"realtime_chat/types"
)

// Handler WebSocket 连接处理器
type Handler struct {
	cfg     *config.Config
	mgr     *session.Manager
	upgrade websocket.Upgrader
}

// connSession 每个连接持有的资源
type connSession struct {
	sess     *session.Session
	pipeline *pipeline.Pipeline
	sendMu   sync.Mutex
}

// New 创建 Handler
func New(cfg *config.Config, mgr *session.Manager) *Handler {
	return &Handler{
		cfg: cfg,
		mgr: mgr,
		upgrade: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 开发阶段允许所有来源
			},
		},
	}
}

// Handle 处理 WebSocket 连接
func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrade.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("WebSocket 升级失败", "error", err, "remote", r.RemoteAddr)
		return
	}

	sessionID := uuid.New().String()
	sess := h.mgr.Create(sessionID)

	// 创建连接级资源
	cs := &connSession{
		sess: sess,
	}
	cs.pipeline = pipeline.New(h.cfg, sess, conn, &cs.sendMu)

	slog.Info("WebSocket 连接建立",
		"session_id", sessionID,
		"remote", r.RemoteAddr,
	)

	defer func() {
		cs.pipeline.Close()
		conn.Close()
		h.mgr.Remove(sessionID)
		slog.Info("WebSocket 连接关闭", "session_id", sessionID)
	}()

	// 发送连接成功状态
	conn.WriteJSON(types.ServerMessage{
		Type:    types.MsgTypeStatus,
		Message: "已连接到 realtime_chat 服务",
	})

	// 消息循环
	for {
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			slog.Info("WebSocket 读取错误", "session_id", sessionID, "error", err)
			break
		}

		if msgType == websocket.BinaryMessage {
			// 二进制 PCM 音频数据 → 转发给 ASR
			slog.Debug("收到音频数据", "session_id", sessionID, "bytes", len(msg))
			if err := cs.pipeline.HandleAudio(msg); err != nil {
				slog.Warn("处理音频失败", "session_id", sessionID, "error", err)
			}
			continue
		}

		// JSON 消息
		cm, err := parseClientMessage(msg)
		if err != nil {
			slog.Warn("消息解析失败", "session_id", sessionID, "error", err)
			conn.WriteJSON(types.ServerMessage{
				Type:    types.MsgTypeError,
				Message: "消息格式无效",
			})
			continue
		}

		h.dispatch(cs, cm)
	}
}

// parseClientMessage 解析客户端 JSON 消息
func parseClientMessage(data []byte) (*types.ClientMessage, error) {
	var cm types.ClientMessage
	if err := json.Unmarshal(data, &cm); err != nil {
		return nil, err
	}
	return &cm, nil
}

// dispatch 根据消息类型分派处理
func (h *Handler) dispatch(cs *connSession, cm *types.ClientMessage) {
	switch cm.Type {
	case types.MsgTypeConfig:
		h.handleConfig(cs, cm)
	case types.MsgTypeText:
		h.handleText(cs, cm)
	case types.MsgTypeAudio:
		h.handleAudio(cs, cm)
	case types.MsgTypeEnd:
		h.handleEnd(cs)
	case types.MsgTypePing:
		cs.sendMu.Lock()
		cs.pipeline.Conn().WriteJSON(types.ServerMessage{Type: types.MsgTypePong})
		cs.sendMu.Unlock()
	default:
		slog.Warn("未知消息类型", "session_id", cs.sess.ID, "type", cm.Type)
	}
}

// handleConfig 处理配置消息（声音切换、模式切换、语速设置）
func (h *Handler) handleConfig(cs *connSession, cm *types.ClientMessage) {
	if cm.Voice != "" {
		if !h.cfg.TTS.ValidateVoice(cm.Voice) {
			cs.sendMu.Lock()
			cs.pipeline.Conn().WriteJSON(types.ServerMessage{
				Type:    types.MsgTypeError,
				Message: "不支持的声音: " + cm.Voice,
			})
			cs.sendMu.Unlock()
			return
		}
		cs.sess.Voice = cm.Voice
		cs.pipeline.UpdateVoice(cm.Voice)
		cs.sendMu.Lock()
		cs.pipeline.Conn().WriteJSON(types.ServerMessage{
			Type:    types.MsgTypeStatus,
			Message: "已切换到: " + h.cfg.TTS.GetVoiceLabel(cm.Voice),
			Voice:   cm.Voice,
		})
		cs.sendMu.Unlock()
	}

	if cm.Mode != "" {
		switch cm.Mode {
		case "voice":
			cs.sess.VoiceMode = true
			cs.sendMu.Lock()
			cs.pipeline.Conn().WriteJSON(types.ServerMessage{
				Type:    types.MsgTypeStatus,
				Message: "已切换到语音模式",
				Mode:    "voice",
			})
			cs.sendMu.Unlock()
		case "text":
			cs.sess.VoiceMode = false
			cs.sendMu.Lock()
			cs.pipeline.Conn().WriteJSON(types.ServerMessage{
				Type:    types.MsgTypeStatus,
				Message: "已切换到文本模式",
				Mode:    "text",
			})
			cs.sendMu.Unlock()
		default:
			cs.sendMu.Lock()
			cs.pipeline.Conn().WriteJSON(types.ServerMessage{
				Type:    types.MsgTypeError,
				Message: "无效的模式: " + cm.Mode + " (支持 voice/text)",
			})
			cs.sendMu.Unlock()
		}
	}

	if cm.Speed > 0 {
		if cm.Speed < 0.5 || cm.Speed > 2.0 {
			cs.sendMu.Lock()
			cs.pipeline.Conn().WriteJSON(types.ServerMessage{
				Type:    types.MsgTypeError,
				Message: "语速范围 0.5~2.0",
			})
			cs.sendMu.Unlock()
			return
		}
		cs.sess.Speed = cm.Speed
		cs.sendMu.Lock()
		cs.pipeline.Conn().WriteJSON(types.ServerMessage{
			Type:    types.MsgTypeStatus,
			Message: "语速已设置",
		})
		cs.sendMu.Unlock()
	}
}

// handleText 处理文本输入
func (h *Handler) handleText(cs *connSession, cm *types.ClientMessage) {
	if cm.Text == "" {
		cs.sendMu.Lock()
		cs.pipeline.Conn().WriteJSON(types.ServerMessage{
			Type:    types.MsgTypeError,
			Message: "文本为空",
		})
		cs.sendMu.Unlock()
		return
	}
	slog.Info("收到文本输入",
		"session_id", cs.sess.ID,
		"text_len", len(cm.Text),
		"voice_mode", cs.sess.VoiceMode,
	)
	cs.pipeline.HandleText(cm.Text)
	slog.Info("文本输入处理已提交",
		"session_id", cs.sess.ID,
	)
}

// handleAudio 处理 base64 编码的 PCM 音频数据
func (h *Handler) handleAudio(cs *connSession, cm *types.ClientMessage) {
	if cm.Data == "" {
		return
	}
	pcm, err := base64.StdEncoding.DecodeString(cm.Data)
	if err != nil {
		slog.Warn("音频 base64 解码失败", "session_id", cs.sess.ID, "error", err)
		return
	}
	slog.Debug("收到音频数据", "session_id", cs.sess.ID, "base64_len", len(cm.Data), "pcm_bytes", len(pcm))
	if err := cs.pipeline.HandleAudio(pcm); err != nil {
		slog.Warn("处理音频失败", "session_id", cs.sess.ID, "error", err)
	}
}

// handleEnd 处理语音输入结束
func (h *Handler) handleEnd(cs *connSession) {
	slog.Info("收到语音结束信号", "session_id", cs.sess.ID)
	cs.pipeline.HandleEnd()
}
