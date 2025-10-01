FROM golang:1.24 AS builder
	
WORKDIR /app

COPY go.mod go.sum ./
RUN GOPROXY="https://goproxy.io" go mod download
COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o server ./cmd

#============================

FROM alpine:3.21.3

WORKDIR /app

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY . .
ADD https://github.com/pressly/goose/releases/download/v3.24.3/goose_linux_x86_64 /bin/goose
RUN chmod +x /bin/goose
COPY --from=builder /app/server .

RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

CMD ["sh", "./entrypoint.sh"]