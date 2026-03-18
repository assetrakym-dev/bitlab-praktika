# Отчёт по реализации

## Что было сделано

### 1. JWT аутентификация (эндпоинты)

Реализованы два HTTP-эндпоинта:

- `POST /auth/login` — принимает `username` и `password`, возвращает пару токенов
- `POST /auth/refresh` — принимает `refresh_token`, возвращает новую пару токенов

Токены:
- **Access Token** — срок жизни 5 минут, используется для доступа к защищённым маршрутам
- **Refresh Token** — срок жизни 168 часов (7 дней), используется только для обновления access token

Алгоритм подписи: **HS256**
Библиотека: `github.com/golang-jwt/jwt/v5`

---

### 2. GORM модель

Файл: `model/user.go`

Создана сущность `User` с полями:
- `ID`, `CreatedAt`, `UpdatedAt`, `DeletedAt` — через `gorm.Model`
- `Username` — уникальный индекс, не null
- `PasswordHash` — bcrypt-хеш пароля, не сериализуется в JSON

---

### 3. Репозиторий

Файл: `repository/user_repo.go`

Создан интерфейс `UserRepository` с методами:
- `FindByUsername(username string) (*model.User, error)` — поиск пользователя по имени
- `Create(user *model.User) error` — создание нового пользователя

Реализация использует GORM для работы с PostgreSQL.

---

### 4. Подключение к БД

Файлы: `config/config.go`, `db/db.go`

- `config.go` — читает параметры подключения из переменных окружения (`.env`)
- `db.go` — открывает соединение с PostgreSQL через GORM

Параметры из `.env`:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=praktika
JWT_SECRET=...
```

---

### 5. Goose миграция

Файл: `migrations/001_create_users.sql`

Создаёт таблицу `users` в PostgreSQL:
```sql
CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    created_at    TIMESTAMPTZ,
    updated_at    TIMESTAMPTZ,
    deleted_at    TIMESTAMPTZ,
    username      VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL
);
```

Миграции применяются автоматически при старте приложения через `goose.Up()`.

---

### 6. Seed начальных данных

Файл: `db/seed.go`

При первом запуске создаются два пользователя:

| Username | Password |
|----------|----------|
| admin    | password |
| user     | secret   |

Пароли хешируются через `bcrypt` с cost=10 перед сохранением в БД.

---

### 7. База данных

PostgreSQL запущена в Docker-контейнере:
```bash
docker run -d --name praktika-db \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=praktika \
  -p 5432:5432 \
  postgres:16
```

---

### 8. DTO-структуры

Файл: `dto/user_dto.go`

Созданы структуры для передачи данных между слоями:

| DTO | Назначение |
|-----|-----------|
| `LoginRequest` | Входные данные для логина (username, password) |
| `RegisterRequest` | Входные данные для регистрации (username, password) |
| `UserResponse` | Ответ клиенту — ID, Username, CreatedAt (без PasswordHash) |
| `TokenResponse` | Пара токенов (access_token, refresh_token, token_type) |
| `RefreshRequest` | Входные данные для обновления токена |

---

### 9. Сервис пользователей

Файл: `service/user_service.go`

Создан `UserService` с бизнес-логикой:

- `Authenticate(req LoginRequest)` — проверяет логин/пароль через bcrypt, возвращает `UserResponse`
- `Register(req RegisterRequest)` — проверяет уникальность имени, хеширует пароль, создаёт пользователя
- `GetByUsername(username)` — возвращает `UserResponse` по имени

Ошибки вынесены в именованные переменные:
- `ErrUserNotFound` — пользователь не найден
- `ErrInvalidPassword` — неверный пароль
- `ErrUserExists` — пользователь уже существует

---

### 10. Преобразование Entity ↔ DTO

Функция `toUserResponse(u *model.User) *dto.UserResponse` внутри `user_service.go`:
- Принимает GORM-модель `model.User` (Entity)
- Возвращает `dto.UserResponse` без поля `PasswordHash`

Слой Handler больше не работает с `model.User` напрямую — только через сервис и DTO.

Схема слоёв:
```
Request → Handler (DTO) → UserService → Repository → DB (Entity)
Response ← Handler (DTO) ←────────────────────────────────────
```

---

### 11. Структура проекта

```
praktika/
├── main.go                     — точка входа, запуск миграций и сервера
├── .env                        — переменные окружения
├── go.mod / go.sum             — зависимости
├── config/
│   └── config.go               — конфигурация из env
├── db/
│   ├── db.go                   — подключение GORM
│   └── seed.go                 — начальные пользователи
├── dto/
│   └── user_dto.go             — DTO структуры
├── model/
│   └── user.go                 — GORM модель User (Entity)
├── repository/
│   └── user_repo.go            — интерфейс и реализация репозитория
├── handler/
│   └── auth.go                 — HTTP-хендлеры (работает с DTO)
├── service/
│   ├── jwt.go                  — генерация и валидация JWT
│   └── user_service.go         — бизнес-логика пользователей
└── migrations/
    └── 001_create_users.sql    — создание таблицы users
```

---

### 12. Middleware обработки ошибок

Файлы: `apierror/error.go`, `middleware/error.go`

Реализован единый формат ошибок для всех ответов API:
```json
{ "error": { "code": 404, "message": "ресурс не найден" } }
```

- `apierror.APIError` — структура ошибки с полями `code` и `message`
- `apierror.Write(w, err)` — вспомогательная функция записи ошибки в ответ
- Предопределённые ошибки: `ErrNotFound` (404), `ErrInternal` (500)
- `middleware.ErrorHandler` — оборачивает `http.Handler`, перехватывает `panic` через `defer/recover` и возвращает 500

Коды ответов:
- `400` — некорректный запрос (невалидный JSON, неверный формат ID)
- `401` — неверные учётные данные
- `404` — ресурс не найден (курс, глава, маршрут)
- `500` — внутренняя ошибка сервера / паника

---

### 13. Логирование (logrus)

Файл: `logger/logger.go`

Подключён `github.com/sirupsen/logrus` для структурированного логирования:
- Уровень логирования задаётся переменной окружения `LOG_LEVEL` (debug / info / error)
- Формат: текст с временными метками
- Глобальный логгер `logger.Log` используется во всех пакетах

Уровни использования:
- `ERROR` — ошибки аутентификации, некорректные ID, ненайденные ресурсы
- `INFO` — успешный вход, обновление токенов, старт сервера
- `DEBUG` — детали запросов (ID курса, главы и т.д.)

---

### 14. Swagger документация

Файлы: `docs/` (автогенерация), аннотации в `handler/`

Подключён `github.com/swaggo/swag` для документирования API.
Документация доступна по адресу: `http://localhost:8080/swagger/index.html`

Задокументированы все 4 эндпоинта:

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/auth/login` | Аутентификация, возвращает access + refresh token |
| POST | `/auth/refresh` | Обновление пары токенов по refresh token |
| GET | `/courses/{id}` | Получение курса по ID |
| GET | `/courses/{course_id}/chapters/{chapter_id}` | Получение главы курса |

Для каждого эндпоинта описаны: параметры, тело запроса, коды ответов (200/400/401/404/500).
Поддержка Bearer-аутентификации через `@securityDefinitions.apikey`.

Генерация документации:
```bash
swag init
```

---

### 15. Unit-тесты с Testify и Mockery

Файлы: `service/*_test.go`, `handler/*_test.go`, `mocks/UserRepository.go`

#### Инструменты
- **Testify** (`github.com/stretchr/testify`) — assertions (`assert`, `require`) и mock-объекты
- **Mockery** (`github.com/vektra/mockery/v2`) — автогенерация мок-объектов из Go-интерфейсов

#### Сгенерированный мок
```bash
mockery --name=UserRepository --dir=repository --output=mocks --outpkg=mocks
```
Файл `mocks/UserRepository.go` содержит полную реализацию интерфейса `UserRepository` на основе `testify/mock`.

#### Тесты сервисов (`service/`)

**`user_service_test.go`** — 9 тестов:
- `Authenticate`: успех, неверный пароль, пользователь не найден, ошибка репозитория, проверка отсутствия PasswordHash в ответе
- `Register`: успех, пользователь уже существует
- `GetByUsername`: успех, пользователь не найден

**`jwt_test.go`** — 8 тестов:
- Генерация access и refresh токенов
- Валидация токена (успех, неверный секрет, невалидный токен)
- Проверка корректности claims (UserID, Username, ExpiresAt, IssuedAt)
- Проверка констант TTL (AccessTokenDuration = 5 мин, RefreshTokenDuration = 168 ч)

#### Тесты хендлеров (`handler/`)

**`auth_test.go`** — 9 тестов:
- `Login`: успех (проверка access/refresh token в ответе), неверный пароль, пользователь не найден, невалидный JSON
- `Refresh`: успех (реальный refresh token из логина), невалидный токен, невалидный JSON, пустой токен
- Проверка формата ответа: Content-Type, поля JSON

**`course_test.go`** — 11 тестов:
- `GetCourse`: курс найден (ID 1 и 2), курс не найден (999), некорректный ID, проверка Content-Type
- `GetChapter`: глава найдена, курс не найден, глава не найдена, некорректный ID курса, некорректный ID главы, глава из другого курса

Все 26 тестов проходят (`go test ./...`).

---

### 16. Зависимости

| Пакет | Назначение |
|-------|-----------|
| `github.com/golang-jwt/jwt/v5` | JWT токены |
| `gorm.io/gorm` | ORM для работы с БД |
| `gorm.io/driver/postgres` | Драйвер PostgreSQL для GORM |
| `github.com/pressly/goose/v3` | Миграции БД |
| `golang.org/x/crypto` | bcrypt хеширование паролей |
| `github.com/joho/godotenv` | Загрузка `.env` файла |
| `github.com/sirupsen/logrus` | Структурированное логирование |
| `github.com/swaggo/swag` | Генерация Swagger документации |
| `github.com/swaggo/http-swagger` | Swagger UI для net/http |
| `github.com/stretchr/testify` | Assertions и mock-объекты для тестов |
