package llm

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"realtime_chat/config"
	"realtime_chat/types"
)

// Client LLM HTTP 客户端 (OpenAI-compatible API)
type Client struct {
	cfg        config.LLMConfig
	httpClient *http.Client
}

// NewClient 创建 LLM 客户端
func NewClient(cfg config.LLMConfig) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true, // 允许自签名证书
				},
			},
		},
	}
}

// DeltaChunk LLM 流式增量片段，区分普通内容和思考过程
type DeltaChunk struct {
	Text        string // 文本内容
	IsReasoning bool   // 是否为思考过程（reasoning_content）
}

// ChatStream 流式对话，返回增量文本 channel 和错误 channel
func (c *Client) ChatStream(ctx context.Context, history []Message) (<-chan DeltaChunk, <-chan error) {
	deltaCh := make(chan DeltaChunk, 10)
	errCh := make(chan error, 1)

	go func() {
		defer close(deltaCh)
		defer close(errCh)

		if err := c.doChatStream(ctx, history, deltaCh); err != nil {
			select {
			case errCh <- err:
			default:
			}
		}
	}()

	return deltaCh, errCh
}

func (c *Client) doChatStream(ctx context.Context, history []Message, deltaCh chan<- DeltaChunk) error {
	req := types.LLMChatRequest{
		Model:       c.cfg.Model,
		Messages:    c.buildMessages(history),
		MaxTokens:   c.cfg.MaxTokens,
		Temperature: c.cfg.Temperature,
		Stream:      true,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	url := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}

	// 打印完整请求体（截断过长的 content）
	reqBodyPreview := formatLLMRequest(req)
	slog.Info("LLM 请求发起",
		"url", url,
		"model", c.cfg.Model,
		"messages", len(req.Messages),
		"timeout", c.cfg.Timeout,
		"request_body", reqBodyPreview,
	)

	startTime := time.Now()
	resp, err := c.httpClient.Do(httpReq)
	connectDuration := time.Since(startTime)
	if err != nil {
		slog.Error("LLM HTTP 请求失败",
			"url", url,
			"duration_ms", connectDuration.Milliseconds(),
			"error", err,
		)
		return fmt.Errorf("LLM 请求失败: %w", err)
	}
	defer resp.Body.Close()

	slog.Info("LLM HTTP 响应",
		"status", resp.StatusCode,
		"duration_ms", connectDuration.Milliseconds(),
		"content_type", resp.Header.Get("Content-Type"),
		"transfer_encoding", resp.Header.Get("Transfer-Encoding"),
	)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		slog.Error("LLM 返回错误",
			"status", resp.StatusCode,
			"body", string(body[:min(len(body), 500)]),
		)
		return fmt.Errorf("LLM 返回错误 HTTP %d: %s", resp.StatusCode, string(body))
	}

	streamStart := time.Now()
	err = c.parseSSEStream(ctx, resp.Body, deltaCh)
	streamDuration := time.Since(streamStart)
	slog.Info("LLM 流式响应结束",
		"stream_duration_ms", streamDuration.Milliseconds(),
		"total_duration_ms", time.Since(startTime).Milliseconds(),
		"error", err,
	)
	return err
}

// parseSSEStream 解析 Server-Sent Events 流
// 格式: data: {"choices":[{"delta":{"content":"..."}}]}
// 思考型模型还会返回: data: {"choices":[{"delta":{"reasoning_content":"..."}}]}
func (c *Client) parseSSEStream(ctx context.Context, reader io.Reader, deltaCh chan<- DeltaChunk) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 4096), 1024*1024) // 1MB max token

	chunkCount := 0
	totalChars := 0
	reasoningCount := 0
	reasoningChars := 0
	firstToken := true
	var firstTokenTime time.Time
	rawLineCount := 0

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := scanner.Text()
		rawLineCount++

		// 打印前 10 行原始 SSE 数据，方便排查格式问题
		if rawLineCount <= 10 {
			slog.Info("LLM SSE 原始行", "line_no", rawLineCount, "data", line)
		}

		// SSE 数据行以 "data: " 开头
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")

		// [DONE] 表示流结束
		if data == "[DONE]" {
			slog.Info("LLM SSE 流完成",
				"chunks", chunkCount,
				"total_chars", totalChars,
				"reasoning_chunks", reasoningCount,
				"reasoning_chars", reasoningChars,
			)
			return nil
		}

		var chunk types.LLMStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			slog.Warn("LLM SSE 解析失败",
				"error", err,
				"data", data[:min(len(data), 300)],
			)
			continue
		}

		if len(chunk.Choices) == 0 {
			slog.Warn("LLM chunk 无 choices",
				"raw_line_no", rawLineCount,
				"data", data[:min(len(data), 200)],
			)
			continue
		}

		delta := chunk.Choices[0].Delta

		// 优先处理 reasoning_content（思考过程）
		if delta.ReasoningContent != "" {
			reasoningCount++
			reasoningChars += len(delta.ReasoningContent)

			if firstToken {
				firstToken = false
				firstTokenTime = time.Now()
				slog.Info("LLM 收到首 token（思考）", "chars", len(delta.ReasoningContent))
			}

			deltaCh <- DeltaChunk{Text: delta.ReasoningContent, IsReasoning: true}
			continue
		}

		// 普通 content
		if delta.Content != "" {
			chunkCount++
			totalChars += len(delta.Content)

			if firstToken {
				firstToken = false
				firstTokenTime = time.Now()
				slog.Info("LLM 收到首 token", "chars", len(delta.Content))
			}

			deltaCh <- DeltaChunk{Text: delta.Content, IsReasoning: false}
		}
	}

	if !firstToken {
		slog.Info("LLM SSE 流结束（连接关闭）",
			"chunks", chunkCount,
			"total_chars", totalChars,
			"reasoning_chunks", reasoningCount,
			"reasoning_chars", reasoningChars,
			"first_token_to_end_ms", time.Since(firstTokenTime).Milliseconds(),
		)
	}

	return scanner.Err()
}

// buildMessages 构建请求的 messages 数组（含 system prompt）
func (c *Client) buildMessages(history []Message) []types.LLMMessage {
	messages := []types.LLMMessage{
		{Role: "system", Content: c.cfg.SystemPrompt},
	}
	for _, h := range history {
		messages = append(messages, types.LLMMessage{
			Role:    h.Role,
			Content: h.Content,
		})
	}
	return messages
}

// Message 导出的消息类型
type Message struct {
	Role    string
	Content string
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// formatLLMRequest 格式化 LLM 请求体用于日志输出
// content 字段截断到 200 字符，避免日志爆炸
func formatLLMRequest(req types.LLMChatRequest) string {
	type msgPreview struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	previews := make([]msgPreview, len(req.Messages))
	for i, m := range req.Messages {
		content := m.Content
		if len(content) > 200 {
			content = content[:200] + "...(truncated)"
		}
		previews[i] = msgPreview{Role: m.Role, Content: content}
	}
	b, _ := json.Marshal(previews)
	return string(b)
}
