package types

// ─── 前端 ↔ Go 后端 WebSocket 协议消息类型 ───

// 前端 → 后端
const (
	MsgTypeConfig = "config"
	MsgTypeText   = "text"
	MsgTypeAudio  = "audio"
	MsgTypeEnd    = "end"
	MsgTypePing   = "ping"
)

// 后端 → 前端
const (
	MsgTypeStatus            = "status"
	MsgTypeError             = "error"
	MsgTypeASRResult         = "asr_result"
	MsgTypeLLMText           = "llm_text"
	MsgTypeLLMDelta          = "llm_delta"
	MsgTypeLLMReasoningDelta = "llm_reasoning_delta"
	MsgTypeTTSEnd            = "tts_end"
	MsgTypePong              = "pong"
)

// ClientMessage 前端发来的 JSON 消息
type ClientMessage struct {
	Type  string  `json:"type"`
	Voice string  `json:"voice,omitempty"`
	Mode  string  `json:"mode,omitempty"` // "voice" | "text"
	Text  string  `json:"text,omitempty"`
	Data  string  `json:"data,omitempty"` // base64 音频数据
	Speed float64 `json:"speed,omitempty"`
}

// ServerMessage 后端发回的 JSON 消息
type ServerMessage struct {
	Type    string `json:"type"`
	Text    string `json:"text,omitempty"`
	Data    string `json:"data,omitempty"`
	Partial bool   `json:"partial,omitempty"`
	Message string `json:"message,omitempty"`
	Voice   string `json:"voice,omitempty"`
	Mode    string `json:"mode,omitempty"`
}

// LLMMessage 对话历史中的一条消息
type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// LLMChatRequest OpenAI-compatible chat completions 请求
type LLMChatRequest struct {
	Model       string       `json:"model"`
	Messages    []LLMMessage `json:"messages"`
	MaxTokens   int          `json:"max_tokens,omitempty"`
	Temperature float64      `json:"temperature,omitempty"`
	Stream      bool         `json:"stream"`
}

// LLMChatResponse 非流式响应
type LLMChatResponse struct {
	Choices []struct {
		Message LLMMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// LLMStreamChunk 流式响应增量
type LLMStreamChunk struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}

// ASRMessage ASR 服务返回的转写结果
type ASRMessage struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
	Partial bool   `json:"partial"`
	Message string `json:"message"`
}

// TTSMessage TTS 服务返回的控制消息
type TTSMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
