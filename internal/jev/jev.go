// Package jev is a small typed client for TypeSafe's System One decision
// model. Jev answers typed questions about a state; it cannot generate prose,
// and every answer is constrained by the caller's question schema.
package jev

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.typesafe.ai/v1/systemone"
	DefaultModel   = "jev-1.14.0"
)

// Question is one typed question. Criteria is a map of choice name to
// description for a "choice" question, or an ordered []string of levels for a
// "score" question. Noul questions need no criteria.
type Question struct {
	Type         string `json:"type"`
	Instructions string `json:"instructions"`
	Criteria     any    `json:"criteria,omitempty"`
}

type Request struct {
	Model     string              `json:"model"`
	State     any                 `json:"state"`
	Questions map[string]Question `json:"questions"`
}

type Answer struct {
	Type          string             `json:"type"`
	Noul          float64            `json:"noul"`
	Choice        string             `json:"choice"`
	Confidence    float64            `json:"confidence"`
	Score         float64            `json:"score"`
	Legend        map[string]string  `json:"legend"`
	Probabilities map[string]float64 `json:"probabilities"`
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type Response struct {
	Model   string            `json:"model"`
	Answers map[string]Answer `json:"answers"`
	Usage   Usage             `json:"usage"`
}

type Config struct {
	BaseURL    string
	APIKey     string
	Model      string
	Timeout    time.Duration
	HTTPClient *http.Client
}

type Client struct {
	cfg  Config
	http *http.Client
}

func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("jev: API key is required")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: cfg.Timeout}
	}
	return &Client{cfg: cfg, http: hc}, nil
}

// Ask sends one typed decision request to Jev and returns its answers.
func (c *Client) Ask(ctx context.Context, state any, questions map[string]Question) (Response, error) {
	if len(questions) == 0 {
		return Response{}, errors.New("jev: questions are required")
	}
	body, err := json.Marshal(Request{Model: c.cfg.Model, State: state, Questions: questions})
	if err != nil {
		return Response{}, err
	}

	var last error
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL, bytes.NewReader(body))
		if err != nil {
			return Response{}, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

		resp, err := c.http.Do(req)
		if err != nil {
			last = err
			if !sleep(ctx, attempt) {
				return Response{}, ctx.Err()
			}
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		if readErr != nil {
			return Response{}, readErr
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var out Response
			if err := json.Unmarshal(data, &out); err != nil {
				return Response{}, fmt.Errorf("jev: decode response: %w", err)
			}
			return out, nil
		}

		last = fmt.Errorf("jev: http %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
		if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && attempt < 2 {
			if !sleep(ctx, attempt) {
				return Response{}, ctx.Err()
			}
			continue
		}
		return Response{}, last
	}
	return Response{}, last
}

func sleep(ctx context.Context, attempt int) bool {
	d := time.Duration(200*(1<<attempt)) * time.Millisecond
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
