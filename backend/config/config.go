package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 完整配置结构
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	ASR      ASRConfig      `yaml:"asr"`
	TTS      TTSConfig      `yaml:"tts"`
	LLM      LLMConfig      `yaml:"llm"`
	Session  SessionConfig  `yaml:"session"`
	Logging  LoggingConfig  `yaml:"logging"`
	Frontend FrontendConfig `yaml:"frontend"`

	configDir string // 配置文件所在目录（内部使用）
}

type FrontendConfig struct {
	// 是否托管前端静态文件（生产模式）
	ServeStatic bool `yaml:"serve_static"`
	// 前端构建产物目录（相对于配置文件所在目录，或绝对路径）
	StaticDir string `yaml:"static_dir"`
}

type ServerConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	ReadTimeout  int    `yaml:"read_timeout"`
	WriteTimeout int    `yaml:"write_timeout"`
	PingInterval int    `yaml:"ping_interval"`
	UseTLS       bool   `yaml:"use_tls"`
	CertFile     string `yaml:"cert_file"`
	KeyFile      string `yaml:"key_file"`
}

type ReconnectConfig struct {
	MaxAttempts  int     `yaml:"max_attempts"`
	InitialDelay int     `yaml:"initial_delay"`
	MaxDelay     int     `yaml:"max_delay"`
	Multiplier   float64 `yaml:"multiplier"`
}

type ASRConfig struct {
	URL            string          `yaml:"url"`
	ConnectTimeout int             `yaml:"connect_timeout"`
	SampleRate     int             `yaml:"sample_rate"`
	UseTLS         bool            `yaml:"use_tls"`
	Reconnect      ReconnectConfig `yaml:"reconnect"`
}

type TTSVoice struct {
	Value string `yaml:"value"`
	Label string `yaml:"label"`
}

type TTSConfig struct {
	URL            string          `yaml:"url"`
	ConnectTimeout int             `yaml:"connect_timeout"`
	Voices         []TTSVoice      `yaml:"voices"`
	DefaultVoice   string          `yaml:"default_voice"`
	DefaultSpeed   float64         `yaml:"default_speed"`
	SampleRate     int             `yaml:"sample_rate"`
	UseTLS         bool            `yaml:"use_tls"`
	Reconnect      ReconnectConfig `yaml:"reconnect"`
}

type LLMRetryConfig struct {
	MaxAttempts int `yaml:"max_attempts"`
	Delay       int `yaml:"delay"`
}

type LLMConfig struct {
	BaseURL      string         `yaml:"base_url"`
	APIKey       string         `yaml:"api_key"`
	Model        string         `yaml:"model"`
	SystemPrompt string         `yaml:"system_prompt"`
	MaxTokens    int            `yaml:"max_tokens"`
	Temperature  float64        `yaml:"temperature"`
	Timeout      int            `yaml:"timeout"`
	UseTLS       bool           `yaml:"use_tls"`
	Retry        LLMRetryConfig `yaml:"retry"`
}

type SessionConfig struct {
	IdleTimeout     int `yaml:"idle_timeout"`
	MaxHistory      int `yaml:"max_history"`
	CleanupInterval int `yaml:"cleanup_interval"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// Load 从文件加载配置，并替换环境变量
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 替换 ${VAR} 环境变量
	content := expandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(content), &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 记录配置文件所在目录（用于解析相对路径）
	cfg.configDir = resolveConfigDir(path)

	// 设置默认值
	cfg.setDefaults()

	// 解析前端静态文件目录（相对于配置文件）
	cfg.resolveFrontendPaths()

	// 应用 TLS 协议升级
	cfg.applyTLS()

	return &cfg, nil
}

func (c *Config) setDefaults() {
	if c.Server.Host == "" {
		c.Server.Host = "0.0.0.0"
	}
	if c.Server.Port == 0 {
		c.Server.Port = 9766
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 60
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 60
	}
	if c.Server.PingInterval == 0 {
		c.Server.PingInterval = 30
	}
	if c.ASR.SampleRate == 0 {
		c.ASR.SampleRate = 16000
	}
	if c.ASR.ConnectTimeout == 0 {
		c.ASR.ConnectTimeout = 10
	}
	if c.TTS.DefaultVoice == "" {
		c.TTS.DefaultVoice = "female"
	}
	if c.TTS.DefaultSpeed == 0 {
		c.TTS.DefaultSpeed = 1.0
	}
	if c.TTS.SampleRate == 0 {
		c.TTS.SampleRate = 24000
	}
	if c.TTS.ConnectTimeout == 0 {
		c.TTS.ConnectTimeout = 10
	}
	if c.LLM.MaxTokens == 0 {
		c.LLM.MaxTokens = 512
	}
	if c.LLM.Temperature == 0 {
		c.LLM.Temperature = 0.7
	}
	if c.LLM.Timeout == 0 {
		c.LLM.Timeout = 30
	}
	if c.Session.IdleTimeout == 0 {
		c.Session.IdleTimeout = 1800
	}
	if c.Session.MaxHistory == 0 {
		c.Session.MaxHistory = 10
	}
	if c.Session.CleanupInterval == 0 {
		c.Session.CleanupInterval = 300
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "text"
	}
	if c.Frontend.StaticDir == "" {
		c.Frontend.StaticDir = "../frontend/dist"
	}
}

// resolveConfigDir 获取配置文件所在目录的绝对路径
func resolveConfigDir(configPath string) string {
	// 如果已经是绝对路径，直接取目录部分
	if filepath.IsAbs(configPath) {
		return filepath.Dir(configPath)
	}
	// 相对路径：拼接当前工作目录
	abs, err := filepath.Abs(configPath)
	if err != nil {
		return filepath.Dir(configPath) // fallback
	}
	return filepath.Dir(abs)
}

// resolveFrontendPaths 解析前端静态文件目录为绝对路径
func (c *Config) resolveFrontendPaths() {
	if c.Frontend.StaticDir != "" && !filepath.IsAbs(c.Frontend.StaticDir) {
		c.Frontend.StaticDir = filepath.Join(c.configDir, c.Frontend.StaticDir)
	}
}

// GetStaticDir 返回前端静态文件目录的绝对路径
func (c *FrontendConfig) GetStaticDir() string {
	return c.StaticDir
}

// applyTLS 根据 use_tls 配置自动升级 URL 协议
// ws:// → wss://, http:// → https://
func (c *Config) applyTLS() {
	if c.ASR.UseTLS {
		c.ASR.URL = upgradeWSScheme(c.ASR.URL)
	}
	if c.TTS.UseTLS {
		c.TTS.URL = upgradeWSScheme(c.TTS.URL)
	}
	if c.LLM.UseTLS {
		c.LLM.BaseURL = upgradeHTTPScheme(c.LLM.BaseURL)
	}
}

// upgradeWSScheme 将 ws:// 升级为 wss://，如果已经是 wss:// 则保持不变
func upgradeWSScheme(url string) string {
	if strings.HasPrefix(url, "ws://") {
		return "wss://" + url[5:]
	}
	return url
}

// upgradeHTTPScheme 将 http:// 升级为 https://，如果已经是 https:// 则保持不变
func upgradeHTTPScheme(url string) string {
	if strings.HasPrefix(url, "http://") {
		return "https://" + url[7:]
	}
	return url
}

// expandEnv 替换字符串中的 ${VAR} 环境变量
func expandEnv(s string) string {
	re := regexp.MustCompile(`\$\{([^}]+)\}`)
	return re.ReplaceAllStringFunc(s, func(match string) string {
		// 提取变量名（去掉 ${ 和 }）
		varName := match[2 : len(match)-1]
		if val, ok := os.LookupEnv(varName); ok {
			return val
		}
		// 保留原样（未找到环境变量时）
		return match
	})
}

// ValidateVoice 验证声音类型是否支持
func (c *TTSConfig) ValidateVoice(voice string) bool {
	for _, v := range c.Voices {
		if v.Value == voice {
			return true
		}
	}
	return false
}

// GetVoiceLabel 获取声音的显示名称
func (c *TTSConfig) GetVoiceLabel(voice string) string {
	for _, v := range c.Voices {
		if v.Value == voice {
			return v.Label
		}
	}
	return voice
}

// ListenAddr 返回服务器监听地址
func (c *ServerConfig) ListenAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// String 返回完整的配置信息（隐藏 API Key）
func (c *Config) String() string {
	key := c.LLM.APIKey
	if len(key) > 8 {
		key = key[:4] + "****" + key[len(key)-4:]
	}
	return fmt.Sprintf(
		"Server=%s ASR=%s TTS=%s LLM=%s(model=%s,key=%s)",
		c.Server.ListenAddr(), c.ASR.URL, c.TTS.URL, c.LLM.BaseURL, c.LLM.Model, key,
	)
}
