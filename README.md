# StepaBank

REST API на Go. Фронт на реакте для удобной проверки сценариев. Монорепа

## Структура

```
backend/     API (Go 1.23)
frontend/    UI (React)
docs/        описание модулей backend (см. MODULES.md)
```

## Требования

- Go 1.23+
- PostgreSQL 17
- Node.js 18+ (для frontend)
- Docker
## Запуск через Docker

```bash
docker compose up --build
```

- Frontend: http://localhost:5173
- API: http://localhost:8080

## Локальный запуск

### База данных

```bash
docker compose up -d postgres
```

### PGP-ключи для карт

```bash
cd backend
go run ./cmd/keygen
```

Содержимое `pgp_public.asc` и `pgp_private.asc` задайте в `PGP_PUBLIC_KEY` и `PGP_PRIVATE_KEY`.
Если ключи не заданы, при старте создаются временные (после перезапуска старые карты не расшифровать).

### API

```bash
cd backend
go mod download
go run ./cmd/server
```

Переменные окружения: см. [.env.example](.env.example).

### Frontend

```bash
cd frontend
npm install
npm run dev
```

## Переменные окружения

| Переменная | Назначение |
|------------|------------|
| DATABASE_URL | строка подключения PostgreSQL |
| JWT_SECRET | секрет JWT (срок 24 ч) |
| HMAC_SECRET | ключ HMAC для карт |
| PGP_PUBLIC_KEY | публичный PGP-ключ |
| PGP_PRIVATE_KEY | приватный PGP-ключ |
| SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASS | почта (без SMTP_PASS письма не отправляются) |
| BANK_RATE_MARGIN | маржа к ставке ЦБ, по умолчанию 5 |
| SCHEDULER_HOURS | интервал шедулера кредитов, по умолчанию 12 |
| LOG_LEVEL | debug, info, warn, error |
| CORS_ORIGIN | origin для frontend |

## API

### Без авторизации

| Метод | Путь | Описание |
|-------|------|----------|
| POST | /register | регистрация |
| POST | /login | вход, JWT |
| GET | /health | проверка сервиса |

### С JWT (Authorization: Bearer TOKEN)

| Метод | Путь | Описание |
|-------|------|----------|
| POST | /accounts | создать счет |
| GET | /accounts | список счетов |
| GET | /accounts/{id} | счет |
| POST | /accounts/{id}/deposit | пополнение |
| POST | /accounts/{id}/withdraw | списание |
| GET | /accounts/{id}/transactions | история |
| GET | /accounts/{id}/predict?days=30 | прогноз баланса (до 365 дней) |
| POST | /cards | выпуск карты |
| GET | /cards | список карт |
| GET | /cards/{id} | карта (маска) |
| POST | /cards/{id}/pay | оплата |
| POST | /transfer | перевод |
| POST | /credits | кредит |
| GET | /credits | список кредитов |
| GET | /credits/{id}/schedule | график платежей |
| GET | /analytics | аналитика |

## Проверка через curl

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user1","email":"user1@test.com","password":"Password1"}'

curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user1@test.com","password":"Password1"}'
```

Дальше подставьте token в заголовок `Authorization: Bearer <token>`.

Остальные запросы удобно проверить через frontend на :5173.

## Зависимости backend

gorilla/mux, lib/pq, golang-jwt/jwt/v5, logrus, golang.org/x/crypto, gomail, beevik/etree

```bash
cd backend && go mod download
```

## Сборка

```bash
cd backend && go build -o stepabank ./cmd/server
cd frontend && npm run build
```

## Безопасность

- пароли: bcrypt
- номер и срок карты: PGP (openpgp)
- CVV: bcrypt
- целостность карты: HMAC-SHA256
- API: JWT

## Интеграции

- ЦБ РФ: SOAP KeyRate (`backend/internal/service/cbr.go`)
- SMTP: уведомления об оплате (`backend/internal/service/email.go`)

## Ограничения

- валюта: только RUB
- прогноз баланса: не более 365 дней
