FROM golang:1.23 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/chat/main.go

FROM alpine:3.21.3

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/configs ./configs

CMD ["./server"]
