-- +goose Up

-- Начальные пользователи (пароли захешированы bcrypt cost=10)
-- admin  → password
-- user   → secret
INSERT INTO users (created_at, updated_at, username, password_hash) VALUES
    (NOW(), NOW(), 'admin', '$2a$10$oCR.zH4zqv8Sr3usx8nLduDLKl31bd6Z2i.PR1sR2K1qsfb5Vq0ai'),
    (NOW(), NOW(), 'user',  '$2a$10$krCKjGkPYsdXX1yZOvqqg.HnOcm0wYTE1hrX1hTqs0eGnJCsbNe4a')
ON CONFLICT (username) DO NOTHING;

-- Курсы
INSERT INTO courses (created_at, updated_at, title) VALUES
    (NOW(), NOW(), 'Go для начинающих'),
    (NOW(), NOW(), 'Продвинутый Go'),
    (NOW(), NOW(), 'Основы PostgreSQL'),
    (NOW(), NOW(), 'REST API на Go')
ON CONFLICT DO NOTHING;

-- Главы курса 1: Go для начинающих
INSERT INTO chapters (created_at, updated_at, course_id, title, content) VALUES
    (NOW(), NOW(), 1, 'Введение в Go',        'История языка, установка, первая программа Hello World.'),
    (NOW(), NOW(), 1, 'Типы данных',           'Базовые типы: int, float64, string, bool. Составные: array, slice, map.'),
    (NOW(), NOW(), 1, 'Управляющие конструкции','if, for, switch, defer. Отличия от других языков.'),
    (NOW(), NOW(), 1, 'Функции',               'Объявление функций, множественный возврат, variadic-параметры.'),
    (NOW(), NOW(), 1, 'Структуры и методы',    'Определение struct, методы, встраивание, интерфейсы.');

-- Главы курса 2: Продвинутый Go
INSERT INTO chapters (created_at, updated_at, course_id, title, content) VALUES
    (NOW(), NOW(), 2, 'Горутины',              'Модель конкурентности Go, создание горутин, планировщик.'),
    (NOW(), NOW(), 2, 'Каналы',                'Синхронные и буферизованные каналы, select, паттерны concurrency.'),
    (NOW(), NOW(), 2, 'Контекст',              'context.Context: отмена, таймауты, передача значений.'),
    (NOW(), NOW(), 2, 'Дженерики',             'Параметры типов, ограничения, практические примеры.');

-- Главы курса 3: Основы PostgreSQL
INSERT INTO chapters (created_at, updated_at, course_id, title, content) VALUES
    (NOW(), NOW(), 3, 'Установка и настройка', 'Установка PostgreSQL, psql, pgAdmin. Создание БД и пользователей.'),
    (NOW(), NOW(), 3, 'SQL запросы',           'SELECT, INSERT, UPDATE, DELETE. JOIN-ы: INNER, LEFT, RIGHT.'),
    (NOW(), NOW(), 3, 'Индексы',               'B-tree, Hash индексы. EXPLAIN ANALYZE. Оптимизация запросов.'),
    (NOW(), NOW(), 3, 'Транзакции',            'ACID, уровни изоляции, BEGIN/COMMIT/ROLLBACK.');

-- Главы курса 4: REST API на Go
INSERT INTO chapters (created_at, updated_at, course_id, title, content) VALUES
    (NOW(), NOW(), 4, 'HTTP-сервер',           'net/http, Gin. Маршруты, middleware, обработка запросов.'),
    (NOW(), NOW(), 4, 'JWT аутентификация',    'Access и refresh токены, HS256, хранение секретов.'),
    (NOW(), NOW(), 4, 'GORM и PostgreSQL',     'Модели, миграции через Goose, репозитории, CRUD-операции.'),
    (NOW(), NOW(), 4, 'Документация Swagger',  'Аннотации swaggo/swag, генерация docs, Swagger UI.');

-- +goose Down

DELETE FROM chapters;
DELETE FROM courses;
DELETE FROM users WHERE username IN ('admin', 'user');
