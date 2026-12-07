# AI 股灵 · 多阶段构建镜像
# 阶段1：编译（纯Go + modernc sqlite，无需CGO）
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/web ./cmd/web

# 阶段2：运行镜像
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=build /out/web /app/web
# 可选：预置默认配置模板（如无则首次启动自动生成）
EXPOSE 8800
VOLUME ["/app/data"]
HEALTHCHECK --interval=60s --timeout=5s --start-period=15s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8800/api/health >/dev/null 2>&1 || exit 1
CMD ["./web"]
