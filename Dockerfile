# syntax=docker/dockerfile:1.7

############################
# Stage 1: builder
############################
FROM golang:1.26-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux

WORKDIR /src

# 仅拷贝 go.mod/go.sum 利用 layer 缓存
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 编译为静态二进制
RUN go build -trimpath -ldflags="-s -w" -o /out/app .

############################
# Stage 2: runtime
############################
FROM alpine:3.23

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/app /app/app
COPY manifest /app/manifest

USER app

EXPOSE 8080

ENTRYPOINT ["/app/app"]
CMD ["main"]
