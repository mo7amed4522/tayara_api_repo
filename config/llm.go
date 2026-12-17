package config

// LLM provider settings for the recommendation engine. The key is read from config/env only and
// must never be committed or logged. Provider names map to utils/llm implementations
// (routerplus | openai | azure-openai | openrouter | groq | together | ollama | custom).
// For routerplus the base URL is fixed to https://api.routerplus.com/v1 and the key comes from the
// ROUTERPLUS_API_KEY environment variable.
type LLM struct {
	Provider       string  `mapstructure:"provider" json:"provider" yaml:"provider"`
	Model          string  `mapstructure:"model" json:"model" yaml:"model"`
	APIKey         string  `mapstructure:"api-key" json:"api-key" yaml:"api-key"`
	BaseURL        string  `mapstructure:"base-url" json:"base-url" yaml:"base-url"`
	TimeoutSeconds int     `mapstructure:"timeout-seconds" json:"timeout-seconds" yaml:"timeout-seconds"`
	MaxRetries     int     `mapstructure:"max-retries" json:"max-retries" yaml:"max-retries"`
	MaxTokens      int     `mapstructure:"max-tokens" json:"max-tokens" yaml:"max-tokens"`
	Temperature    float64 `mapstructure:"temperature" json:"temperature" yaml:"temperature"`
}
