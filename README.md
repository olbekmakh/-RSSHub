# RSSHub - RSS Feed Aggregator

CLI-приложение для агрегации RSS-каналов с фоновой обработкой через worker pool.


## Требования

- Go 1.21+
- Docker и Docker Compose
- PostgreSQL 15+ (или через Docker)

## Установка и запуск

### 1. Клонирование и настройка

```bash
# Создайте директорию проекта
mkdir rsshub && cd rsshub

# Скопируйте все файлы в эту директорию

# Убедитесь, что .env файл настроен правильно
cat .env
```

### 2. Запуск через Docker Compose

```bash
# Запуск PostgreSQL и сборка приложения
docker-compose up -d

# Войти в контейнер приложения
docker-compose exec rsshub sh

# Внутри контейнера можно использовать команды rsshub
```

### 3. Локальная сборка (без Docker)

```bash
# Установить зависимости
go mod download

# Собрать приложение
go build -o rsshub .

# Запустить PostgreSQL локально или через Docker
docker run -d \
  --name postgres \
  -e POSTGRES_PASSWORD=changeme \
  -e POSTGRES_DB=rsshub \
  -p 5432:5432 \
  postgres:15-alpine

# Использовать команды
./rsshub --help
```

### 4. Проверка форматирования

```bash
# Установить gofumpt если нужно
go install mvdan.cc/gofumpt@latest

# Проверить форматирование
gofumpt -l .

# Отформатировать весь код
gofumpt -w .
```

### 5. Проверка на data races

```bash
go run -race main.go --help
```

## Использование

### Основные команды

#### 1. Добавить RSS-канал

```bash
./rsshub add --name "tech-crunch" --url "https://techcrunch.com/feed/"
./rsshub add --name "hacker-news" --url "https://news.ycombinator.com/rss"
./rsshub add --name "bbc-world" --url "http://feeds.bbci.co.uk/news/world/rss.xml"
```

#### 2. Список каналов

```bash
# Все каналы
./rsshub list

# Последние 5 каналов
./rsshub list --num 5
```

#### 3. Удалить канал

```bash
./rsshub delete --name "tech-crunch"
```

#### 4. Показать статьи

```bash
# Последние 3 статьи (по умолчанию)
./rsshub articles --feed-name "hacker-news"

# Последние 10 статей
./rsshub articles --feed-name "hacker-news" --num 10
```

#### 5. Запустить фоновый агрегатор

**Терминал 1** - запуск агрегатора:
```bash
./rsshub fetch
# The background process for fetching feeds has started (interval = 3 minutes, workers = 3)

# Для остановки: Ctrl+C
# Graceful shutdown: aggregator stopped
```

**Терминал 2** - изменение настроек:
```bash
# Изменить интервал на 2 минуты
./rsshub set-interval 2m
# Interval of fetching feeds changed from 3 minutes to 2 minutes

# Изменить количество воркеров на 5
./rsshub set-workers 5
# Number of workers changed from 3 to 5
```

#### 6. Справка

```bash
./rsshub --help
```

## Примеры RSS-каналов для тестирования

```bash
# Tech
./rsshub add --name "techcrunch" --url "https://techcrunch.com/feed/"
./rsshub add --name "ars-technica" --url "http://feeds.arstechnica.com/arstechnica/index"
./rsshub add --name "the-verge" --url "https://www.theverge.com/rss/index.xml"

# News
./rsshub add --name "hacker-news" --url "https://news.ycombinator.com/rss"
./rsshub add --name "bbc-world" --url "https://feeds.bbci.co.uk/news/world/rss.xml"
./rsshub add --name "un-news" --url "https://news.un.org/feed/subscribe/ru/news/all/rss.xml"
```

## Полный рабочий процесс

```bash
# 1. Запустить PostgreSQL
docker-compose up -d postgres

# 2. Собрать приложение
go build -o rsshub .

# 3. Добавить несколько каналов
./rsshub add --name "hacker-news" --url "https://news.ycombinator.com/rss"
./rsshub add --name "techcrunch" --url "https://techcrunch.com/feed/"

# 4. Проверить список
./rsshub list

# 5. Запустить агрегатор (в отдельном терминале)
./rsshub fetch

# 6. Подождать несколько минут и проверить статьи
./rsshub articles --feed-name "hacker-news" --num 5

# 7. Изменить настройки (в другом терминале)
./rsshub set-interval 1m
./rsshub set-workers 5

# 8. Остановить агрегатор (Ctrl+C в первом терминале)
```

## Архитектура

### Агрегатор с Worker Pool

- **Тикер**: периодически запускает процесс фетчинга
- **Worker Pool**: N горутин обрабатывают фиды параллельно
- **Job Channel**: буферизованный канал для распределения задач
- **Graceful Shutdown**: корректное завершение всех горутин через context

### Конкурентность

- Используется `sync.Mutex` для защиты тикера
- `atomic.Value` для хранения интервала
- `atomic.Int32` для количества воркеров
- `sync.WaitGroup` для ожидания завершения воркеров
- Контекст для отмены операций

### База данных

**Таблица feeds:**
- Хранит метаданные RSS-каналов
- `updated_at` используется для приоритизации обновления

**Таблица articles:**
- Хранит статьи из RSS-каналов
- `link` - уникальный (предотвращает дубликаты)
- Связь с `feeds` через `feed_id`

## Переменные окружения

Настройки в `.env`:

```env
# Интервал фетчинга (по умолчанию 3 минуты)
CLI_APP_TIMER_INTERVAL=3m

# Количество воркеров (по умолчанию 3)
CLI_APP_WORKERS_COUNT=3

# PostgreSQL
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=changeme
POSTGRES_DBNAME=rsshub
```

## Устранение неполадок

### PostgreSQL не подключается

```bash
# Проверить статус
docker-compose ps

# Посмотреть логи
docker-compose logs postgres

# Перезапустить
docker-compose restart postgres
```

### Агрегатор не запускается

```bash
# Проверить, не запущен ли уже
ps aux | grep rsshub

# Убить процесс если нужно
pkill rsshub
```

### Проблемы с миграциями

```bash
# Пересоздать базу данных
docker-compose down -v
docker-compose up -d postgres

# Миграции применятся автоматически при следующем запуске
```

## Лицензия

MIT License