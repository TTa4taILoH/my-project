# Marketplace API (Go)

Backend небольшого маркетплейса: Go + Gin, PostgreSQL, MinIO, JWT. В проекте есть Docker Compose, SQL-миграции, параметризованные SQL-запросы и конфигурация sqlc.

## Возможности

- Регистрация по email и паролю (bcrypt), вход и JWT на 24 часа.
- `GET /api/v1/users/me` — текущий пользователь.
- Публичный каталог: поиск по части названия без учёта регистра, фильтр категории и диапазона цен, пагинация.
- Создание, изменение и удаление только собственных товаров.
- Категории каталога.
- Загрузка нескольких изображений товара в MinIO (JPG/JPEG, PNG, WEBP; ограничение по умолчанию 5 МБ на файл).
- Метаданные изображений в PostgreSQL, удаление изображений при удалении товара.
- Health endpoint, таймауты HTTP и операций с хранилищем.

## Запуск через Docker Compose

1. Установите Docker Desktop (Windows/macOS) или Docker Engine + Compose (Linux).
2. Откройте терминал в корне проекта и создайте `.env` из шаблона:
   - PowerShell: `Copy-Item .env.example .env`
   - Linux/macOS: `cp .env.example .env`
3. Для локального запуска значения из примера подходят. Для реального размещения обязательно замените `JWT_SECRET` и пароли MinIO/PostgreSQL. Секрет JWT должен содержать не менее 32 символов.
4. Выполните:

```bash
docker compose up --build
```

API: http://localhost:8080/health  
MinIO Console: http://localhost:9001 (логин `minioadmin`, пароль `minioadmin123`).  
PostgreSQL: localhost:5432, база/пользователь/пароль `marketplace`.

Остановка: `docker compose down`. С удалением данных: `docker compose down -v`.

## Миграции

При запуске Compose сервис `migrate` автоматически применяет `backend/migrations`. Для ручного применения установленным `migrate`:

```bash
migrate -path backend/migrations -database 'postgres://marketplace:marketplace@localhost:5432/marketplace?sslmode=disable' up
```

## API

Все JSON-запросы отправляйте с `Content-Type: application/json`. Для защищённых маршрутов добавляйте `Authorization: Bearer <JWT>`.

| Метод | Маршрут | Доступ | Назначение |
|---|---|---|---|
| GET | `/health` | публичный | Проверка состояния |
| POST | `/api/v1/auth/register` | публичный | Регистрация: `{"email":"user@example.com","password":"password123"}` |
| POST | `/api/v1/auth/login` | публичный | Вход, возвращает JWT |
| GET | `/api/v1/users/me` | JWT | Текущий пользователь |
| GET | `/api/v1/categories` | публичный | Категории |
| GET | `/api/v1/products?q=phone&category_id=1&min_price=100&max_price=500&limit=20&offset=0` | публичный | Поиск и фильтры |
| GET | `/api/v1/products/:id` | публичный | Карточка товара и изображения |
| POST | `/api/v1/products` | JWT | Создание товара |
| PUT | `/api/v1/products/:id` | JWT, владелец | Изменение товара |
| DELETE | `/api/v1/products/:id` | JWT, владелец | Удаление товара и его фото |
| POST | `/api/v1/products/:id/images` | JWT, владелец | Загрузка `multipart/form-data`, поле `image` |
| DELETE | `/api/v1/products/:id/images/:imageID` | JWT, владелец | Удаление фото |

Пример создания товара:

```json
{
  "title": "Смартфон",
  "description": "В хорошем состоянии",
  "price": 25000,
  "category_id": 1
}
```

## Локальная разработка без Docker

Нужны Go 1.23+, PostgreSQL и MinIO. Скопируйте `.env.example` в `.env`, измените адреса сервисов на `localhost`, экспортируйте переменные окружения и примените миграции. Затем:

```bash
cd backend
go mod tidy
go run ./cmd/api
```

## sqlc

SQL-запросы для генерации расположены в `backend/queries`, конфигурация — `sqlc.yaml`. Сгенерировать типизированный слой можно командой `sqlc generate` (нужен установленный sqlc). **Важно:** текущие HTTP-обработчики пока используют параметризованные запросы pgx напрямую; сгенерированный слой sqlc ещё не подключён к обработчикам. Это оставшаяся задача перед полной сдачей требования «pgx + sqlc».

## Структура

```text
backend/
  cmd/api/                 точка входа
  internal/config/         конфигурация через переменные окружения
  internal/db/             подключение к PostgreSQL
  internal/handler/        HTTP-маршруты и обработчики
  internal/middleware/     JWT middleware
  internal/model/          модели
  internal/storage/        MinIO
  migrations/              SQL up/down
  queries/                 запросы для sqlc
```

## Тесты и дальнейшее развитие

Запуск тестов: `cd backend && go test ./...`. В проекте есть unit-тесты валидации товара и определения MIME-сигнатур. Полный набор тестов регистрации, авторизации, прав владельца, поиска/пагинации и интеграционные тесты с PostgreSQL/MinIO ещё не реализованы. Перед сдачей проверьте сборку и запуск Compose на машине с доступом к загрузке Go-модулей. В архиве `backend/go.sum` может быть пустым: в среде подготовки не было доступа к `proxy.golang.org`; после распаковки выполните `cd backend && go mod tidy`, затем `go test ./...`.

## Безопасность и ограничения

- Пароли хранятся только в виде bcrypt-хеша.
- SQL выполняется через параметры pgx, пользовательский ввод не конкатенируется в SQL.
- Изменять и удалять товары/фото может только владелец.
- JWT secret и подключения задаются окружением.
- Для production нужно включить TLS, заменить тестовые секреты, ограничить доступ к MinIO/PostgreSQL и настроить постоянные резервные копии.
- Загрузка изображений проверяет сигнатуру содержимого, а не только расширение имени.
- При ошибке удаления объекта MinIO метаданные изображения сохраняются, чтобы операцию можно было повторить.
