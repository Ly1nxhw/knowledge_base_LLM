---
tags:
  - Frontend
  - Node.js
  - Express
  - Koa
  - 中间件
aliases:
  - Express框架
  - Koa框架
  - Node.js中间件
phase: 3
---

# 02 - Express 与 Koa 框架

> **学习目标**：掌握 Express/Koa 的中间件模型、路由设计、错误处理，与 Go Gin 框架对比。

> [!info] 🔗 关联知识
> - Node.js 基础 → [[01-Node.js运行时与模块系统]]
> - Go Gin 对比 → Go 中间件链模式
> - API 设计 → [[05-REST与GraphQL-API设计]]

---

## 一、Express 基础

### 1.1 最小应用

```typescript
import express from 'express'

const app = express()

// 解析 JSON body
app.use(express.json())

// 路由
app.get('/api/users', (req, res) => {
    res.json([{ id: 1, name: 'Alice' }])
})

app.post('/api/users', (req, res) => {
    const { name, email } = req.body
    res.status(201).json({ id: Date.now(), name, email })
})

app.listen(3000, () => console.log('Server running on :3000'))
```

### 1.2 中间件模型

```
Express 中间件 = 洋葱模型（线性）

请求 → [cors] → [json解析] → [日志] → [认证] → [路由处理] → 响应
```

```typescript
// 自定义中间件
function logger(req: Request, res: Response, next: NextFunction) {
    const start = Date.now()
    console.log(`→ ${req.method} ${req.url}`)
    
    res.on('finish', () => {
        console.log(`← ${res.statusCode} ${Date.now() - start}ms`)
    })
    
    next() // 调用下一个中间件
}

// 认证中间件
function auth(req: Request, res: Response, next: NextFunction) {
    const token = req.headers.authorization?.replace('Bearer ', '')
    if (!token) return res.status(401).json({ error: 'Unauthorized' })
    
    try {
        req.user = jwt.verify(token, SECRET) as UserPayload
        next()
    } catch {
        res.status(401).json({ error: 'Invalid token' })
    }
}

// 使用
app.use(logger)                  // 全局中间件
app.get('/api/profile', auth, (req, res) => {  // 路由级中间件
    res.json(req.user)
})
```

### 1.3 路由组织

```typescript
// routes/users.ts
import { Router } from 'express'

const router = Router()

router.get('/', listUsers)
router.get('/:id', getUserById)
router.post('/', auth, createUser)
router.put('/:id', auth, updateUser)
router.delete('/:id', auth, adminOnly, deleteUser)

export default router

// app.ts
import userRoutes from './routes/users'
app.use('/api/users', userRoutes)
```

### 1.4 错误处理

```typescript
// 错误处理中间件（4 个参数）
app.use((err: Error, req: Request, res: Response, next: NextFunction) => {
    console.error(err.stack)
    
    if (err instanceof ValidationError) {
        return res.status(400).json({ error: err.message })
    }
    if (err instanceof NotFoundError) {
        return res.status(404).json({ error: err.message })
    }
    
    res.status(500).json({ error: 'Internal Server Error' })
})

// 异步错误需要手动 catch
app.get('/api/users', async (req, res, next) => {
    try {
        const users = await db.user.findMany()
        res.json(users)
    } catch (err) {
        next(err) // 传给错误处理中间件
    }
})

// 或用 express-async-errors 自动 catch
import 'express-async-errors'
app.get('/api/users', async (req, res) => {
    const users = await db.user.findMany() // 抛错自动进入错误中间件
    res.json(users)
})
```

---

## 二、Koa — 更现代的选择

```typescript
import Koa from 'koa'
import Router from '@koa/router'
import bodyParser from 'koa-bodyparser'

const app = new Koa()
const router = new Router()

// Koa 中间件 = 真正的洋葱模型（async/await）
app.use(async (ctx, next) => {
    const start = Date.now()
    await next()  // 等待下游中间件执行完
    const ms = Date.now() - start
    console.log(`${ctx.method} ${ctx.url} - ${ms}ms`)
})

app.use(bodyParser())

router.get('/api/users', async (ctx) => {
    ctx.body = [{ id: 1, name: 'Alice' }]
})

app.use(router.routes())
app.listen(3000)
```

### Express vs Koa

| | Express | Koa |
|---|--------|-----|
| 中间件 | 回调 (req, res, next) | async/await |
| 洋葱模型 | 线性（难以做后置处理） | 真正洋葱（await next() 前后） |
| 内置功能 | 路由、静态文件 | 极简（需要插件） |
| 错误处理 | 手动 try/catch + next(err) | 自动 catch async 错误 |
| 生态 | 最大 | 较小 |

---

## 三、与 Go Gin 对比

| | Express/Koa | Go Gin |
|---|------------|--------|
| 语言 | JavaScript/TypeScript | Go |
| 中间件签名 | `(req, res, next)` | `func(c *gin.Context)` |
| 路由分组 | `Router()` + `app.use(prefix)` | `r.Group("/api")` |
| JSON 响应 | `res.json(data)` | `c.JSON(200, data)` |
| 请求解析 | `req.body` (需中间件) | `c.ShouldBindJSON(&obj)` |
| 并发 | 单线程事件循环 | 多 goroutine |
| 性能 | 中等 | 高 |
| 类型安全 | TS 可选 | 编译期强制 |

```go
// Go Gin 等价代码
r := gin.Default()
r.GET("/api/users", func(c *gin.Context) {
    c.JSON(200, []User{{ID: 1, Name: "Alice"}})
})
r.Run(":3000")
```

---

## 四、常见面试题

### Q1: Express 中间件的执行顺序？

按 `app.use()` / `app.get()` 的**注册顺序**执行。每个中间件必须调用 `next()` 否则请求挂起。错误中间件放在最后。

### Q2: Koa 的洋葱模型是什么？

```
请求 → A(before) → B(before) → C(handler) → B(after) → A(after) → 响应

async function A(ctx, next) {
    console.log('A before')
    await next()           // 进入 B
    console.log('A after')
}
```

### Q3: Node.js 什么时候不适合？

CPU 密集型任务（图片处理、加密运算、大量计算），因为会阻塞事件循环。解决方案：Worker Threads、子进程、或用 Go/Rust 处理。

---

## 导航

⬅️ [[01-Node.js运行时与模块系统]] | ➡️ [[03-数据库操作(Prisma-Drizzle)]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
