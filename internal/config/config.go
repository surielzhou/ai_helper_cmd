package config

import (
	"io/ioutil"

	"gopkg.in/yaml.v3"
)

// Config 配置结构
type Config struct {
	Ollama   OllamaConfig   `yaml:"ollama"`
	DeepSeek DeepSeekConfig `yaml:"deepseek"`
}

// OllamaConfig Ollama配置
type OllamaConfig struct {
	BaseURL string `yaml:"base_url"`
	Model   string `yaml:"model"`
}

// DeepSeekConfig DeepSeek配置
type DeepSeekConfig struct {
	BaseURL string `yaml:"base_url"`
	Model   string `yaml:"model"`
	APIKey  string `yaml:"api_key"`
}

// Load 加载配置文件
func Load(filePath string) (*Config, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}
