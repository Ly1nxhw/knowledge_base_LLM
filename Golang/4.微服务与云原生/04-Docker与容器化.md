---
tags:
  - golang
  - 微服务
  - Docker
  - 容器化
  - Dockerfile
aliases:
  - Docker与容器化
  - Go Docker
  - Docker 容器化
  - Dockerfile
phase: 3
---

# 04 - Docker 与容器化

> **学习目标**：掌握 Docker 核心概念、Go 应用容器化最佳实践、多阶段构建。

> [!info] 🔗 关联知识
> - 微服务部署 → [[01-微服务架构设计|独立部署]]
> - K8s 编排 → [[05-Kubernetes基础]]
> - 构建优化 → [[05-性能优化与Profiling|二进制大小]]
> - 健康检查 → [[01-微服务架构设计|healthz/readyz]]
> - 优雅关闭 → [[05-并发设计模式|Graceful Shutdown]]

---

## 一、Docker 核心概念

```
镜像 (Image)          容器 (Container)         仓库 (Registry)
┌───────────────┐    ┌───────────────┐       ┌───────────────┐
│ 只读模板       │    │ 镜像的运行实例  │       │ 镜像存储/分发  │
│ 层叠文件系统   │──▶ │ 可读写层       │       │ Docker Hub    │
│ Dockerfile 构建│    │ 独立网络/存储   │       │ 私有仓库       │
└───────────────┘    └───────────────┘       └───────────────┘
```

### 常用命令

```bash
# 构建镜像
docker build -t myapp:v1 .

# 运行容器
docker run -d -p 8080:8080 --name myapp myapp:v1

# 查看
docker ps                  # 运行中的容器
docker images              # 本地镜像
docker logs myapp          # 查看日志
docker exec -it myapp sh   # 进入容器

# 清理
docker stop myapp
docker rm myapp
docker rmi myapp:v1
```

---

## 二、Go 应用 Dockerfile

### 2.1 多阶段构建（推荐）

```dockerfile
# ===== 阶段1: 构建 =====
FROM golang:1.22-alpine AS builder

WORKDIR /app

# 先复制依赖文件，利用缓存层
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/server

# ===== 阶段2: 运行 =====
FROM alpine:3.19

# 安全：非 root 用户
RUN adduser -D -u 1000 appuser

# 时区和证书
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/configs ./configs

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/healthz || exit 1

ENTRYPOINT ["./server"]
```

### 2.2 构建优化

```dockerfile
# 关键优化点:
# 1. CGO_ENABLED=0    → 静态编译，不依赖 C 库
# 2. -ldflags="-s -w" → 去掉调试信息，减小体积
# 3. 多阶段构建       → 最终镜像只有二进制，无 Go 工具链
# 4. alpine 基础镜像  → ~5MB vs ubuntu ~75MB
# 5. 层缓存          → go.mod 单独 COPY，依赖不变不重新下载

# 更极致：使用 scratch (空镜像)
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/server /server
ENTRYPOINT ["/server"]
# 最终镜像可能只有 10-20MB
```

### 2.3 镜像大小对比

| 基础镜像 | 大小 | Go 应用总大小 |
|---------|------|-------------|
| golang:1.22 | ~800MB | ~820MB |
| golang:1.22-alpine | ~250MB | ~270MB |
| alpine:3.19 (多阶段) | ~5MB | ~25MB |
| scratch (多阶段) | 0MB | ~15MB |
| distroless (多阶段) | ~2MB | ~17MB |

---

## 三、Docker Compose

```yaml
# docker-compose.yml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=postgres
      - REDIS_HOST=redis
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_started
    restart: unless-stopped

  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: myapp
      POSTGRES_USER: root
      POSTGRES_PASSWORD: secret
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U root"]
      interval: 5s
      timeout: 3s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

volumes:
  postgres_data:
```

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f app

# 停止
docker-compose down

# 停止并删除数据
docker-compose down -v
```

---

## 四、.dockerignore

```
# .dockerignore
.git
.gitignore
*.md
LICENSE
Makefile
.env
.vscode
tmp/
vendor/
*_test.go
```

---

## 五、关键要点总结

| 要点 | 描述 |
|------|------|
| 多阶段构建 | 构建阶段 + 运行阶段，最终镜像极小 |
| CGO_ENABLED=0 | 静态编译，无外部依赖 |
| alpine/scratch | 最小基础镜像 |
| 非 root 用户 | 安全最佳实践 |
| HEALTHCHECK | 容器健康检查 |
| Docker Compose | 本地多服务编排 |

---

## 导航

⬅️ 上一篇 [[03-消息队列]] ｜ ➡️ 下一篇 [[05-Kubernetes基础]] ｜ 🏠 [[Golang README|Go 学习路线图]]
