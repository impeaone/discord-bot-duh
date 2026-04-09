package openrouter

import (
	"BotDuh/internal/service"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
)

type OpenRouter struct {
	mu            *sync.Mutex
	apikeys       []string
	lenApikeys    int
	currentApikey int

	models       string
	systemPrompt string

	aiContext service.AIContextService
}

func NewOpenRouter(apikeys []string, model, systemPrompt string, aiContext service.AIContextService) *OpenRouter {
	return &OpenRouter{
		apikeys:       apikeys,
		models:        model,
		systemPrompt:  systemPrompt,
		lenApikeys:    len(apikeys),
		currentApikey: 0,
		mu:            new(sync.Mutex),
		aiContext:     aiContext,
	}
}

func (or *OpenRouter) Request(ctx context.Context, prompt string) (string, error) {
	username := ctx.Value("user").(string)

	messageContext, err := or.aiContext.GetCtxString(ctx)
	if err != nil {
		return "", err
	}
	promptWithContext := fmt.Sprintf("%s Текущее сообщение от %s: %s", messageContext, username, prompt)

	response, err := or.request(ctx, promptWithContext)

	defer func() {
		_ = or.aiContext.AddMessage(ctx, "Дух сервера", response)
	}()

	if err != nil {
		// если ошибка пришла от одного api (ну например токены закончились), мы свайпаем другой api
		or.refreshApikey()
		return "", err
	}
	return response, err
}

func (or *OpenRouter) request(ctx context.Context, prompt string) (string, error) {
	apiKey := or.getCurrentApikey()

	if apiKey == "" {
		return "", fmt.Errorf("api key is empty")
	}

	// Формируем messages с system prompt и вопросом пользователя
	messages := make([]map[string]string, 0)

	// Добавляем system prompt, если он не пустой
	if or.systemPrompt != "" {
		messages = append(messages, map[string]string{
			"role":    "system",
			"content": or.systemPrompt,
		})
	}

	// Добавляем вопрос пользователя
	messages = append(messages, map[string]string{
		"role":    "user",
		"content": prompt,
	})

	requestBody := map[string]interface{}{
		"model":    "openai/gpt-3.5-turbo",
		"messages": messages,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("ошибка маршалинга: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		"https://openrouter.ai/api/v1/chat/completions",
		bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("ошибка создания запроса: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	// Проверяем статус ответа
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API вернул ошибку %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", fmt.Errorf("ошибка парсинга ответа: %w", err)
	}

	// Проверяем наличие ошибки в ответе
	if result.Error != nil {
		return "", fmt.Errorf("API ошибка: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("нет ответа от модели")
	}

	return result.Choices[0].Message.Content, nil
}

func (or *OpenRouter) refreshApikey() {
	or.mu.Lock()
	defer or.mu.Unlock()
	if or.currentApikey >= or.lenApikeys {
		or.currentApikey = 0
	}
	or.currentApikey++
}

func (or *OpenRouter) getCurrentApikey() string {
	or.mu.Lock()
	defer or.mu.Unlock()
	return or.apikeys[or.currentApikey]
}
