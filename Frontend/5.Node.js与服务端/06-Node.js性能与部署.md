---
tags:
  - Frontend
  - Node.js
  - 性能
  - Docker
  - PM2
  - 部署
aliases:
  - Node性能优化
  - Node部署
  - PM2
  - Docker Node
phase: 3
---

# 06 - Node.js 性能与部署

> **学习目标**：掌握 Node.js 性能优化策略、Cluster 多进程、PM2 进程管理、Docker 容器化部署。

> [!info] 🔗 关联知识
> - Node.js 运行时 → [[01-Node.js运行时与模块系统|事件循环]]
> - Go 部署对比 → Go 单二进制部署 vs Node.js 容器部署
> - 前端部署 → Nginx + CDN 静态资源

---

## 一、性能优化

### 1.1 事件循环不要阻塞

```typescript
// ❌ 阻塞事件循环
app.get('/hash', (req, res) => {
    const hash = crypto.pbkdf2Sync(password, salt, 100000, 64, 'sha512') // 同步！
    res.json({ hash: hash.toString('hex') })
})

// ✅ 异步操作
app.get('/hash', async (req, res) => {
    const hash = await new Promise((resolve, reject) => {
        crypto.pbkdf2(password, salt, 100000, 64, 'sha512', (err, key) => {
            err ? reject(err) : resolve(key)
        })
    })
    res.json({ hash: hash.toString('hex') })
})

// ✅ CPU 密集任务用 Worker Threads
import { Worker } from 'node:worker_threads'

app.get('/heavy', (req, res) => {
    const worker = new Worker('./heavy-task.js', { workerData: req.query })
    worker.on('message', (result) => res.json(result))
    worker.on('error', (err) => res.status(500).json({ error: err.message }))
})
```

### 1.2 Stream 处理大文件

```typescript
import { createReadStream } from 'node:fs'
import { pipeline } from 'node:stream/promises'
import { createGzip } from 'node:zlib'

// ❌ 读取整个文件到内存
app.get('/file', async (req, res) => {
    const data = await fs.readFile('./huge-file.csv') // 1GB 文件 → 1GB 内存
    res.send(data)
})

// ✅ 流式传输
app.get('/file', (req, res) => {
    res.setHeader('Content-Encoding', 'gzip')
    pipeline(
        createReadStream('./huge-file.csv'),
        createGzip(),
        res,
    )
})
```

### 1.3 缓存策略

```typescript
import NodeCache from 'node-cache'

const cache = new NodeCache({ stdTTL: 300 }) // 5 分钟过期

app.get('/api/popular-posts', async (req, res) => {
    const cached = cache.get('popular-posts')
    if (cached) return res.json(cached)
    
    const posts = await prisma.post.findMany({
        orderBy: { views: 'desc' },
        take: 10,
    })
    
    cache.set('popular-posts', posts)
    res.json(posts)
})
```

---

## 二、Cluster 多进程

```typescript
// cluster.ts — 利用多核 CPU
import cluster from 'node:cluster'
import { cpus } from 'node:os'

if (cluster.isPrimary) {
    const numCPUs = cpus().length
    console.log(`Primary ${process.pid} starting ${numCPUs} workers`)
    
    for (let i = 0; i < numCPUs; i++) {
        cluster.fork()
    }
    
    cluster.on('exit', (worker) => {
        console.log(`Worker ${worker.process.pid} died, restarting...`)
        cluster.fork() // 自动重启
    })
} else {
    // 每个 worker 运行独立的 Express 实例
    import('./app.js')
    console.log(`Worker ${process.pid} started`)
}
```

---

## 三、PM2 进程管理

```bash
# 安装
npm install -g pm2

# 启动（自动 cluster 模式）
pm2 start dist/index.js -i max --name my-api

# 常用命令
pm2 list           # 查看进程
pm2 logs my-api    # 查看日志
pm2 monit          # 实时监控
pm2 restart my-api # 重启
pm2 stop my-api    # 停止
pm2 delete my-api  # 删除

# 零停机重启
pm2 reload my-api
```

```javascript
// ecosystem.config.js
module.exports = {
    apps: [{
        name: 'my-api',
        script: './dist/index.js',
        instances: 'max',       // CPU 核数
        exec_mode: 'cluster',
        env: {
            NODE_ENV: 'production',
            PORT: 3000,
        },
        max_memory_restart: '1G',
        log_date_format: 'YYYY-MM-DD HH:mm:ss',
    }],
}
```

---

## 四、Docker 部署

### 4.1 Dockerfile

```dockerfile
# 多阶段构建
FROM node:20-alpine AS builder
WORKDIR /app
COPY package.json pnpm-lock.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile
COPY . .
RUN pnpm build
RUN pnpm prune --prod    # 只保留生产依赖

FROM node:20-alpine AS runner
WORKDIR /app
RUN addgroup -g 1001 -S nodejs && adduser -S nodejs -u 1001
COPY --from=builder --chown=nodejs:nodejs /app/dist ./dist
COPY --from=builder --chown=nodejs:nodejs /app/node_modules ./node_modules
COPY --from=builder --chown=nodejs:nodejs /app/package.json ./
USER nodejs
EXPOSE 3000
CMD ["node", "dist/index.js"]
```

### 4.2 docker-compose

```yaml
# docker-compose.yml
version: '3.8'
services:
  api:
    build: .
    ports:
      - "3000:3000"
    environment:
      - DATABASE_URL=postgresql://user:pass@db:5432/mydb
      - JWT_SECRET=your-secret
      - NODE_ENV=production
    depends_on:
      - db
    restart: unless-stopped

  db:
    image: postgres:16-alpine
    environment:
      - POSTGRES_USER=user
      - POSTGRES_PASSWORD=pass
      - POSTGRES_DB=mydb
    volumes:
      - pgdata:/var/lib/postgresql/data
    ports:
      - "5432:5432"

volumes:
  pgdata:
```

```bash
docker compose up -d       # 启动
docker compose logs -f api # 查看日志
docker compose down        # 停止
```

---

## 五、与 Go 部署对比

| | Node.js | Go |
|---|--------|-----|
| 构建产物 | JS 文件 + node_modules | 单个静态二进制 |
| 运行环境 | 需要 Node.js runtime | 无依赖 |
| Docker 镜像 | ~150MB (alpine) | ~10MB (scratch) |
| 进程模型 | PM2 cluster / Docker 多实例 | 单进程多 goroutine |
| 内存占用 | 较高（V8 堆） | 较低 |
| 冷启动 | ~500ms | ~10ms |
| 适合 | I/O 密集、全栈 TS | CPU 密集、高并发、微服务 |

---

## 六、常见面试题

### Q1: Node.js 如何利用多核 CPU？

- **Cluster 模块**：主进程 fork 多个工作进程，共享端口
- **Worker Threads**：在同一进程内创建线程，适合 CPU 密集计算
- **PM2**：封装了 cluster，提供进程管理、日志、监控
- **Docker 多实例**：每个容器运行一个 Node 进程，由 K8s/Nginx 负载均衡

### Q2: 如何实现零停机部署？

- PM2: `pm2 reload` 逐个重启 worker
- Docker: 滚动更新（`docker service update --update-parallelism 1`）
- K8s: Rolling Update 策略

---

## 导航

⬅️ [[05-REST与GraphQL-API设计]] | ➡️ Next.js 系列 | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
