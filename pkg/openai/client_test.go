package openai

import (
	"os"
	"testing"
)

func TestBaseURL(t *testing.T) {
	// 保存原始值
	orig := os.Getenv("JF_OPENAI_BASE_URL")
	defer func() {
		if orig == "" {
			os.Unsetenv("JF_OPENAI_BASE_URL")
		} else {
			os.Setenv("JF_OPENAI_BASE_URL", orig)
		}
	}()

	os.Unsetenv("JF_OPENAI_BASE_URL")
	if got := BaseURL(); got != "https://api.openai.com/v1" {
		t.Errorf("BaseURL() = %q, want %q", got, "https://api.openai.com/v1")
	}

	os.Setenv("JF_OPENAI_BASE_URL", "https://custom.example.com/v1")
	if got := BaseURL(); got != "https://custom.example.com/v1" {
		t.Errorf("BaseURL() = %q, want %q", got, "https://custom.example.com/v1")
	}
}

func TestAPIKey(t *testing.T) {
	// 保存原始值
	orig := os.Getenv("JF_OPENAI_API_KEY")
	defer func() {
		if orig == "" {
			os.Unsetenv("JF_OPENAI_API_KEY")
		} else {
			os.Setenv("JF_OPENAI_API_KEY", orig)
		}
	}()

	os.Unsetenv("JF_OPENAI_API_KEY")
	if got := APIKey(); got != "" {
		t.Errorf("APIKey() = %q, want empty", got)
	}

	os.Setenv("JF_OPENAI_API_KEY", "sk-test-key")
	if got := APIKey(); got != "sk-test-key" {
		t.Errorf("APIKey() = %q, want %q", got, "sk-test-key")
	}
}

func TestNewClient(t *testing.T) {
	os.Setenv("JF_OPENAI_BASE_URL", "https://test.example.com/v1")
	os.Setenv("JF_OPENAI_API_KEY", "sk-test")

	c := NewClient()
	if c == nil {
		t.Fatal("NewClient() = nil")
	}
	if c.baseURL != "https://test.example.com/v1" {
		t.Errorf("baseURL = %q, want %q", c.baseURL, "https://test.example.com/v1")
	}
	if c.apiKey != "sk-test" {
		t.Errorf("apiKey = %q, want %q", c.apiKey, "sk-test")
	}
	if c.http == nil {
		t.Error("http client is nil")
	}
}
