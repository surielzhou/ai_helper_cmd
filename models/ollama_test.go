package models

import (
	"testing"

	"ai_helper_cmd/internal/types"
)

func TestNewOllamaHelper(t *testing.T) {
	config := types.Config{
		ModelType: types.ModelTypeOllama,
		Model:     "llama3",
		BaseURL:   "http://localhost:11434",
	}

	help, err := NewOllamaHelper(config)
	if err != nil {
		t.Errorf("NewOllamaHelper() error = %v, want nil", err)
	}
	if help == nil {
		t.Errorf("NewOllamaHelper() help = nil, want not nil")
	}
}
