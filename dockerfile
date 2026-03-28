FROM golang:1.25-alpine

WORKDIR /app

# зависимости
COPY go.mod go.sum ./
RUN go mod download

# код
COPY . .

# билд
RUN go build -o app ./cmd/app

# запуск
CMD ["./app"]