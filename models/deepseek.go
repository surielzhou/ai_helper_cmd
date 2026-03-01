package models

import (
	"bytes"
	"encoding/json"
	"net/http"

	"ai_helper_cmd/internal/types"
)

// DeepSeekHelper DeepSeek模型助手
type DeepSeekHelper struct {
	config types.Config
}

// NewDeepSeekHelper 创建DeepSeek助手实例
func NewDeepSeekHelper(config types.Config) (AIHelper, error) {
	if config.BaseURL == "" {
		config.BaseURL = "https://api.deepseek.com/v1"
	}
	if config.Model == "" {
		config.Model = "deepseek-chat"
	}
	return &DeepSeekHelper{config: config}, nil
}

// deepseekRequest DeepSeek请求结构
type deepseekRequest struct {
	Model    string          `json:"model"`
	Messages []types.Message `json:"messages"`
}

// deepseekResponse DeepSeek响应结构
type deepseekResponse struct {
	Choices []struct {
		Message types.Message `json:"message"`
	} `json:"choices"`
}

// Generate 生成文本
func (h *DeepSeekHelper) Generate(prompt string) (string, error) {
	messages := []types.Message{
		{
			Role:    "user",
			Content: prompt,
		},
	}
	return h.Chat(messages)
}

// Chat 对话交互
func (h *DeepSeekHelper) Chat(messages []types.Message) (string, error) {
	req := deepseekRequest{
		Model:    h.config.Model,
		Messages: messages,
	}
	return h.sendRequest(req)
}

// sendRequest 发送请求到DeepSeek API
func (h *DeepSeekHelper) sendRequest(req deepseekRequest) (string, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	url := h.config.BaseURL + "/chat/completions"
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if h.config.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+h.config.APIKey)
	}

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var deepseekResp deepseekResponse
	if err := json.NewDecoder(resp.Body).Decode(&deepseekResp); err != nil {
		return "", err
	}

	if len(deepseekResp.Choices) > 0 {
		return deepseekResp.Choices[0].Message.Content, nil
	}

	return "", nil
}
