package jev

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAsk(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer key" {
			t.Errorf("auth = %q", got)
		}
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != DefaultModel || req.State == nil {
			t.Errorf("request = %+v", req)
		}
		if _, ok := req.Questions["is_light"]; !ok {
			t.Error("missing question")
		}
		if got := req.Questions["is_light"].Type; got != "noul" {
			t.Errorf("question type = %q", got)
		}
		_, _ = w.Write([]byte(`{"model":"jev-1.14.0","answers":{"is_light":{"type":"noul","noul":0.91}},"usage":{"input_tokens":120,"output_tokens":10}}`))
	}))
	defer srv.Close()

	c, err := NewClient(Config{BaseURL: srv.URL, APIKey: "key"})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Ask(context.Background(), "a lamp", map[string]Question{
		"is_light": {Type: "noul", Instructions: "Is it a light?"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := resp.Answers["is_light"].Noul; got != 0.91 {
		t.Fatalf("noul = %v", got)
	}
	if resp.Usage.InputTokens != 120 || resp.Usage.OutputTokens != 10 {
		t.Fatalf("usage = %+v", resp.Usage)
	}
}

func TestNewClientRequiresAPIKey(t *testing.T) {
	if _, err := NewClient(Config{}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestAskRequiresQuestions(t *testing.T) {
	c, err := NewClient(Config{APIKey: "key"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Ask(context.Background(), nil, nil); err == nil {
		t.Fatal("expected an error")
	}
}

func TestAskHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad key", http.StatusUnauthorized)
	}))
	defer srv.Close()

	c, err := NewClient(Config{BaseURL: srv.URL, APIKey: "wrong"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Ask(context.Background(), "state", map[string]Question{
		"q": {Type: "noul", Instructions: "?"},
	})
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("err = %v", err)
	}
}
