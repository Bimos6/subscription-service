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
<h3>📋 API Endpoints</h3>

<table>
  <thead>
    <tr>
      <th>Метод</th>
      <th>Endpoint</th>
      <th>Описание</th>
      <th>Параметры</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>POST</code></td>
      <td><code>/api/subscriptions</code></td>
      <td>Создать новую подписку</td>
      <td>Body: service_name, price, user_id, start_date, end_date (опционально)</td>
    </tr>
    <tr>
      <td><code>GET</code></td>
      <td><code>/api/subscriptions</code></td>
      <td>Получить список подписок</td>
      <td>Query: limit, offset</td>
    </tr>
    <tr>
      <td><code>GET</code></td>
      <td><code>/api/subscriptions/{id}</code></td>
      <td>Получить подписку по ID</td>
      <td>Path: id (UUID)</td>
    </tr>
    <tr>
      <td><code>PUT</code></td>
      <td><code>/api/subscriptions/{id}</code></td>
      <td>Обновить подписку</td>
      <td>Path: id + Body: поля для обновления</td>
    </tr>
    <tr>
      <td><code>DELETE</code></td>
      <td><code>/api/subscriptions/{id}</code></td>
      <td>Удалить подписку</td>
      <td>Path: id (UUID)</td>
    </tr>
  </tbody>
</table>

<h4>💰 Подсчёт стоимости</h4>

<table>
  <thead>
    <tr>
      <th>Метод</th>
      <th>Endpoint</th>
      <th>Описание</th>
      <th>Параметры</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>GET</code></td>
      <td><code>/api/subscriptions/total-cost</code></td>
      <td>Общая стоимость за период</td>
      <td><code>start_month</code> (MM-YYYY), <code>end_month</code> (MM-YYYY)</td>
    </tr>
    <tr>
      <td><code>GET</code></td>
      <td><code>/api/subscriptions/total-cost</code></td>
      <td>С фильтром по пользователю</td>
      <td><code>user_id</code> (UUID), <code>start_month</code>, <code>end_month</code></td>
    </tr>
    <tr>
      <td><code>GET</code></td>
      <td><code>/api/subscriptions/total-cost</code></td>
      <td>С фильтром по сервису</td>
      <td><code>service_name</code>, <code>start_month</code>, <code>end_month</code></td>
    </tr>
  </tbody>
</table>

<h4>📦 Примеры тела запроса</h4>

<details>
<summary>Создание подписки</summary>

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025",
  "end_date": "12-2025"
}
```
</details>

### 📝 Swagger

```bash
http://localhost:8080/swagger/
```
