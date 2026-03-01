package ui

import (
	"testing"

	"ai_helper_cmd/internal/types"
)

// MockAIHelper 模拟AI助手实现
type MockAIHelper struct{}

func (m *MockAIHelper) Generate(prompt string) (string, error) {
	return "Generated response", nil
}

func (m *MockAIHelper) Chat(messages []types.Message) (string, error) {
	return "Chat response", nil
}

func TestNewCLI(t *testing.T) {
	help := &MockAIHelper{}
	cli := NewCLI(help)

	if cli == nil {
		t.Errorf("NewCLI() cli = nil, want not nil")
	}
	if cli.help == nil {
		t.Errorf("NewCLI() cli.help = nil, want not nil")
	}
}
