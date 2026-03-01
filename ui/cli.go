package ui

import (
	"bufio"
	"fmt"
	"os"

	"ai_helper_cmd/internal/types"
)

// AIHelper AI助手接口
type AIHelper interface {
	// Generate 生成文本
	Generate(prompt string) (string, error)
	// Chat 对话交互
	Chat(messages []types.Message) (string, error)
}

// CLI 命令行交互
type CLI struct {
	help     AIHelper
	messages []types.Message
}

// NewCLI 创建命令行交互实例
func NewCLI(help AIHelper) *CLI {
	return &CLI{
		help:     help,
		messages: []types.Message{},
	}
}

// Run 运行命令行交互
func (c *CLI) Run() error {
	fmt.Println("AI Helper 命令行交互")
	fmt.Println("输入 'exit' 退出")
	fmt.Println("--------------------")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("用户: ")
		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		if input == "exit" {
			break
		}

		// 添加用户消息
		c.messages = append(c.messages, types.Message{
			Role:    "user",
			Content: input,
		})

		// 发送到AI模型
		response, err := c.help.Chat(c.messages)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
			continue
		}

		// 显示AI响应
		fmt.Printf("AI: %s\n", response)

		// 添加AI消息
		c.messages = append(c.messages, types.Message{
			Role:    "assistant",
			Content: response,
		})

		fmt.Println("--------------------")
	}

	return scanner.Err()
}
