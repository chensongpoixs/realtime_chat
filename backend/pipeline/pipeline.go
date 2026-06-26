package pipeline

import (
	"context"
	"encoding/base64"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"realtime_chat/asr"
	"realtime_chat/config"
	"realtime_chat/llm"
	"realtime_chat/session"
	"realtime_chat/tts"
	"realtime_chat/types"
)

// Pipeline ASR→LLM→TTS 编排器
type Pipeline struct {
	cfg     *config.Config
	session *session.Session

	// 下游客户端（按需创建）
	asrClient *asr.Client
	ttsClient *tts.Client
	llmClient *llm.Client

	// 前端连接
	frontConn *websocket.Conn
	sendMu    *sync.Mutex

	// TTS 串行化
	ttsCh   chan ttsTask
	ttsDone chan struct{}

	// 状态
	busy int32 // atomic: 是否正在处理请求
}

type ttsTask struct {
	text  string
	speed float64
}

// New 创建 Pipeline
func New(cfg *config.Config, sess *session.Session, conn *websocket.Conn, sendMu *sync.Mutex) *Pipeline {
	p := &Pipeline{
		cfg:       cfg,
		session:   sess,
		llmClient: llm.NewClient(cfg.LLM),
		frontConn: conn,
		sendMu:    sendMu,
		ttsCh:     make(chan ttsTask, 10),
		ttsDone:   make(chan struct{}),
	}

	// 启动 TTS 串行处理 goroutine
	go p.ttsWorker()

	return p
}

// HandleAudio 处理音频数据 — 转发给 ASR 服务
func (p *Pipeline) HandleAudio(pcm []byte) error {
	// 按需创建 ASR 连接
	if p.asrClient == nil {
		client := asr.NewClient(p.cfg.ASR)
		client.OnResult = func(text string, isFinal bool) {
			if isFinal && text != "" {
				p.processInput(text)
			}
			// 推送实时 ASR 结果到前端
			p.sendJSON(types.ServerMessage{
				Type:    types.MsgTypeASRResult,
				Text:    text,
				Partial: !isFinal,
			})
		}

		if err := client.Connect(context.Background()); err != nil {
			slog.Error("ASR 连接失败", "error", err)
			p.sendJSON(types.ServerMessage{
				Type:    types.MsgTypeError,
				Message: "ASR 服务连接失败，请使用文本输入",
			})
			return err
		}
		p.asrClient = client
	}

	return p.asrClient.SendAudio(pcm)
}

// HandleEnd 处理语音输入结束
func (p *Pipeline) HandleEnd() {
	if p.asrClient != nil {
		p.asrClient.SendEnd()
	}
}

// HandleText 处理文本输入
func (p *Pipeline) HandleText(text string) {
	p.processInput(text)
}

// processInput 处理输入文本（来自 ASR 或直接文本输入）
func (p *Pipeline) processInput(text string) {
	// 防止并发处理
	if !atomic.CompareAndSwapInt32(&p.busy, 0, 1) {
		slog.Warn("Pipeline 正忙，忽略新输入", "session_id", p.session.ID)
		return
	}
	defer atomic.StoreInt32(&p.busy, 0)

	startTime := time.Now()
	slog.Info("Pipeline 处理输入",
		"session_id", p.session.ID,
		"text", text,
		"voice_mode", p.session.VoiceMode,
		"history_rounds", len(p.session.ChatHistory)/2,
	)

	// 1. 追加用户消息到对话历史
	p.session.ChatHistory = append(p.session.ChatHistory, llm.Message{
		Role:    "user",
		Content: text,
	})
	slog.Info("Pipeline 步骤1: 历史追加完成",
		"session_id", p.session.ID,
		"total_messages", len(p.session.ChatHistory),
	)

	// 2. 裁剪对话历史
	beforeTrim := len(p.session.ChatHistory)
	p.trimHistory()
	if len(p.session.ChatHistory) < beforeTrim {
		slog.Info("Pipeline 步骤2: 历史裁剪完成",
			"session_id", p.session.ID,
			"before", beforeTrim,
			"after", len(p.session.ChatHistory),
		)
	}

	// 3. 调用 LLM 流式接口
	llmStart := time.Now()
	slog.Info("Pipeline 步骤3: 开始调用 LLM",
		"session_id", p.session.ID,
		"messages", len(p.session.ChatHistory),
	)
	ctx := context.Background()
	deltaCh, errCh := p.llmClient.ChatStream(ctx, p.session.ChatHistory)

	// 4. 收集完整回复 + 推送增量到前端
	var fullResponse string
	var reasoningText string
	chunkCount := 0
	reasoningCount := 0
	firstDelta := true
	for dc := range deltaCh {
		if firstDelta {
			firstDelta = false
			slog.Info("Pipeline 步骤4: 收到 LLM 首个增量",
				"session_id", p.session.ID,
				"llm_latency_ms", time.Since(llmStart).Milliseconds(),
				"is_reasoning", dc.IsReasoning,
			)
		}

		if dc.IsReasoning {
			reasoningCount++
			reasoningText += dc.Text
			// 推送思考过程到前端（独立消息类型，前端可折叠显示）
			p.sendJSON(types.ServerMessage{
				Type: types.MsgTypeLLMReasoningDelta,
				Text: dc.Text,
			})
		} else {
			chunkCount++
			fullResponse += dc.Text
			p.sendJSON(types.ServerMessage{
				Type: types.MsgTypeLLMDelta,
				Text: dc.Text,
			})
		}
	}

	llmDuration := time.Since(llmStart)
	slog.Info("Pipeline 步骤4: LLM 流式接收完成",
		"session_id", p.session.ID,
		"chunks", chunkCount,
		"response_chars", len(fullResponse),
		"reasoning_chunks", reasoningCount,
		"reasoning_chars", len(reasoningText),
		"llm_duration_ms", llmDuration.Milliseconds(),
	)

	// 检查错误
	select {
	case err := <-errCh:
		if err != nil {
			slog.Error("LLM 调用失败",
				"session_id", p.session.ID,
				"error", err,
				"partial_response", fullResponse[:min(len(fullResponse), 200)],
			)
			p.sendJSON(types.ServerMessage{
				Type:    types.MsgTypeError,
				Message: "大模型服务暂时不可用，请稍后重试",
			})
			return
		}
	default:
	}

	if fullResponse == "" {
		slog.Warn("LLM 返回空响应",
			"session_id", p.session.ID,
			"reasoning_chars", len(reasoningText),
		)
		p.sendJSON(types.ServerMessage{
			Type:    types.MsgTypeError,
			Message: "大模型返回为空，请重试",
		})
		return
	}

	// 5. 追加助手回复到对话历史（只保存 content，不保存 reasoning）
	p.session.ChatHistory = append(p.session.ChatHistory, llm.Message{
		Role:    "assistant",
		Content: fullResponse,
	})
	slog.Info("Pipeline 步骤5: 助手回复已追加到历史",
		"session_id", p.session.ID,
		"total_messages", len(p.session.ChatHistory),
	)

	// 6. 推送完整 LLM 回复到前端
	p.sendJSON(types.ServerMessage{
		Type: types.MsgTypeLLMText,
		Text: fullResponse,
	})
	slog.Info("Pipeline 步骤6: 完整回复已推送到前端",
		"session_id", p.session.ID,
		"text_len", len(fullResponse),
	)

	// 7. 如果语音模式，调用 TTS
	if p.session.VoiceMode {
		slog.Info("Pipeline 步骤7: 提交 TTS 合成",
			"session_id", p.session.ID,
			"text_len", len(fullResponse),
		)
		p.synthesizeTTS(fullResponse)
	}

	slog.Info("Pipeline 处理完成",
		"session_id", p.session.ID,
		"total_duration_ms", time.Since(startTime).Milliseconds(),
		"response_chars", len(fullResponse),
	)
}

// synthesizeTTS 将文本提交到 TTS 串行队列
func (p *Pipeline) synthesizeTTS(text string) {
	// 按需创建 TTS 连接
	if p.ttsClient == nil {
		client := tts.NewClient(p.cfg.TTS)
		client.OnAudio = func(pcm []byte) {
			encoded := base64.StdEncoding.EncodeToString(pcm)
			p.sendJSON(types.ServerMessage{
				Type: "audio_tts",
				Data: encoded,
			})
		}
		client.OnEnd = func() {
			p.sendJSON(types.ServerMessage{Type: types.MsgTypeTTSEnd})
		}

		if err := client.Connect(context.Background()); err != nil {
			slog.Error("TTS 连接失败", "error", err)
			p.sendJSON(types.ServerMessage{
				Type:    types.MsgTypeError,
				Message: "TTS 服务不可用，仅显示文本回复",
			})
			return
		}

		// 设置初始声音
		client.SetVoice(p.session.Voice)
		p.ttsClient = client
	}

	// 提交到串行队列
	select {
	case p.ttsCh <- ttsTask{text: text, speed: p.session.Speed}:
	default:
		slog.Warn("TTS 队列已满，丢弃请求", "session_id", p.session.ID)
	}
}

// ttsWorker TTS 串行处理 goroutine
func (p *Pipeline) ttsWorker() {
	for {
		select {
		case task := <-p.ttsCh:
			p.doTTS(task.text, task.speed)
		case <-p.ttsDone:
			return
		}
	}
}

func (p *Pipeline) doTTS(text string, speed float64) {
	if p.ttsClient == nil {
		return
	}
	slog.Info("TTS 开始合成", "session_id", p.session.ID, "text_len", len(text), "speed", speed)
	ttsStart := time.Now()
	if err := p.ttsClient.Synthesize(text, speed); err != nil {
		slog.Error("TTS 合成失败", "session_id", p.session.ID, "error", err)
		return
	}
	slog.Info("TTS 合成请求已发送",
		"session_id", p.session.ID,
		"duration_ms", time.Since(ttsStart).Milliseconds(),
	)
}

// UpdateVoice 更新 TTS 声音
func (p *Pipeline) UpdateVoice(voice string) {
	p.session.Voice = voice
	if p.ttsClient != nil {
		p.ttsClient.SetVoice(voice)
	}
}

// Conn 返回前端 WebSocket 连接（供 handler 直接使用）
func (p *Pipeline) Conn() *websocket.Conn {
	return p.frontConn
}

// Close 清理资源
func (p *Pipeline) Close() {
	close(p.ttsDone)
	if p.asrClient != nil {
		p.asrClient.Close()
	}
	if p.ttsClient != nil {
		p.ttsClient.Close()
	}
}

// trimHistory 裁剪对话历史到 MaxHistory 轮
func (p *Pipeline) trimHistory() {
	max := p.cfg.Session.MaxHistory
	if max <= 0 {
		max = 10
	}
	// 保留最近 max*2 条消息（一轮 = user + assistant）
	if len(p.session.ChatHistory) > max*2 {
		p.session.ChatHistory = p.session.ChatHistory[len(p.session.ChatHistory)-max*2:]
	}
}

// sendJSON 线程安全发送 JSON 消息到前端
func (p *Pipeline) sendJSON(msg types.ServerMessage) {
	if p.sendMu != nil {
		p.sendMu.Lock()
		defer p.sendMu.Unlock()
	}
	if err := p.frontConn.WriteJSON(msg); err != nil {
		slog.Warn("发送消息失败", "session_id", p.session.ID, "error", err)
	}
}

// sendBinary 线程安全发送二进制消息到前端
func (p *Pipeline) sendBinary(data []byte) {
	if p.sendMu != nil {
		p.sendMu.Lock()
		defer p.sendMu.Unlock()
	}
	if err := p.frontConn.WriteMessage(websocket.BinaryMessage, data); err != nil {
		slog.Warn("发送音频失败", "session_id", p.session.ID, "error", err)
	}
}
