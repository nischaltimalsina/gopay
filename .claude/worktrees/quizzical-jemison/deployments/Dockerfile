FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /gopay-server ./cmd/server/

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /gopay-server /usr/local/bin/gopay-server

EXPOSE 8080

ENTRYPOINT ["gopay-server"]
