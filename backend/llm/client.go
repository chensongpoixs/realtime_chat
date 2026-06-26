package llm

import (
	"bufio"
	"bytes"
	"context"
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
		},
	}
}

// ChatStream 流式对话，返回增量文本 channel 和错误 channel
func (c *Client) ChatStream(ctx context.Context, history []Message) (<-chan string, <-chan error) {
	deltaCh := make(chan string, 10)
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

func (c *Client) doChatStream(ctx context.Context, history []Message, deltaCh chan<- string) error {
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

	slog.Debug("LLM 请求", "url", url, "model", c.cfg.Model, "messages", len(req.Messages))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("LLM 请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("LLM 返回错误 HTTP %d: %s", resp.StatusCode, string(body))
	}

	return c.parseSSEStream(ctx, resp.Body, deltaCh)
}

// parseSSEStream 解析 Server-Sent Events 流
// 格式: data: {"choices":[{"delta":{"content":"..."}}]}
func (c *Client) parseSSEStream(ctx context.Context, reader io.Reader, deltaCh chan<- string) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 4096), 1024*1024) // 1MB max token

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := scanner.Text()

		// SSE 数据行以 "data: " 开头
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")

		// [DONE] 表示流结束
		if data == "[DONE]" {
			return nil
		}

		var chunk types.LLMStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			slog.Warn("LLM SSE 解析失败", "error", err, "data", data[:min(len(data), 100)])
			continue
		}

		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			deltaCh <- chunk.Choices[0].Delta.Content
		}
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
