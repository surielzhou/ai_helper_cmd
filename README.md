# AI Helper

## 项目描述

AI Helper 是一个基于 Go 语言开发的 AI 辅助工具，旨在提供便捷的 AI 生成交互能力。

## 功能特性

- AI 文本生成
- 智能对话交互
- 多模型支持（Ollama、DeepSeek）
- 窗口输入能力（命令行交互）
- 可扩展的插件系统

## 技术栈

- Go 1.20
- 支持多种 AI 模型 API

## 目录结构

```
/Users/zhouyuxuan/Desktop/trae/git/
  - ai_helper/
    - models/                # 大模型连接模块
      - ollama.go            # Ollama模型交互实现
      - deepseek.go          # DeepSeek模型交互实现
    - ui/                    # 窗口展示模块
      - cli.go               # 命令行交互实现
    - main.go                # 启动文件
    - README.md              # 项目文档
    - ai_helper.go           # 核心接口定义
    - go.mod                 # Go模块配置
```

## 快速开始

### 安装

```bash
go get ai_helper_cmd
```

### 运行

1. 进入项目目录：
   ```bash
   cd /Users/zhouyuxuan/Desktop/trae/git/ai_helper
   ```

2. 运行启动文件：
   ```bash
   go run main.go
   ```

### 示例

#### 基本使用（Ollama模型）

```go
package main

import (
	"fmt"
	"ai_helper_cmd"
)

func main() {
	// 初始化 AI 助手（Ollama模型）
	config := ai_helper_cmd.Config{
		ModelType: ai_helper_cmd.ModelTypeOllama,
		Model:     "llama3", // 可选，默认llama3
		BaseURL:   "http://localhost:11434", // 可选，默认localhost:11434
	}
	
	help, err := ai_helper_cmd.New(config)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	// 生成文本
	result, err := help.Generate("写一段关于 Go 语言的介绍")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	fmt.Println("Generated:", result)
}
```

#### 使用DeepSeek模型

```go
package main

import (
	"fmt"
	"ai_helper_cmd"
)

func main() {
	// 初始化 AI 助手（DeepSeek模型）
	config := ai_helper_cmd.Config{
		ModelType: ai_helper_cmd.ModelTypeDeepSeek,
		Model:     "deepseek-chat", // 可选，默认deepseek-chat
		BaseURL:   "https://api.deepseek.com/v1", // 可选，默认DeepSeek API
		APIKey:    "your-api-key", // 必填，DeepSeek API密钥
	}
	
	help, err := ai_helper_cmd.New(config)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	// 对话交互
	messages := []ai_helper_cmd.Message{
		{Role: "user", Content: "你好，我是一名开发者"},
		{Role: "assistant", Content: "你好！我是AI助手，有什么可以帮助你的吗？"},
		{Role: "user", Content: "如何学习Go语言？"},
	}
	
	result, err := help.Chat(messages)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	fmt.Println("Response:", result)
}
```

## 配置

详细配置说明请参考 [配置文档](docs/config.md)。

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License
