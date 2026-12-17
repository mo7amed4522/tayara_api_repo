package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

const defaultOpenAIBaseURL = "https://api.openai.com/v1"

type openAIClient struct {
	cfg        Config
	http       *http.Client
	routerPlus bool
}

func newOpenAIClient(cfg Config) *openAIClient {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		cfg.BaseURL = defaultOpenAIBaseURL
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.Timeout <= 0 {
		cfg.Timeout = 20 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	return &openAIClient{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string        `json:"model"`
	Messages       []chatMessage `json:"messages"`
	MaxTokens      int           `json:"max_tokens,omitempty"`
	Temperature    float64       `json:"temperature"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
		TotalTokens      int     `json:"total_tokens"`
		Cost             float64 `json:"cost"`
	} `json:"usage"`
	Error *struct {
		Message  string `json:"message"`
		Metadata struct {
			ErrorType string `json:"error_type"`
		} `json:"metadata"`
	} `json:"error"`
}

func parseRetryAfter(raw string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || seconds <= 0 {
		return 0
	}
	if seconds > 60 {
		seconds = 60
	}
	return time.Duration(seconds) * time.Second
}

func (c *openAIClient) Complete(ctx context.Context, system string, user string) (string, Usage, error) {
	if strings.TrimSpace(c.cfg.APIKey) == "" {
		if c.routerPlus {
			return "", Usage{}, fmt.Errorf("%w: set %s", ErrNotConfigured, RouterPlusKeyEnv)
		}
		return "", Usage{}, ErrNotConfigured
	}

	maxTokens := c.cfg.MaxTokens
	if c.routerPlus && maxTokens <= 0 {
		maxTokens = defaultRouterPlusMaxTokens
	}
	body := chatRequest{
		Model:       c.cfg.Model,
		MaxTokens:   maxTokens,
		Temperature: c.cfg.Temperature,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		ResponseFormat: &struct {
			Type string `json:"type"`
		}{Type: "json_object"},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", Usage{}, err
	}

	return withRetry(ctx, c.cfg.MaxRetries, func() (string, Usage, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(payload))
		if err != nil {
			return "", Usage{}, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

		resp, err := c.http.Do(req)
		if err != nil {
			return "", Usage{}, err
		}
		defer resp.Body.Close()
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if readErr != nil {
			return "", Usage{}, readErr
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			msg := strings.TrimSpace(string(data))
			errorType := ""
			var parsed chatResponse
			if json.Unmarshal(data, &parsed) == nil && parsed.Error != nil {
				if parsed.Error.Message != "" {
					msg = parsed.Error.Message
				}
				errorType = parsed.Error.Metadata.ErrorType
			}
			if c.routerPlus {
				if errorType == "" {
					errorType = resp.Header.Get("x-tm-error-code")
				}
				if len(msg) > 300 {
					msg = msg[:300]
				}
				if errorType == "insufficient_quota" {
					msg = fmt.Sprintf("RouterPlus quota is insufficient: add at least $25 credit at %s, then retry (%s)", RouterPlusBillingURL, msg)
				}
				zap.L().Warn("llm call failed",
					zap.String("provider", c.cfg.Provider),
					zap.String("model", c.cfg.Model),
					zap.Int("status", resp.StatusCode),
					zap.String("error_type", errorType),
					zap.String("request_id", resp.Header.Get("x-request-id")),
				)
			} else if len(msg) > 500 {
				msg = msg[:500]
			}
			return "", Usage{}, &APIError{
				Provider:   c.cfg.Provider,
				StatusCode: resp.StatusCode,
				ErrorType:  errorType,
				RequestID:  resp.Header.Get("x-request-id"),
				RetryAfter: parseRetryAfter(resp.Header.Get("retry-after")),
				Message:    msg,
			}
		}

		var out chatResponse
		if err := json.Unmarshal(data, &out); err != nil {
			return "", Usage{}, err
		}
		if c.routerPlus {
			zap.L().Info("llm call",
				zap.String("provider", c.cfg.Provider),
				zap.String("model", c.cfg.Model),
				zap.String("request_id", resp.Header.Get("x-request-id")),
				zap.Float64("cost_usd", out.Usage.Cost),
				zap.Int("total_tokens", out.Usage.TotalTokens),
			)
		}
		if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
			return "", Usage{}, ErrEmptyResponse
		}
		return out.Choices[0].Message.Content, Usage{
			PromptTokens:     out.Usage.PromptTokens,
			CompletionTokens: out.Usage.CompletionTokens,
			TotalTokens:      out.Usage.TotalTokens,
			CostUSD:          out.Usage.Cost,
		}, nil
	})
}
