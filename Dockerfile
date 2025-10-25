# Этап сборки
FROM golang:1.21-alpine AS builder

# Устанавливаем зависимости для SQLite
RUN apk add --no-cache gcc musl-dev

# Создаем рабочую директорию
WORKDIR /app

# Копируем файлы модулей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN go build -o todo-app main.go

# Финальный этап
FROM alpine:latest

# Устанавливаем зависимости для SQLite
RUN apk add --no-cache sqlite

# Создаем пользователя для безопасности
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Создаем рабочую директорию
WORKDIR /app

# Копируем бинарник из этапа сборки
COPY --from=builder /app/todo-app .
COPY --from=builder /app/web ./web

# Создаем директорию для базы данных
RUN mkdir -p /app/data && chown -R appuser:appgroup /app

# Переключаемся на непривилегированного пользователя
USER appuser

# Открываем порт
EXPOSE 7540

# Переменные окружения по умолчанию
ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/data/scheduler.db
ENV TODO_PASSWORD=""
ENV TODO_JWT_SECRET=todo-app-secret-key

# Запускаем приложение
CMD ["./todo-app"]
