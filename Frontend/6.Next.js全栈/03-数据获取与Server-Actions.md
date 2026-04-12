---
tags:
  - Frontend
  - Next.js
  - Server Actions
  - 数据获取
  - fetch
aliases:
  - Server Actions
  - Next数据获取
  - 表单处理
phase: 3
---

# 03 - 数据获取与 Server Actions

> **学习目标**：掌握 Next.js 中 fetch 缓存策略、Server Actions 表单处理、以及数据变更模式。

> [!info] 🔗 关联知识
> - 渲染策略 → [[02-渲染策略(SSR-SSG-ISR)|缓存与 revalidate]]
> - React Router → [[../4.React核心/05-React-Router与数据加载|loader/action]]
> - REST API → [[../5.Node.js与服务端/05-REST与GraphQL-API设计|API 设计]]

---

## 一、Server Component 数据获取

```tsx
// 在 Server Component 中直接 async/await
async function UserList() {
    // 1. 使用 fetch（自动缓存）
    const res = await fetch('https://api.example.com/users', {
        next: { revalidate: 3600 }, // ISR: 1小时重验证
    })
    const users: User[] = await res.json()
    
    return <ul>{users.map(u => <li key={u.id}>{u.name}</li>)}</ul>
}

// 2. 直接查询数据库（Server Component 特权）
import { prisma } from '@/lib/db'

async function PostList() {
    const posts = await prisma.post.findMany({
        where: { published: true },
        orderBy: { createdAt: 'desc' },
        take: 10,
    })
    return <PostGrid posts={posts} />
}
```

### fetch 缓存选项

```typescript
// 默认缓存（SSG）
fetch(url)

// 定时重验证（ISR）
fetch(url, { next: { revalidate: 60 } })

// 不缓存（SSR）
fetch(url, { cache: 'no-store' })

// 带标签的缓存（按需重验证）
fetch(url, { next: { tags: ['users'] } })
```

### 请求去重

```tsx
// 同一个渲染中，相同 URL 的 fetch 自动去重
async function Layout({ children }) {
    const user = await fetchUser() // 请求 1
    return <div><Header user={user} />{children}</div>
}

async function Page() {
    const user = await fetchUser() // 不会再次请求！自动复用
    return <Profile user={user} />
}
```

---

## 二、Server Actions

Server Actions 是运行在服务端的函数，可以直接在客户端调用：

### 2.1 定义

```typescript
// app/actions.ts
'use server'

import { revalidatePath, revalidateTag } from 'next/cache'
import { redirect } from 'next/navigation'

export async function createPost(formData: FormData) {
    const title = formData.get('title') as string
    const content = formData.get('content') as string
    
    // 验证
    if (!title || title.length < 3) {
        return { error: '标题至少 3 个字符' }
    }
    
    // 直接操作数据库
    await prisma.post.create({ data: { title, content } })
    
    // 重新验证缓存
    revalidatePath('/posts')
    revalidateTag('posts')
    
    // 重定向
    redirect('/posts')
}

export async function deletePost(id: number) {
    await prisma.post.delete({ where: { id } })
    revalidatePath('/posts')
}

export async function toggleLike(postId: number) {
    const userId = await getCurrentUserId()
    // 切换点赞状态...
    revalidateTag('posts')
}
```

### 2.2 在表单中使用

```tsx
// Server Component 表单 — 无 JS 也能工作！
import { createPost } from './actions'

export default function NewPostForm() {
    return (
        <form action={createPost}>
            <input name="title" placeholder="标题" required />
            <textarea name="content" placeholder="内容" />
            <SubmitButton />
        </form>
    )
}
```

```tsx
// Client Component — 带加载状态
'use client'
import { useFormStatus } from 'react-dom'

function SubmitButton() {
    const { pending } = useFormStatus()
    return (
        <button type="submit" disabled={pending}>
            {pending ? '发布中...' : '发布'}
        </button>
    )
}
```

### 2.3 useActionState（表单验证）

```tsx
'use client'
import { useActionState } from 'react'
import { createPost } from './actions'

function NewPostForm() {
    const [state, formAction, isPending] = useActionState(createPost, null)
    
    return (
        <form action={formAction}>
            <input name="title" />
            {state?.error && <p className="text-red-500">{state.error}</p>}
            <button disabled={isPending}>
                {isPending ? '提交中...' : '提交'}
            </button>
        </form>
    )
}
```

### 2.4 在非表单场景使用

```tsx
'use client'
import { toggleLike, deletePost } from './actions'

function PostActions({ postId }: { postId: number }) {
    return (
        <div>
            {/* 按钮触发 */}
            <button onClick={() => toggleLike(postId)}>❤️ 点赞</button>
            
            {/* 带确认 */}
            <button onClick={async () => {
                if (confirm('确定删除？')) {
                    await deletePost(postId)
                }
            }}>
                🗑 删除
            </button>
        </div>
    )
}
```

---

## 三、Route Handlers (API Routes)

```typescript
// app/api/users/route.ts
import { NextRequest, NextResponse } from 'next/server'

export async function GET(request: NextRequest) {
    const searchParams = request.nextUrl.searchParams
    const page = Number(searchParams.get('page') || '1')
    
    const users = await prisma.user.findMany({
        skip: (page - 1) * 10,
        take: 10,
    })
    
    return NextResponse.json(users)
}

export async function POST(request: NextRequest) {
    const body = await request.json()
    const user = await prisma.user.create({ data: body })
    return NextResponse.json(user, { status: 201 })
}
```

```typescript
// app/api/users/[id]/route.ts — 动态路由
export async function GET(
    request: NextRequest,
    { params }: { params: { id: string } },
) {
    const user = await prisma.user.findUnique({ where: { id: Number(params.id) } })
    if (!user) return NextResponse.json({ error: 'Not found' }, { status: 404 })
    return NextResponse.json(user)
}
```

### Server Actions vs Route Handlers

| | Server Actions | Route Handlers |
|---|---------------|----------------|
| 用途 | 数据变更（表单提交） | REST API / Webhook |
| 调用方式 | `form action` / 直接调用 | fetch('/api/...') |
| 类型安全 | ✅ 直接 import | ❌ 需要手写类型 |
| 进度反馈 | useFormStatus | 手动管理 |
| 适合 | 内部 mutations | 对外 API、第三方集成 |

---

## 四、数据变更模式

```
1. 用户提交表单
2. Server Action 执行
3. 修改数据库
4. revalidatePath / revalidateTag 清除缓存
5. Next.js 重新获取数据并更新 UI
```

### 乐观更新

```tsx
'use client'
import { useOptimistic } from 'react'

function LikeButton({ initialLikes, postId }: { initialLikes: number; postId: number }) {
    const [optimisticLikes, addOptimistic] = useOptimistic(
        initialLikes,
        (current, delta: number) => current + delta,
    )
    
    async function handleLike() {
        addOptimistic(1) // 立即更新 UI
        await toggleLike(postId) // 服务端执行
    }
    
    return <button onClick={handleLike}>❤️ {optimisticLikes}</button>
}
```

---

## 五、常见面试题

### Q1: Server Actions 和 API Routes 什么时候用哪个？

- **Server Actions**：应用内部的数据变更（表单提交、按钮操作）
- **API Routes**：对外暴露 API、webhook 回调、第三方集成

### Q2: revalidatePath 和 revalidateTag 的区别？

- `revalidatePath('/posts')` — 清除特定路径的缓存
- `revalidateTag('posts')` — 清除所有带该标签的 fetch 缓存（更灵活）

---

## 导航

⬅️ [[02-渲染策略(SSR-SSG-ISR)]] | ➡️ [[04-中间件与认证]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
