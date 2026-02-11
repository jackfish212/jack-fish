package openai

import (
	"encoding/json"
	"testing"
)

func TestIntegrationChat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	apiKey := APIKey()
	if apiKey == "" {
		t.Skip("JF_OPENAI_API_KEY not set, skipping integration test")
	}

	client := NewClient()

	resp, err := client.Chat(ChatRequest{
		Model: "glm-4.7",
		Messages: []ChatMessage{
			{Role: "user", Content: "你好"},
		},
		DoSample:    true,
		Temperature: 0.1,
		MaxTokens:   100,
		Thinking:    &ThinkingParam{Type: "disabled"},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}

	// 打印完整响应用于调试
	respJSON, _ := json.MarshalIndent(resp, "", "  ")
	t.Logf("Full Response:\n%s", string(respJSON))

	if resp == nil {
		t.Fatal("response is nil")
	}

	if len(resp.Choices) == 0 {
		t.Fatal("no choices in response")
	}

	content := resp.Choices[0].Message.Content
	t.Logf("Content: '%s'", content)

	// 简单验证：回答不为空
	if content == "" {
		t.Error("response content is empty")
	}
}
