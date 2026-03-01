package main

import (
	"fmt"

	"ai_helper_cmd"
)

func main() {
	// 使用默认配置
	fmt.Println("使用默认配置")

	// 初始化 AI 助手（Ollama模型）
	aiConfig := ai_helper_cmd.Config{
		ModelType: ai_helper_cmd.ModelTypeOllama,
		Model:     "deepseek-r1:14b",
		BaseURL:   "http://192.168.50.115:11434",
	}
	
	help, err := ai_helper_cmd.New(aiConfig)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	// 创建命令行交互
	cli := ai_helper_cmd.NewCLI(help)
	
	// 运行交互
	if err := cli.Run(); err != nil {
		fmt.Println("Error:", err)
	}
}
