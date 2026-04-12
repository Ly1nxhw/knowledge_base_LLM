---
tags:
  - Frontend
  - Node.js
  - Prisma
  - Drizzle
  - ORM
  - 数据库
aliases:
  - Prisma
  - Drizzle ORM
  - Node数据库
phase: 3
---

# 03 - 数据库操作 (Prisma / Drizzle)

> **学习目标**：掌握 Node.js 生态中主流 ORM 的使用，理解 Prisma 的 schema-first 模式和 Drizzle 的 code-first 模式。

> [!info] 🔗 关联知识
> - Express → [[02-Express与Koa框架|路由与中间件]]
> - Go 对比 → Go GORM / sqlx
> - TS 类型 → [[../2.TypeScript/02-泛型与高级类型|自动类型推断]]

---

## 一、ORM 选型

| | Prisma | Drizzle | 直接 SQL |
|---|--------|---------|---------|
| 模式 | Schema-first（.prisma 文件） | Code-first（TS 定义） | 原始 SQL |
| 类型安全 | ✅ 自动生成客户端类型 | ✅ TS 原生推断 | ❌ 需要手写 |
| 迁移 | `prisma migrate` | `drizzle-kit` | 手动 |
| 学习曲线 | 中等 | 低（接近 SQL） | 低 |
| 性能 | 中等（查询引擎开销） | 高（轻量） | 最高 |
| 适用 | 快速开发、全栈应用 | 性能敏感、Next.js | 极致控制 |

---

## 二、Prisma

### 2.1 Schema 定义

```prisma
// prisma/schema.prisma
generator client {
    provider = "prisma-client-js"
}

datasource db {
    provider = "postgresql"
    url      = env("DATABASE_URL")
}

model User {
    id        Int      @id @default(autoincrement())
    email     String   @unique
    name      String
    password  String
    role      Role     @default(USER)
    posts     Post[]
    createdAt DateTime @default(now())
    updatedAt DateTime @updatedAt

    @@map("users")
}

model Post {
    id        Int      @id @default(autoincrement())
    title     String
    content   String?
    published Boolean  @default(false)
    author    User     @relation(fields: [authorId], references: [id])
    authorId  Int
    tags      Tag[]
    createdAt DateTime @default(now())

    @@index([authorId])
    @@map("posts")
}

model Tag {
    id    Int    @id @default(autoincrement())
    name  String @unique
    posts Post[]
}

enum Role {
    USER
    ADMIN
}
```

### 2.2 CRUD 操作

```typescript
import { PrismaClient } from '@prisma/client'

const prisma = new PrismaClient()

// 创建
const user = await prisma.user.create({
    data: {
        email: 'alice@test.com',
        name: 'Alice',
        password: hashedPassword,
    },
})

// 查询（包含关联）
const userWithPosts = await prisma.user.findUnique({
    where: { id: 1 },
    include: {
        posts: {
            where: { published: true },
            orderBy: { createdAt: 'desc' },
            take: 10,
        },
    },
})

// 分页查询
const users = await prisma.user.findMany({
    where: {
        name: { contains: 'ali', mode: 'insensitive' },
        role: 'USER',
    },
    skip: (page - 1) * pageSize,
    take: pageSize,
    orderBy: { createdAt: 'desc' },
})
const total = await prisma.user.count({ where: { role: 'USER' } })

// 更新
await prisma.user.update({
    where: { id: 1 },
    data: { name: 'Alice Updated' },
})

// 删除
await prisma.user.delete({ where: { id: 1 } })

// 事务
await prisma.$transaction([
    prisma.post.deleteMany({ where: { authorId: 1 } }),
    prisma.user.delete({ where: { id: 1 } }),
])
```

### 2.3 迁移

```bash
# 创建迁移
npx prisma migrate dev --name add_user_table

# 生产环境部署
npx prisma migrate deploy

# 重置数据库
npx prisma migrate reset

# 打开数据库 GUI
npx prisma studio
```

---

## 三、Drizzle ORM

### 3.1 Schema 定义（TypeScript）

```typescript
// db/schema.ts
import { pgTable, serial, text, boolean, timestamp, integer, pgEnum } from 'drizzle-orm/pg-core'

export const roleEnum = pgEnum('role', ['USER', 'ADMIN'])

export const users = pgTable('users', {
    id: serial('id').primaryKey(),
    email: text('email').unique().notNull(),
    name: text('name').notNull(),
    password: text('password').notNull(),
    role: roleEnum('role').default('USER'),
    createdAt: timestamp('created_at').defaultNow(),
})

export const posts = pgTable('posts', {
    id: serial('id').primaryKey(),
    title: text('title').notNull(),
    content: text('content'),
    published: boolean('published').default(false),
    authorId: integer('author_id').references(() => users.id),
    createdAt: timestamp('created_at').defaultNow(),
})
```

### 3.2 CRUD 操作

```typescript
import { drizzle } from 'drizzle-orm/node-postgres'
import { eq, like, desc } from 'drizzle-orm'
import * as schema from './schema'

const db = drizzle(pool, { schema })

// 查询（接近 SQL 风格）
const allUsers = await db.select().from(schema.users)

const user = await db.select()
    .from(schema.users)
    .where(eq(schema.users.id, 1))
    .limit(1)

// 关联查询
const usersWithPosts = await db.query.users.findMany({
    with: { posts: true },
    where: like(schema.users.name, '%ali%'),
    limit: 10,
    offset: 0,
    orderBy: desc(schema.users.createdAt),
})

// 插入
await db.insert(schema.users).values({
    email: 'alice@test.com',
    name: 'Alice',
    password: hashedPassword,
})

// 更新
await db.update(schema.users)
    .set({ name: 'Alice Updated' })
    .where(eq(schema.users.id, 1))

// 删除
await db.delete(schema.users).where(eq(schema.users.id, 1))
```

---

## 四、与 Go GORM 对比

| | Prisma | Drizzle | Go GORM |
|---|--------|---------|---------|
| 定义模型 | .prisma 文件 | TS 代码 | struct + tag |
| 类型安全 | 自动生成 | TS 推断 | 反射（运行时） |
| 迁移 | 内置 CLI | drizzle-kit | AutoMigrate |
| 查询风格 | 方法链 | 接近 SQL | 方法链 |
| 性能 | 中等 | 高 | 高 |

---

## 五、常见面试题

### Q1: Prisma 的查询引擎是什么？

Prisma 有一个 Rust 编写的查询引擎，将 Prisma 查询转换为 SQL。这带来了类型安全和跨数据库兼容性，但也增加了二进制体积和一定性能开销。

### Q2: 什么时候选 Prisma，什么时候选 Drizzle？

- **Prisma**：快速原型、全栈开发、需要 Prisma Studio GUI、不熟悉 SQL
- **Drizzle**：性能敏感、熟悉 SQL、Edge Runtime（Drizzle 更轻量）、Next.js 项目

---

## 导航

⬅️ [[02-Express与Koa框架]] | ➡️ [[04-认证与安全(JWT-OAuth)]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
