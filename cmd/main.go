package main

import (
	"fmt"
	"os"

	"ai_helper_cmd"
	"ai_helper_cmd/internal/config"
)

func main() {
	// 加载配置文件
	cfg, err := config.Load("config.yaml")
	if err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		// 使用默认配置
		fmt.Println("使用默认配置")
		cfg = &config.Config{
			Ollama: config.OllamaConfig{
				BaseURL: "http://192.168.50.115:11434",
				Model:   "deepseek",
			},
		}
	}

	// 初始化 AI 助手（Ollama模型）
	aiConfig := ai_helper.Config{
		ModelType: ai_helper.ModelTypeOllama,
		Model:     cfg.Ollama.Model,
		BaseURL:   cfg.Ollama.BaseURL,
	}
	
	help, err := ai_helper.New(aiConfig)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	// 创建命令行交互
	cli := ai_helper.NewCLI(help)
	
	// 运行交互
	if err := cli.Run(); err != nil {
		fmt.Println("Error:", err)
	}
}
