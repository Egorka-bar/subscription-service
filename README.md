# Subscription Service API

Сервис для управления подписками пользователей с REST API.  
Реализует полный набор операций CRUDL (создание, чтение списка, чтение одной записи, обновление, удаление) и агрегацию стоимости подписок за выбранный период с фильтрацией по пользователю и названию сервиса.

**Техническое задание**: Junior Golang Developer (Effective Mobile)

## Основные возможности

- Создание подписки (`POST /subscriptions`)
- Получение списка подписок (с фильтрацией по `user_id` и `service_name`) (`GET /subscriptions`)
- Получение одной подписки по ID (`GET /subscriptions/{id}`)
- Обновление подписки (`PUT /subscriptions/{id}`)
- Удаление подписки (`DELETE /subscriptions/{id}`)
- Подсчёт суммарной стоимости всех подписок за выбранный период (с фильтрацией) (`GET /subscriptions/total`)

## Технологии

- **Go** 1.21
- **PostgreSQL** 15
- **Docker & Docker Compose**
- **gorilla/mux** – HTTP路由器
- **lib/pq** – драйвер PostgreSQL
- **google/uuid** – генерация UUID
- **joho/godotenv** – работа с .env
- **swaggo/swag** – OpenAPI (Swagger) документация

## Быстрый старт (Docker Compose)

bash
# Склонируйте репозиторий
git clone https://github.com/Egorka-bar/subscription-service.git
cd subscription-service

# Запустите сервис и базу данных
docker-compose up --buildst:8080