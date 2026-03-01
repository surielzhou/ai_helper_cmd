package ai_helper_cmd

import (
	"ai_helper_cmd/internal/types"
	"ai_helper_cmd/models"
	"ai_helper_cmd/ui"
)

// NewCLI 创建命令行交互实例
func NewCLI(help AIHelper) *ui.CLI {
	return ui.NewCLI(help)
}

// NewGUI 创建图形界面实例
func NewGUI(help AIHelper) *ui.GUI {
	return ui.NewGUI(help)
}

// AIHelper AI助手接口
type AIHelper interface {
	// Generate 生成文本
	Generate(prompt string) (string, error)
	// Chat 对话交互
	Chat(messages []types.Message) (string, error)
}

// New 创建AI助手实例
func New(config types.Config) (AIHelper, error) {
	switch config.ModelType {
	case types.ModelTypeOllama:
		return models.NewOllamaHelper(config)
	case types.ModelTypeDeepSeek:
		return models.NewDeepSeekHelper(config)
	default:
		return nil, nil
	}
}

// 导出类型，保持向后兼容

// ModelType 定义模型类型
type ModelType = types.ModelType

// Config 配置结构
type Config = types.Config

// Message 消息结构
type Message = types.Message

// 导出常量

// ModelTypeOllama Ollama模型
const ModelTypeOllama = types.ModelTypeOllama

// ModelTypeDeepSeek DeepSeek模型
const ModelTypeDeepSeek = types.ModelTypeDeepSeek
