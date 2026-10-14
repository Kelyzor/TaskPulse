# ==========================================
# Этап 1: Сборка бинарника (Builder)
# ==========================================
FROM golang:1.27-alpine AS build

WORKDIR /app

# Сначала копируем только файлы зависимостей (для кэширования слоев)
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь исходный код проекта
COPY . .

# Собираем статический бинарник приложения без CGO
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/taskpulse ./cmd/api/main.go

# Собираем migrate из Go-модуля, чтобы не зависеть от прямой загрузки GitHub release
RUN CGO_ENABLED=0 GOOS=linux go install -tags 'postgres' -trimpath github.com/golang-migrate/migrate/v4/cmd/migrate@v4.17.0


# ==========================================
# Этап 2: Минимальный образ для запуска (Runner)
# ==========================================
FROM alpine:latest

WORKDIR /app

# Устанавливаем минимально необходимые зависимости
RUN apk --no-cache add ca-certificates libc6-compat

# Копируем бинарники из builder stage
COPY --from=build /go/bin/migrate /usr/local/bin/migrate
COPY --from=build /app/taskpulse ./taskpulse

# Копируем миграции
COPY internal/migrations ./internal/migrations

# Открываем порт приложения
EXPOSE 8080

# Запускаем миграции и приложение
CMD ["sh", "-c", "migrate -path ./internal/migrations -database \"$DATABASE_URL\" up && ./taskpulse"]