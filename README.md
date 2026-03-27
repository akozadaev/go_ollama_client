# go_ollama_client
OpenAI-совместимый слой Ollama

`go_ollama_client`  лёгкий Go-клиент для работы с локальным Ollama через OpenAI-совместимый REST API (`/v1/*`).

Назначение модуля:
- унифицировать вызовы чат-комплетов, автодополнения и эмбеддингов в одном API;
- поддерживать работу с локальными моделями (llama3.1, qwen2.5-coder, nomic-embed-text);
- минимизировать зависимость от внешних облачных OpenAI-сервисов;
- быть удобной библиотекой для других Go-проектов, которые хотят использовать Ollama как «drop-in» замену.

# 🐧 Инструкция: Установка Ollama и моделей для локального Go-приложения (Linux)

## 📦 1. Установка Ollama

### Способ A: Официальный скрипт (рекомендуется)

```bash
# Скачиваем и запускаем установщик
curl -fsSL https://ollama.com/install.sh | sh

# Или с явным указанием версии (если нужна конкретная)
curl -fsSL https://ollama.com/install.sh | OLLAMA_VERSION=0.5.0 sh
```

Установщик:
- Скачает бинарник в `/usr/local/bin/ollama`
- Создаст системного пользователя `ollama`
- Зарегистрирует systemd-сервис `ollama.service`
- Запустит сервис автоматически

### Способ B: Ручная установка (для продвинутых)

```bash
# Создаём пользователя и директорию
sudo useradd -r -s /bin/false -m ollama
sudo mkdir -p /usr/local/bin /var/lib/ollama
sudo chown ollama:ollama /var/lib/ollama

# Скачиваем бинарник (проверьте актуальную версию на https://ollama.com/download)
curl -L https://github.com/ollama/ollama/releases/latest/download/ollama-linux-amd64 -o ollama
chmod +x ollama
sudo mv ollama /usr/local/bin/

# Создаём systemd-юнит (сохраните как /etc/systemd/system/ollama.service)
sudo tee /etc/systemd/system/ollama.service > /dev/null <<EOF
[Unit]
Description=Ollama Service
After=network-online.target

[Service]
ExecStart=/usr/local/bin/ollama serve
User=ollama
Group=ollama
Restart=always
RestartSec=3
Environment="PATH=$PATH"
Environment="OLLAMA_MODELS=/var/lib/ollama/models"

[Install]
WantedBy=multi-user.target
EOF

# Применяем и запускаем
sudo systemctl daemon-reload
sudo systemctl enable --now ollama
```

---

## 🤖 2. Установка моделей из вашего конфига

Выполните команды от имени пользователя, который будет запускать код (или через `sudo -u ollama`, если сервис работает от этого пользователя):

```bash
# 1. Чат-модель: Llama 3.1 8B (~4.7 GB)
ollama pull llama3.1:8b

# 2. Модель для автодополнения кода: Qwen2.5-Coder 1.5B (~1.1 GB)
ollama pull qwen2.5-coder:1.5b-base

# 3. Модель для эмбеддингов: Nomic Embed Text (~274 MB)
ollama pull nomic-embed-text:latest
```

> 💡 **Совет**: Скачивание может занять время. Прогресс отображается в терминале. Модели хранятся в `~/.ollama/models/` (или в `$OLLAMA_MODELS`, если задана переменная).

### Проверка установленных моделей:
```bash
ollama list
```
Вывод должен выглядеть примерно так:
```
NAME                      ID              SIZE      MODIFIED
llama3.1:8b               a82c2f5c1d1a    4.7 GB    2 hours ago
qwen2.5-coder:1.5b-base   b3f4e8a9c2d1    1.1 GB    2 hours ago
nomic-embed-text:latest   c5d6f7e8a9b0    274 MB    2 hours ago
```

---

## ⚙️ 3. Управление сервисом (systemd)

### Проверка статуса:
```bash
# Основной статус
sudo systemctl status ollama

# Детальный лог (последние 50 строк)
sudo journalctl -u ollama -n 50 --no-pager

# Следить за логами в реальном времени
sudo journalctl -u ollama -f
```

### Старт / Стоп / Перезапуск:
```bash
sudo systemctl start ollama    # Запустить
sudo systemctl stop ollama     # Остановить
sudo systemctl restart ollama  # Перезапустить
sudo systemctl reload ollama   # Перезагрузить конфиг (если поддерживается)
```

### Автозагрузка при старте системы:
```bash
sudo systemctl enable ollama   # Включить автозапуск
sudo systemctl disable ollama  # Отключить автозапуск
```

---

## 🧪 4. Быстрая проверка работоспособности

### Проверка, что сервер отвечает:
```bash
# Простой запрос к API
curl http://localhost:11434/api/tags
```
Ожидаемый ответ - JSON со списком моделей.

### Тестовый запрос к модели:
```bash
curl http://localhost:11434/api/generate -d '{
  "model": "llama3.1:8b",
  "prompt": "Say hello in one sentence",
  "stream": false
}'
```

### Проверка OpenAI-совместимого эндпоинта (для вашего Go-кода):
```bash
# Чат (v1/chat/completions)
curl http://localhost:11434/v1/chat/completions -H "Content-Type: application/json" -d '{
  "model": "llama3.1:8b",
  "messages": [{"role": "user", "content": "Hello"}]
}'

# Эмбеддинги (v1/embeddings) - важно для Nomic
curl http://localhost:11434/v1/embeddings -H "Content-Type: application/json" -d '{
  "model": "nomic-embed-text:latest",
  "input": "test"
}'
```

## 🧠 Что такое эмбеддинги

Эмбеддинги (embeddings) - это числовые векторные представления текста, которые преобразуют слова, предложения и документы в пространство высоких размерностей. В этом пространстве близкие по смыслу тексты расположены рядом (по евклидовой, косинусной или другим метрикам), что делает эмбеддинги ключевым инструментом для семантического поиска, кластеризации, рекомендаций и определения схожести.

В вашем проекте:
- `nomic-embed-text:latest` генерирует эмбеддинги для входных фраз;
- вы можете хранить векторы в базе (например, SQLite, PostgreSQL, Pinecone, Milvus, Weaviate);
- для поиска используется косинусное сходство (`cosine similarity`) или расстояние (`L2`, `dot product`);
- при работе с эмбеддингами важно нормализовать и/или квантизовать векторы, чтобы избежать проблем с производительностью.

### Пример использования в модуле
1. Накапливаете эмбеддинги документов.
2. Для нового запроса вычисляете эмбеддинг.
3. Сравниваете его с сохранёнными векторами.
4. Берёте топ-N ближайших по метрике и отдаёте релевантные данные.

> ⚡ Важно: эмбеддинги - это не «понимание» в человеческом смысле, а числовая аппроксимация семантики, удобная для матричных операций и поисковых баз данных.

---

## 🔧 5. Конфигурация и переменные окружения

Ollama читает настройки из переменных окружения. Чтобы изменить их для systemd-сервиса:

```bash
# Создать/отредактировать оверлей
sudo systemctl edit ollama

# Добавить в открывшийся редактор:
[Service]
Environment="OLLAMA_HOST=0.0.0.0:11434"
Environment="OLLAMA_ORIGINS=*"
Environment="OLLAMA_MODELS=/mnt/data/ollama/models"
Environment="OLLAMA_NUM_PARALLEL=2"

# Применить изменения
sudo systemctl daemon-reload
sudo systemctl restart ollama
```

### Полезные переменные:
| Переменная | Значение по умолчанию | Описание |
|------------|----------------------|----------|
| `OLLAMA_HOST` | `127.0.0.1:11434` | Адрес и порт для прослушивания |
| `OLLAMA_ORIGINS` | пустая | Разрешённые CORS-источники (`*` для всех) |
| `OLLAMA_MODELS` | `~/.ollama/models` | Путь к хранилищу моделей |
| `OLLAMA_NUM_PARALLEL` | `1` | Сколько запросов обрабатывать параллельно |
| `OLLAMA_MAX_LOADED_MODELS` | `1` | Сколько моделей держать в памяти одновременно |
| `OLLAMA_DEBUG` | `false` | Включить отладочные логи |

---

## 🚫 6. Как остановить / удалить

### Временно остановить сервис:
```bash
sudo systemctl stop ollama
```

### Полностью удалить Ollama:
```bash
# Остановить и отключить сервис
sudo systemctl stop ollama
sudo systemctl disable ollama

# Удалить systemd-юнит и бинарник
sudo rm /etc/systemd/system/ollama.service
sudo rm /usr/local/bin/ollama

# Удалить модели и кэш (~4-7 ГБ в зависимости от моделей)
rm -rf ~/.ollama
# Или, если сервис работал от пользователя ollama:
sudo rm -rf /var/lib/ollama

# Обновить systemd
sudo systemctl daemon-reload
```

---

## 🐛 7. Диагностика проблем

### Сервис не запускается:
```bash
# Проверить логи
sudo journalctl -u ollama -b --no-pager

# Проверить, не занят ли порт
sudo ss -tlnp | grep 11434

# Проверить права на директорию моделей
ls -la /var/lib/ollama
```

### Модели не грузятся / ошибки 404:
```bash
# Убедиться, что модель скачана
ollama list

# Переустановить модель
ollama rm llama3.1:8b
ollama pull llama3.1:8b

# Проверить доступ к интернету и DNS
ping ollama.com
```

### Go-код не подключается:
```bash
# Проверить, что API доступен
curl -v http://localhost:11434/api/version

# Проверить, что ваш пользователь имеет доступ к сокету (если используется Unix-socket)
# Ollama по умолчанию использует HTTP, но если меняли OLLAMA_HOST на unix://...
```

### Нехватка памяти / модели выгружаются:
```bash
# Проверить использование памяти
free -h
ollama ps  # покажет, какие модели загружены в память

# Увеличить лимит параллелизма или уменьшить OLLAMA_MAX_LOADED_MODELS
```

---

## 🔄 Альтернатива: Запуск без systemd (для разработки)

Если вы не хотите ставить сервис, можно запустить Ollama вручную в фоне:

```bash
# От имени текущего пользователя
ollama serve &

# Или в отдельной терминальной сессии (чтобы не упал при закрытии терминала)
nohup ollama serve > ollama.log 2>&1 &

# Остановить
pkill -f "ollama serve"
```

> ⚠️ При таком запуске сервис **не восстановится** после перезагрузки и не будет логировать в `journalctl`.

---

## 🧩 Бонус: Установка `llama.cpp` сервера (альтернатива Ollama)

Если вы по каким-то причинам предпочитаете чистый `llama.cpp`:

```bash
# Установка зависимостей
sudo apt update && sudo apt install -y build-essential cmake git

# Клонирование и сборка
git clone https://github.com/ggerganov/llama.cpp
cd llama.cpp
make -j$(nproc)

# Скачать модель в формате GGUF (например, с HuggingFace)
# Пример: llama-3.1-8b-instruct.Q4_K_M.gguf

# Запуск сервера
./server -m models/llama-3.1-8b-instruct.Q4_K_M.gguf \
         -c 4096 \
         --port 8080 \
         --host 0.0.0.0 \
         --embedding \
         --n-gpu-layers 35  # если есть GPU

# Тестовый запрос
curl http://localhost:8080/completion -d '{
  "prompt": "Hello",
  "n_predict": 128
}'
```

> ⚠️ `llama.cpp` сервер **не полностью совместим** с OpenAI API. Для вашего Go-кода потребуется либо адаптер, либо использование нативного HTTP-клиента.

---

## ✅ Чек-лист после установки

- [ ] `ollama serve` работает: `curl http://localhost:11434/api/version`
- [ ] Все три модели в списке: `ollama list`
- [ ] Эндпоинт `/v1/embeddings` отвечает (для Nomic)
- [ ] Go-код подключается без ошибок
- [ ] Сервис настроен на автозапуск: `systemctl is-enabled ollama`

Если что-то не работает - проверьте `journalctl -u ollama -f` и убедитесь, что порт `11434` не блокируется фаерволом:
```bash
sudo ufw allow 11434  # если используете UFW
```

## 📦 Установка и использование модуля из git@github.com:akozadaev/go_ollama_client.git

1. Клонируем и запускаем репозиторий:
```bash
git clone git@github.com:akozadaev/go_ollama_client.git
cd go_ollama_client
# Всегда запускать команду для всего пакета, чтобы были подключены все файлы:
go run .
```

2. (Опционально) Как использовать библиотеку в другом проекте:

- В `go.mod` проекта:
```bash
go mod init your-project
go get github.com/akozadaev/go_ollama_client@latest
```

- Импорт в коде:
```go
import (
    "context"
    "fmt"
    "log"

    "github.com/akozadaev/go_ollama_client"
)

func main() {
    ctx := context.Background()
    cfg := go_ollama_client.DefaultConfig() // или свои значения
    client := go_ollama_client.NewClient(cfg)

    answer, err := client.Chat(ctx, "Привет")
    if err != nil {
        log.Fatalf("Ошибка чата: %v", err)
    }
    fmt.Println(answer)
}
```

> ⚠️ В текущем репозитории `go.mod` содержит `module ollama_client`; для корректного использования как внешнего модуля рекомендуется в будущем обновить его на `module github.com/akozadaev/go_ollama_client`.

Готово! 🎉 Теперь ваше Go-приложение может обращаться к локальным моделям через `http://localhost:11434/v1`.