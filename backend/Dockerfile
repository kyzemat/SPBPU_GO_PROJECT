# === Этап сборки ===
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Копируем файлы зависимостей из папки backend
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь исходный код из backend
COPY . .

# Компилируем; бинарник кладём в /app/main
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/main .

# === Финальный этап ===
FROM scratch

WORKDIR /app

# Копируем бинарник из этапа сборки
COPY --from=builder /app/main .
COPY --from=builder /app/games.txt .
EXPOSE 8080
CMD ["/app/main"]