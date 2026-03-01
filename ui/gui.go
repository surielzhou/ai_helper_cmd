package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"ai_helper_cmd/internal/types"
)

// GUI 图形界面
type GUI struct {
	help     AIHelper
	messages []types.Message
	app      fyne.App
	window   fyne.Window
	input    *widget.Entry
	output   *widget.Label
}

// NewGUI 创建图形界面实例
func NewGUI(help AIHelper) *GUI {
	a := app.New()
	w := a.NewWindow("AI Helper")
	w.Resize(fyne.NewSize(600, 400))

	input := widget.NewEntry()
	input.SetPlaceHolder("输入你的问题...")

	output := widget.NewLabel("")
	output.Wrapping = fyne.TextWrapWord

	scroll := container.NewVScroll(output)
	scroll.SetMinSize(fyne.NewSize(580, 300))

	sendButton := widget.NewButton("发送", func() {
		content := input.Text
		if content == "" {
			return
		}

		// 添加用户消息
		g.messages = append(g.messages, types.Message{
			Role:    "user",
			Content: content,
		})

		// 显示用户输入
		g.output.SetText(g.output.Text + "用户: " + content + "\n")
		input.SetText("")

		// 发送到AI模型
		response, err := g.help.Chat(g.messages)
		if err != nil {
			g.output.SetText(g.output.Text + "错误: " + err.Error() + "\n")
			return
		}

		// 显示AI响应
		g.output.SetText(g.output.Text + "AI: " + response + "\n")

		// 添加AI消息
		g.messages = append(g.messages, types.Message{
			Role:    "assistant",
			Content: response,
		})
	})

	input.OnSubmitted = func(content string) {
		sendButton.Tapped(nil)
	}

	content := container.NewVBox(
		scroll,
		container.NewHBox(
			input,
			sendButton,
		),
	)

	w.SetContent(content)

	return &GUI{
		help:     help,
		messages: []types.Message{},
		app:      a,
		window:   w,
		input:    input,
		output:   output,
	}
}

// Run 运行图形界面
func (g *GUI) Run() {
	g.window.ShowAndRun()
}
