package llm

import (
	"os"
	"strings"
)

const (
	// RouterPlusBaseURL is the OpenAI-compatible RouterPlus gateway base URL.
	RouterPlusBaseURL = "https://api.routerplus.com/v1"
	// RouterPlusKeyEnv is the only source of the RouterPlus API key (server-side only).
	RouterPlusKeyEnv = "ROUTERPLUS_API_KEY"
	// RouterPlusBillingURL is where the developer adds credit. The integration never pays.
	RouterPlusBillingURL = "https://app.routerplus.com/console/billing"
	// defaultRouterPlusMaxTokens is sent when max-tokens is not configured; RouterPlus requires
	// max_tokens on every request.
	defaultRouterPlusMaxTokens = 1024
)

// newRouterPlusClient points the OpenAI-compatible client at the RouterPlus gateway. The base URL
// and key are set here in code, not taken from ambient provider environment variables.
func newRouterPlusClient(cfg Config) *openAIClient {
	cfg.Provider = "routerplus"
	cfg.BaseURL = RouterPlusBaseURL
	cfg.APIKey = strings.TrimSpace(os.Getenv(RouterPlusKeyEnv))
	if cfg.MaxTokens <= 0 {
		cfg.MaxTokens = defaultRouterPlusMaxTokens
	}
	client := newOpenAIClient(cfg)
	client.routerPlus = true
	return client
}
