# syntax=docker/dockerfile:1
# 非正常学习 多阶段构建：Node 构建前端 -> Go 构建后端 -> Alpine 运行时
# 构建（在项目根目录）：docker compose -f deploy/docker-compose.yml up -d --build
# 可选构建参数：--build-arg NPM_REGISTRY=https://registry.npmmirror.com（国内加速 npm 依赖）
#               --build-arg GOPROXY=https://goproxy.cn,direct（国内加速 Go 模块下载）

ARG NODE_IMAGE=node:22-alpine
ARG GO_IMAGE=golang:1.27-alpine
ARG RUNTIME_IMAGE=alpine:3.20

# ---------- 1) 构建前端（含 public/downloads/studyhub-app.apk 一并进入 dist） ----------
FROM ${NODE_IMAGE} AS web
ARG NPM_REGISTRY=https://registry.npmjs.org
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm config set registry "$NPM_REGISTRY" && (npm ci --no-audit --no-fund || npm install --no-audit --no-fund)
COPY web/ ./
RUN npm run build

# ---------- 2) 构建后端（content 与 media 会被 embed 进二进制） ----------
# SQLite 驱动 modernc.org/sqlite 是纯 Go 的，不需要 CGO / gcc，Alpine 与交叉编译都可用。
FROM ${GO_IMAGE} AS server
ENV GOTOOLCHAIN=auto
ARG GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/studyhub-server .

# ---------- 3) 运行时镜像 ----------
FROM ${RUNTIME_IMAGE}
RUN apk add --no-cache ca-certificates tzdata wget
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=server /out/studyhub-server ./studyhub-server
COPY --from=web /src/web/dist ./web/dist
RUN mkdir -p /app/data
VOLUME ["/app/data"]
EXPOSE 18090
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:18090/api/health >/dev/null 2>&1 || exit 1
# -data 传旧版 store.json 路径也可以：首次启动会自动迁移成同目录的 store.db
CMD ["./studyhub-server", "-addr", ":18090", "-web", "web/dist", "-data", "/app/data/store.db"]
