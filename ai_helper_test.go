package ai_helper_cmd

import (
	"testing"
)

func TestNew(t *testing.T) {
	// 测试Ollama模型
	config := Config{
		ModelType: ModelTypeOllama,
		Model:     "llama3",
		BaseURL:   "http://localhost:11434",
	}

	help, err := New(config)
	if err != nil {
		t.Errorf("New() error = %v, want nil", err)
	}
	if help == nil {
		t.Errorf("New() help = nil, want not nil")
	}

	// 测试DeepSeek模型
	config = Config{
		ModelType: ModelTypeDeepSeek,
		Model:     "deepseek-chat",
		BaseURL:   "https://api.deepseek.com/v1",
		APIKey:    "test-api-key",
	}

	help, err = New(config)
	if err != nil {
		t.Errorf("New() error = %v, want nil", err)
	}
	if help == nil {
		t.Errorf("New() help = nil, want not nil")
	}
}
