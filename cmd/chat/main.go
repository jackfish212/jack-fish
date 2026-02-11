package main

import (
	"fmt"
	"os"
	"strings"

	"jack-fish/pkg/openai"
)

const (
	defaultModel     = "glm-4.7"
	defaultTemp      = 0.7
	defaultMaxTokens = 1024
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: chat <message>\n")
		os.Exit(1)
	}

	message := strings.Join(os.Args[1:], " ")

	client := openai.NewClient()
	resp, err := client.Chat(openai.ChatRequest{
		Model:       defaultModel,
		Messages:    []openai.ChatMessage{{Role: "user", Content: message}},
		DoSample:    true,
		Temperature: defaultTemp,
		MaxTokens:   defaultMaxTokens,
		Thinking:    &openai.ThinkingParam{Type: "disabled"},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
	} else {
		fmt.Println("No response")
	}
}
