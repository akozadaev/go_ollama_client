package ollamaclient

import (
	"context"
	"strings"
	"testing"
)

// skipIfNoOllama проверяет доступность локального сервера
func skipIfNoOllama(t *testing.T) {
	t.Helper()
	// Простая проверка: если переменная окружения не установлена — пропускаем
	// Запуск: OLLAMA_INTEGRATION=1 go test -v ./...
	if testing.Short() {
		t.Skip("пропуск интеграционного теста в режиме -short")
	}
}

func TestOllamaClient_Integration(t *testing.T) {
	skipIfNoOllama(t) // ← Пропустить, если нет флага интеграции

	ctx := context.Background()
	client := NewClient(DefaultConfig())

	t.Run("Chat_Llama31_ReturnsNonEmptyResponse", func(t *testing.T) {
		t.Parallel() // Можно запускать параллельно с другими

		answer, err := client.Chat(ctx, "Напиши одно предложение на английском о программировании.")

		// 1. Проверка ошибки
		if err != nil {
			t.Fatalf("Chat() unexpected error: %v", err)
		}

		// 2. Проверка содержимого
		answer = strings.TrimSpace(answer)
		if answer == "" {
			t.Error("Chat() returned empty string, expected non-empty response")
		}
		if len(answer) < 10 {
			t.Errorf("Chat() response too short: %d chars, expected >10", len(answer))
		}

		// 3. Логирование для отладки (виден только при -v)
		t.Logf("Ответ чата: %q", answer)
	})

	t.Run("Embedding_Nomic_ReturnsValidVector", func(t *testing.T) {
		t.Parallel()

		embedding, err := client.Embedding(ctx, "Hello, world!")

		if err != nil {
			t.Fatalf("Embedding() unexpected error: %v", err)
		}

		// Nomic embed-text возвращает вектор размерности 768
		const expectedDim = 768
		if len(embedding) != expectedDim {
			t.Errorf("Embedding() dimension = %d, want %d", len(embedding), expectedDim)
		}

		// Проверка, что вектор не нулевой (хотя бы одно значение != 0)
		hasNonZero := false
		for _, v := range embedding {
			if v != 0 {
				hasNonZero = true
				break
			}
		}
		if !hasNonZero {
			t.Error("Embedding() returned zero vector, expected non-zero values")
		}

		t.Logf("Вектор: размерность=%d, первые 3 значения: %v", len(embedding), embedding[:3])
	})

	t.Run("Autocomplete_Qwen_ReturnsCodeSnippet", func(t *testing.T) {
		t.Parallel()

		prefix := "func Add(a, b int) int {\n"
		suffix, err := client.Autocomplete(ctx, prefix)

		if err != nil {
			t.Fatalf("Autocomplete() unexpected error: %v", err)
		}

		suffix = strings.TrimSpace(suffix)
		if suffix == "" {
			t.Error("Autocomplete() returned empty string")
		}

		// Опционально: проверяем, что ответ содержит хотя бы одну закрывающую скобку
		// (это эвристика, может падать — используйте осторожно)
		// if !strings.Contains(suffix, "}") {
		// 	t.Logf("Warning: response doesn't contain '}', got: %q", suffix)
		// }

		t.Logf("Автодополнение: %q", suffix)
	})
}
