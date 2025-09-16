FROM golang:1.24.0 AS builder

WORKDIR /app


RUN apt-get update && \
    apt-get install -y --no-install-recommends \
      ca-certificates build-essential gcc pkg-config libsqlite3-dev && \
    rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./

RUN go mod download

COPY . .


RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -a -o /app/main .

FROM ubuntu:latest

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 && \
    rm -rf /var/lib/apt/lists/*


RUN groupadd -g 1001 appgroup && \
    useradd -u 1001 -g appgroup -m -s /usr/sbin/nologin appuser

WORKDIR /app

COPY --from=builder /app/main ./
COPY --from=builder /app/web ./web


RUN mkdir -p /data && chown -R appuser:appgroup /app /data

USER appuser

EXPOSE 8080


ENV TODO_PORT=8080 \
    TODO_DBFILE=/data/scheduler.db \
    TODO_PASSWORD="" \
    DB_FILE=/data/scheduler.db

VOLUME ["/data"]

CMD ["./main"]
