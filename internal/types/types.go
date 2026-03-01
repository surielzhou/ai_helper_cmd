package types

// ModelType 定义模型类型
type ModelType string

const (
	// ModelTypeOllama Ollama模型
	ModelTypeOllama ModelType = "ollama"
	// ModelTypeDeepSeek DeepSeek模型
	ModelTypeDeepSeek ModelType = "deepseek"
)

// Config 配置结构
type Config struct {
	ModelType ModelType
	BaseURL   string
	APIKey    string
	Model     string
}

// Message 消息结构
type Message struct {
	Role    string `json:"role"`    // user, assistant, system
	Content string `json:"content"` // 消息内容
}
