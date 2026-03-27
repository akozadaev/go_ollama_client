package ollamaclient

import (
	"context"
	"fmt"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// OllamaConfig хранит имена моделей из вашего YAML конфига
type OllamaConfig struct {
	ChatModel         string // llama3.1:8b
	AutocompleteModel string // qwen2.5-coder:1.5b-base
	EmbedModel        string // nomic-embed-text:latest
	BaseURL           string // http://localhost:11434/v1
}

// DefaultConfig возвращает настройки
func DefaultConfig() OllamaConfig {
	return OllamaConfig{
		BaseURL:           "http://localhost:11434/v1",
		ChatModel:         "llama3.1:8b",
		AutocompleteModel: "qwen2.5-coder:1.5b-base",
		EmbedModel:        "nomic-embed-text:latest",
	}
}

// Client обертка над OpenAI клиентом для работы с Ollama
type Client struct {
	api    *openai.Client
	config OllamaConfig
}

// NewClient создает клиент, подключенный к локальному Ollama
func NewClient(cfg OllamaConfig) *Client {
	// Ключ не важен для локального Ollama, но библиотека требует не пустую строку
	oaConfig := openai.DefaultConfig("ollama")
	oaConfig.BaseURL = cfg.BaseURL

	return &Client{
		api:    openai.NewClientWithConfig(oaConfig),
		config: cfg,
	}
}

// Chat отправляет запрос в чат-модель (Llama 3.1)
func (c *Client) Chat(ctx context.Context, prompt string) (string, error) {
	resp, err := c.api.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: c.config.ChatModel,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		},
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("пустой ответ")
	}
	return resp.Choices[0].Message.Content, nil
}

// Embedding генерирует векторное представление текста (Nomic Embed)
func (c *Client) Embedding(ctx context.Context, text string) ([]float32, error) {
	resp, err := c.api.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		// Явное приведение string -> openai.EmbeddingModel
		Model: openai.EmbeddingModel(c.config.EmbedModel),
		Input: text,
	})
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("нет данных эмбеддинга")
	}

	return resp.Data[0].Embedding, nil
}

// Autocomplete запрашивает продолжение кода (Qwen Coder)
// Используем Completion API (legacy), так как для автодополнения
// часто нужен не чат-формат, а сырое продолжение
func (c *Client) Autocomplete(ctx context.Context, prefix string) (string, error) {
	resp, err := c.api.CreateCompletion(ctx, openai.CompletionRequest{
		Model:  c.config.AutocompleteModel,
		Prompt: prefix,
		// Для автодополнения важно ограничить длину и температуру
		MaxTokens:   128,
		Temperature: 0.1,
		Stop:        []string{"\n\n", "```"}, // Стоп-слова, чтобы не генерировало лишний код
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("пустое автодополнение")
	}
	return strings.TrimSpace(resp.Choices[0].Text), nil
}
