# SalesTracker

Готовое к продакшену Go-приложение для управления продажами с комплексной аналитикой и агрегацией данных.

## Возможности

- **CRUD операции**: Создание, чтение, обновление и удаление транзакций продаж
- **Расширенная аналитика**: Расчет суммы, среднего значения, количества, медианы и 90-го перцентиля
- **Веб-интерфейс**: Современный адаптивный UI для управления транзакциями
- **Фильтрация данных**: Фильтрация по типу, категории и диапазону дат
- **Экспорт CSV**: Экспорт данных транзакций в формат CSV
- **Валидация данных**: Комплексная валидация входных данных и защита от SQL-инъекций
- **Интеграция с PostgreSQL**: Эффективные запросы к базе данных с правильной индексацией

## База данных

Используется **PostgreSQL**. Приложение работает с PostgreSQL 16 (через Docker) или любой версией PostgreSQL 12+.

## Требования

### Вариант 1: Docker (Рекомендуется)
- Docker и Docker Compose

### Вариант 2: Локальная разработка
- Go 1.25.4 или выше
- PostgreSQL 12 или выше
- Make (опционально, для удобных команд)

## Быстрый старт с Docker (Рекомендуется)

Самый простой способ запустить приложение - использовать Docker Compose:

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd SalesTracker
```

2. Запустите все сервисы (PostgreSQL + Приложение):
```bash
docker-compose up -d
```

3. Откройте приложение:
   - Веб-интерфейс: http://localhost:8080
   - API: http://localhost:8080/api

4. Остановите сервисы:
```bash
docker-compose down
```

5. Остановите и удалите volumes (очистить базу данных):
```bash
docker-compose down -v
```

Docker-настройка включает:
- **PostgreSQL 16** базу данных с автоматической инициализацией
- **SalesTracker приложение** с поддержкой hot-reload
- Автоматические миграции базы данных при запуске
- Постоянное хранилище данных (volumes)

## Локальная установка (Без Docker)

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd SalesTracker
```

2. Установите зависимости:
```bash
go mod download
```

3. Создайте базу данных PostgreSQL:
```bash
createdb salestracker
```

4. Настройте переменные окружения:
```bash
cp .env.example .env
# Отредактируйте .env с вашими учетными данными базы данных
```

5. Запустите приложение:
```bash
go run cmd/server/main.go
```

Сервер запустится на `http://localhost:8080` (или на порту, указанном в вашем `.env` файле).

## Конфигурация

Создайте файл `.env` в корневой директории со следующими переменными:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=salestracker
DB_SSLMODE=disable
PORT=8080
LOG_LEVEL=INFO
```

Доступные уровни логирования: `DEBUG`, `INFO`, `WARN`, `ERROR`

## API Endpoints

### Транзакции

- `POST /api/items` - Создать новую транзакцию
- `GET /api/items` - Получить все транзакции (с опциональными фильтрами)
- `GET /api/items/{id}` - Получить конкретную транзакцию
- `PUT /api/items/{id}` - Обновить транзакцию
- `DELETE /api/items/{id}` - Удалить транзакцию

### Аналитика

- `GET /api/analytics?from={date}&to={date}` - Получить аналитику за диапазон дат

### Экспорт

- `GET /api/items/export/csv` - Экспортировать транзакции в CSV

## Параметры запросов

### Endpoint транзакций

- `type` - Фильтр по типу (income/expense)
- `category` - Фильтр по категории
- `from` - Фильтр от даты (YYYY-MM-DD)
- `to` - Фильтр до даты (YYYY-MM-DD)
- `sort_by` - Поле сортировки (date, amount, category, created_at)
- `sort_order` - Порядок сортировки (ASC/DESC)

### Endpoint аналитики

- `from` - Начальная дата (обязательно, YYYY-MM-DD)
- `to` - Конечная дата (обязательно, YYYY-MM-DD)
- `type` - Фильтр по типу (опционально)
- `category` - Фильтр по категории (опционально)

## Примеры использования API

### Создать транзакцию
```bash
curl -X POST http://localhost:8080/api/items \
  -H "Content-Type: application/json" \
  -d '{
    "type": "income",
    "amount": 1000.50,
    "date": "2024-01-15",
    "category": "Sales",
    "notes": "Monthly sales"
  }'
```

### Получить аналитику
```bash
curl "http://localhost:8080/api/analytics?from=2024-01-01&to=2024-01-31"
```

## Структура проекта

Проект следует принципам **Чистой Архитектуры**, **DDD**, **SOLID**, **KISS** и **DRY**:

```
SalesTracker/
├── cmd/
│   └── server/
│       └── main.go                    # Точка входа, Dependency Injection
├── internal/
│   ├── domain/                        # Domain Layer (DDD)
│   │   ├── entity/
│   │   │   ├── item.go               # Доменная сущность Item
│   │   │   └── errors.go             # Доменные ошибки валидации
│   │   ├── errors/
│   │   │   └── errors.go             # Доменные ошибки (ErrItemNotFound и т.д.)
│   │   ├── valueobject/
│   │   │   └── analytics.go          # Value Object для аналитики
│   │   └── repository/                # Интерфейсы репозиториев (Repository Pattern)
│   │       ├── item_repository.go
│   │       └── analytics_repository.go
│   ├── application/                    # Application Layer (Use Cases)
│   │   ├── dto/
│   │   │   └── item_dto.go           # Data Transfer Objects
│   │   ├── usecase/
│   │   │   ├── item_usecase.go       # Use Cases для транзакций
│   │   │   └── analytics_usecase.go  # Use Cases для аналитики
│   │   └── validator/
│   │       └── item_validator.go     # Валидация на уровне приложения
│   ├── infrastructure/                 # Infrastructure Layer
│   │   ├── database/
│   │   │   ├── postgres.go           # Подключение к БД
│   │   │   └── migrations.go         # Миграции БД
│   │   ├── logger/
│   │   │   └── logger.go             # Структурированное логирование
│   │   └── repository/
│   │       ├── item_repository.go    # Реализация репозитория
│   │       └── analytics_repository.go
│   └── interfaces/                     # Interface/Adapter Layer
│       └── http/
│           └── handler/
│               ├── item_handler.go    # HTTP обработчики
│               ├── analytics_handler.go
│               ├── csv_handler.go
│               └── response.go        # Общие функции ответов
├── web/
│   ├── index.html                     # Веб-интерфейс
│   ├── styles.css
│   └── app.js
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── .env.example
├── Makefile
├── go.mod
└── README.md
```

### Архитектурные принципы

- **Чистая Архитектура**: Разделение на слои (Domain → Application → Infrastructure → Interfaces)
- **DDD**: Доменные сущности, Value Objects, Repository Pattern
- **SOLID**: 
  - Single Responsibility: каждый класс/функция имеет одну ответственность
  - Dependency Inversion: зависимости через интерфейсы
- **KISS**: Простые и понятные решения
- **DRY**: Переиспользование кода, общие функции

## Функции безопасности

- **Защита от SQL-инъекций**: Все запросы используют параметризованные выражения
- **Валидация входных данных**: Комплексная валидация всех пользовательских входных данных
- **Ограничения данных**: Ограничения на уровне базы данных для целостности данных
- **Типобезопасность**: Строгая типизация во всем приложении
- **Структурированное логирование**: Логирование с уровнями (DEBUG/INFO/WARN/ERROR)
- **Правильная обработка ошибок**: Использование `errors.Is` вместо сравнения строк

## Схема базы данных

Приложение создает следующую таблицу:

```sql
CREATE TABLE items (
    id SERIAL PRIMARY KEY,
    type VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense')),
    amount DECIMAL(15, 2) NOT NULL CHECK (amount >= 0),
    date DATE NOT NULL,
    category VARCHAR(100) NOT NULL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

Индексы создаются на:
- `date`
- `type`
- `category`
- `(date, type)` составной индекс

## Разработка

### Docker команды

```bash
# Собрать и запустить сервисы
docker-compose up -d

# Просмотреть логи
docker-compose logs -f app
docker-compose logs -f postgres

# Пересобрать после изменений кода
docker-compose up -d --build

# Остановить сервисы
docker-compose stop

# Удалить контейнеры и volumes
docker-compose down -v
```

### Локальные команды разработки

```bash
# Запустить тесты
go test ./...

# Собрать бинарник
go build -o salestracker cmd/server/main.go

# Запустить с Make
make run

# Или напрямую
go run cmd/server/main.go
```

### Запуск миграций
Миграции запускаются автоматически при старте приложения (как в Docker, так и локально).

## Лицензия

MIT License

## Автор

Создано с использованием лучших практик для продакшен Go-приложений.
