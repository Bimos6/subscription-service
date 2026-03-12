# Subscription Service

REST API сервис для управления подписками пользователей. Позволяет создавать, читать, обновлять, удалять подписки и подсчитывать суммарную стоимость за период.

## 🚀 Технологии

- Go 1.25
- Gin Web Framework
- GORM
- PostgreSQL
- Docker & Docker Compose

## 📋 Требования

- Docker и Docker Compose
- Make (опционально)

## 🏃‍♂️ Быстрый старт

### 1. Клонировать репозиторий

```bash
git clone https://github.com/Bimos6/subscription-service.git
cd subscription-service
```

### 2. Запустить через Docker Compose

```bash
docker compose up --build
```

Сервис будет доступен по адресу: http://localhost:8080

### 📚 API Endpoints