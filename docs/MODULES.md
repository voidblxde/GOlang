# Модули backend

## internal/models

Структуры данных и JSON-теги. Валидация входных полей. bcrypt для паролей и CVV.

## internal/repository

SQL-запросы с параметрами `$1`, `$2`. Обработка ошибок БД, транзакции, `FOR UPDATE` для счетов.

| Файл | Таблицы |
|------|---------|
| user.go | users |
| account.go | accounts, transactions |
| card.go | cards |
| credit.go | credits, payment_schedules |

## internal/service

| Файл | Назначение |
|------|------------|
| auth.go | регистрация, login, JWT |
| account.go | счета, пополнение, списание |
| transfer.go | переводы |
| card.go | карты, Luhn, PGP, HMAC |
| credit.go | кредиты, аннуитет, штрафы |
| cbr.go | SOAP ЦБ РФ |
| email.go | SMTP |
| analytics.go | аналитика, прогноз |
| scheduler.go | списание по кредитам |
| logger.go | logrus |

## internal/crypto

PGP (openpgp), HMAC-SHA256, генерация номера карты (Luhn).

## internal/handler

HTTP: JSON, коды ответов, вызов сервисов.

## internal/middleware

JWT, CORS, логирование.

## internal/router

Публичные и защищенные маршруты (gorilla/mux).

## migrations

- 001_init.sql: схема БД
- 002_cards_pgp_text.sql: колонки карт (TEXT для PGP)

## cmd/server

Точка входа API.

## cmd/keygen

Генерация PGP-ключей для env.
