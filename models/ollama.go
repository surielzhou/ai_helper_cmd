package models

import (
	"bytes"
	"encoding/json"
	"net/http"

	"ai_helper_cmd/internal/types"
)

// OllamaHelper Ollama模型助手
type OllamaHelper struct {
	config types.Config
}

// NewOllamaHelper 创建Ollama助手实例
func NewOllamaHelper(config types.Config) (AIHelper, error) {
	if config.BaseURL == "" {
		config.BaseURL = "http://localhost:11434"
	}
	if config.Model == "" {
		config.Model = "llama3"
	}
	return &OllamaHelper{config: config}, nil
}

// AIHelper AI助手接口
type AIHelper interface {
	// Generate 生成文本
	Generate(prompt string) (string, error)
	// Chat 对话交互
	Chat(messages []types.Message) (string, error)
}

// ollamaRequest Ollama请求结构（OpenAI兼容）
type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []types.Message `json:"messages"`
}

// ollamaResponse Ollama响应结构（OpenAI兼容）
type ollamaResponse struct {
	Choices []struct {
		Message types.Message `json:"message"`
	} `json:"choices"`
}

// Generate 生成文本
func (h *OllamaHelper) Generate(prompt string) (string, error) {
	messages := []types.Message{
		{
			Role:    "user",
			Content: prompt,
		},
	}
	return h.Chat(messages)
}

// Chat 对话交互
func (h *OllamaHelper) Chat(messages []types.Message) (string, error) {
	req := ollamaRequest{
		Model:    h.config.Model,
		Messages: messages,
	}
	return h.sendRequest(req)
}

// sendRequest 发送请求到Ollama API（OpenAI兼容）
func (h *OllamaHelper) sendRequest(req ollamaRequest) (string, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	url := h.config.BaseURL + "/v1/chat/completions"
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var ollamaResp ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", err
	}

	if len(ollamaResp.Choices) > 0 {
		return ollamaResp.Choices[0].Message.Content, nil
	}

	return "", nil
}
