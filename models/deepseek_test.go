package models

import (
	"testing"

	"ai_helper_cmd/internal/types"
)

func TestNewDeepSeekHelper(t *testing.T) {
	config := types.Config{
		ModelType: types.ModelTypeDeepSeek,
		Model:     "deepseek-chat",
		BaseURL:   "https://api.deepseek.com/v1",
		APIKey:    "test-api-key",
	}

	help, err := NewDeepSeekHelper(config)
	if err != nil {
		t.Errorf("NewDeepSeekHelper() error = %v, want nil", err)
	}
	if help == nil {
		t.Errorf("NewDeepSeekHelper() help = nil, want not nil")
	}
}
