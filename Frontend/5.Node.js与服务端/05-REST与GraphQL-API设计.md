---
tags:
  - Frontend
  - Node.js
  - REST
  - GraphQL
  - tRPC
  - API设计
aliases:
  - REST API
  - GraphQL
  - tRPC
  - API设计
phase: 3
---

# 05 - REST 与 GraphQL API 设计

> **学习目标**：掌握 RESTful API 最佳实践、GraphQL 核心概念、tRPC 端到端类型安全。

> [!info] 🔗 关联知识
> - Express 路由 → [[02-Express与Koa框架|路由组织]]
> - Go REST 对比 → Go RESTful API 设计
> - TS 类型安全 → [[../2.TypeScript/05-TS与框架集成|类型安全 API 层]]

---

## 一、RESTful API 最佳实践

### 1.1 URL 设计

```
✅ 好的设计                          ❌ 差的设计
GET    /api/users                    GET    /api/getUsers
GET    /api/users/123                GET    /api/getUserById?id=123
POST   /api/users                    POST   /api/createUser
PUT    /api/users/123                POST   /api/updateUser
DELETE /api/users/123                POST   /api/deleteUser
GET    /api/users/123/posts          GET    /api/getUserPosts?userId=123
```

| HTTP 方法 | 用途 | 幂等 | 请求体 |
|-----------|------|------|--------|
| GET | 获取资源 | ✅ | 无 |
| POST | 创建资源 | ❌ | 有 |
| PUT | 全量更新 | ✅ | 有 |
| PATCH | 部分更新 | ✅ | 有 |
| DELETE | 删除资源 | ✅ | 无 |

### 1.2 响应格式

```typescript
// 统一响应结构
interface ApiResponse<T> {
    code: number
    message: string
    data: T
    timestamp: number
}

// 分页响应
interface PaginatedResponse<T> {
    code: number
    message: string
    data: {
        list: T[]
        total: number
        page: number
        pageSize: number
    }
}

// 成功
res.json({ code: 200, message: 'ok', data: user, timestamp: Date.now() })

// 错误
res.status(404).json({ code: 404, message: 'User not found', data: null, timestamp: Date.now() })
```

### 1.3 状态码

| 状态码 | 含义 | 场景 |
|--------|------|------|
| 200 | OK | 成功获取/更新 |
| 201 | Created | 创建成功 |
| 204 | No Content | 删除成功 |
| 400 | Bad Request | 参数错误 |
| 401 | Unauthorized | 未认证 |
| 403 | Forbidden | 无权限 |
| 404 | Not Found | 资源不存在 |
| 409 | Conflict | 资源冲突（如邮箱已存在） |
| 422 | Unprocessable | 验证失败 |
| 429 | Too Many Requests | 限速 |
| 500 | Internal Error | 服务器错误 |

### 1.4 参数验证（Zod）

```typescript
import { z } from 'zod'

const createUserSchema = z.object({
    name: z.string().min(2).max(50),
    email: z.string().email(),
    password: z.string().min(8),
    role: z.enum(['USER', 'ADMIN']).optional().default('USER'),
})

const querySchema = z.object({
    page: z.coerce.number().int().min(1).default(1),
    pageSize: z.coerce.number().int().min(1).max(100).default(10),
    keyword: z.string().optional(),
})

// 验证中间件
function validate(schema: z.ZodSchema) {
    return (req: Request, res: Response, next: NextFunction) => {
        const result = schema.safeParse(req.body)
        if (!result.success) {
            return res.status(422).json({
                code: 422,
                message: 'Validation failed',
                data: result.error.flatten().fieldErrors,
            })
        }
        req.body = result.data
        next()
    }
}

app.post('/api/users', validate(createUserSchema), createUser)
```

---

## 二、GraphQL

### 2.1 核心概念

```
REST: 每个资源一个端点，前端可能需要多次请求
  GET /api/user/1       → { id, name, email }
  GET /api/user/1/posts → [{ id, title }, ...]
  
GraphQL: 一个端点，前端精确描述需要的数据
  POST /graphql
  query {
    user(id: 1) {
      name
      email
      posts(limit: 5) {
        title
        createdAt
      }
    }
  }
```

### 2.2 Schema 定义

```graphql
type User {
    id: ID!
    name: String!
    email: String!
    role: Role!
    posts: [Post!]!
    createdAt: DateTime!
}

type Post {
    id: ID!
    title: String!
    content: String
    published: Boolean!
    author: User!
}

enum Role {
    USER
    ADMIN
}

type Query {
    user(id: ID!): User
    users(page: Int, pageSize: Int): [User!]!
}

type Mutation {
    createUser(input: CreateUserInput!): User!
    updateUser(id: ID!, input: UpdateUserInput!): User!
    deleteUser(id: ID!): Boolean!
}

input CreateUserInput {
    name: String!
    email: String!
    password: String!
}
```

### 2.3 Resolver 实现

```typescript
const resolvers = {
    Query: {
        user: (_, { id }) => prisma.user.findUnique({ where: { id: Number(id) } }),
        users: (_, { page = 1, pageSize = 10 }) =>
            prisma.user.findMany({ skip: (page - 1) * pageSize, take: pageSize }),
    },
    Mutation: {
        createUser: async (_, { input }) => {
            const hashed = await bcrypt.hash(input.password, 10)
            return prisma.user.create({ data: { ...input, password: hashed } })
        },
    },
    User: {
        posts: (parent) => prisma.post.findMany({ where: { authorId: parent.id } }),
    },
}
```

### 2.4 REST vs GraphQL

| | REST | GraphQL |
|---|------|---------|
| 端点 | 多个（每资源一个） | 一个 `/graphql` |
| 数据获取 | 可能过多/过少 | 精确获取需要的字段 |
| 缓存 | HTTP 缓存天然支持 | 需要客户端缓存（Apollo） |
| 版本控制 | `/v1/users` `/v2/users` | Schema 演化，无需版本 |
| 学习成本 | 低 | 中等 |
| 适用场景 | 简单 CRUD、公开 API | 复杂关联数据、移动端 |

---

## 三、tRPC — 端到端类型安全

```typescript
// server/router.ts
import { initTRPC } from '@trpc/server'
import { z } from 'zod'

const t = initTRPC.create()

export const appRouter = t.router({
    user: t.router({
        list: t.procedure
            .input(z.object({ page: z.number().default(1) }))
            .query(async ({ input }) => {
                return prisma.user.findMany({ skip: (input.page - 1) * 10, take: 10 })
            }),
        
        create: t.procedure
            .input(z.object({ name: z.string(), email: z.string().email() }))
            .mutation(async ({ input }) => {
                return prisma.user.create({ data: input })
            }),
    }),
})

export type AppRouter = typeof appRouter
```

```typescript
// client — 自动获得完整类型推断！
import { createTRPCProxyClient } from '@trpc/client'
import type { AppRouter } from '../server/router'

const trpc = createTRPCProxyClient<AppRouter>({ /* ... */ })

const users = await trpc.user.list.query({ page: 1 })
// users: User[]  ← 自动推断，零手写类型！

await trpc.user.create.mutate({ name: 'Alice', email: 'a@b.com' })
// 参数有完美的类型检查
```

> **tRPC 的核心价值**：服务端定义 router → 客户端直接 import 类型 → 零 API 文档、零 codegen、零运行时类型错误。

---

## 四、常见面试题

### Q1: RESTful API 的幂等性是什么？

同一请求执行多次，结果与执行一次相同。GET/PUT/DELETE 是幂等的，POST 不是。

### Q2: GraphQL 的 N+1 问题？

查询用户列表时，每个用户的 `posts` 关联会单独查询数据库（N 次）。解决：使用 DataLoader 批量加载。

### Q3: 什么时候用 tRPC？

全栈 TypeScript 项目（前后端同仓库），不需要对外暴露 API。如果需要第三方调用，还是 REST 或 GraphQL。

---

## 导航

⬅️ [[04-认证与安全(JWT-OAuth)]] | ➡️ [[06-Node.js性能与部署]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
