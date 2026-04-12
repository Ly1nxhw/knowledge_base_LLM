---
tags:
  - Frontend
  - React
  - React Router
  - 路由
  - 数据加载
aliases:
  - React Router
  - React路由
  - loader/action
phase: 2
---

# 05 - React Router 与数据加载

> **学习目标**：掌握 React Router v6/v7 的路由配置、嵌套路由、数据加载模式（loader/action），以及与 Vue Router 的对比。

> [!info] 🔗 关联知识
> - Vue Router → [[../3.Vue3核心/04-Vue-Router路由体系|导航守卫/懒加载]]
> - React 基础 → [[01-React哲学与JSX|组件]]
> - Next.js 路由 → [[../6.Next.js全栈/01-Next.js核心概念与路由|App Router]]

---

## 一、基础路由配置

### 1.1 声明式路由

```tsx
// App.tsx
import { BrowserRouter, Routes, Route, Link, Navigate } from 'react-router-dom'

function App() {
    return (
        <BrowserRouter>
            <nav>
                <Link to="/">首页</Link>
                <Link to="/about">关于</Link>
                <Link to="/users">用户</Link>
            </nav>
            
            <Routes>
                <Route path="/" element={<Home />} />
                <Route path="/about" element={<About />} />
                <Route path="/users" element={<UserList />} />
                <Route path="/users/:id" element={<UserDetail />} />
                <Route path="/login" element={<Login />} />
                <Route path="*" element={<NotFound />} />
            </Routes>
        </BrowserRouter>
    )
}
```

### 1.2 获取路由参数

```tsx
import { useParams, useSearchParams, useNavigate, useLocation } from 'react-router-dom'

function UserDetail() {
    // 动态参数：/users/:id
    const { id } = useParams<{ id: string }>()
    
    // 查询参数：/users?page=1&q=alice
    const [searchParams, setSearchParams] = useSearchParams()
    const page = searchParams.get('page') || '1'
    
    // 编程式导航
    const navigate = useNavigate()
    const goBack = () => navigate(-1)
    const goHome = () => navigate('/', { replace: true })
    
    // 当前位置信息
    const location = useLocation()
    // location.pathname, location.search, location.state
    
    return <div>User {id}</div>
}
```

---

## 二、嵌套路由与 Layout

```tsx
// 嵌套路由 = 共享布局
function App() {
    return (
        <Routes>
            {/* 公共布局 */}
            <Route element={<MainLayout />}>
                <Route path="/" element={<Home />} />
                <Route path="/about" element={<About />} />
            </Route>
            
            {/* 后台布局 */}
            <Route element={<AdminLayout />}>
                <Route path="/admin" element={<Dashboard />} />
                <Route path="/admin/users" element={<AdminUsers />} />
                <Route path="/admin/settings" element={<AdminSettings />} />
            </Route>
            
            {/* 无布局 */}
            <Route path="/login" element={<Login />} />
        </Routes>
    )
}

// Layout 组件
function MainLayout() {
    return (
        <div>
            <Header />
            <main>
                <Outlet />  {/* 子路由在这里渲染，等价于 Vue 的 <router-view> */}
            </main>
            <Footer />
        </div>
    )
}
```

---

## 三、路由守卫（权限控制）

```tsx
// React 没有内置导航守卫，用组件包裹实现
function ProtectedRoute({ children }: { children: React.ReactNode }) {
    const { user } = useUserStore()
    const location = useLocation()
    
    if (!user) {
        // 重定向到登录页，保存原始路径
        return <Navigate to="/login" state={{ from: location }} replace />
    }
    
    return <>{children}</>
}

// 使用
<Route path="/admin" element={
    <ProtectedRoute>
        <AdminLayout />
    </ProtectedRoute>
}>
    <Route index element={<Dashboard />} />
</Route>

// 登录后跳回原始页面
function Login() {
    const navigate = useNavigate()
    const location = useLocation()
    const from = (location.state as any)?.from?.pathname || '/'
    
    async function handleLogin(data: LoginData) {
        await login(data)
        navigate(from, { replace: true })
    }
    return <LoginForm onSubmit={handleLogin} />
}
```

---

## 四、Data Router — loader/action 模式

React Router v6.4+ 引入了类似 Remix 的数据加载模式：

### 4.1 路由配置

```tsx
import { createBrowserRouter, RouterProvider } from 'react-router-dom'

const router = createBrowserRouter([
    {
        path: '/',
        element: <MainLayout />,
        children: [
            {
                index: true,
                element: <Home />,
            },
            {
                path: 'users',
                element: <UserList />,
                loader: async () => {
                    const res = await fetch('/api/users')
                    if (!res.ok) throw new Response('Not Found', { status: 404 })
                    return res.json()
                },
            },
            {
                path: 'users/:id',
                element: <UserDetail />,
                loader: async ({ params }) => {
                    const res = await fetch(`/api/users/${params.id}`)
                    return res.json()
                },
                action: async ({ request, params }) => {
                    const formData = await request.formData()
                    await updateUser(params.id!, Object.fromEntries(formData))
                    return { ok: true }
                },
            },
        ],
    },
])

function App() {
    return <RouterProvider router={router} />
}
```

### 4.2 使用 loader 数据

```tsx
import { useLoaderData } from 'react-router-dom'

function UserList() {
    // loader 返回的数据，路由切换时自动加载
    const users = useLoaderData() as User[]
    
    return (
        <ul>
            {users.map(user => (
                <li key={user.id}>
                    <Link to={`/users/${user.id}`}>{user.name}</Link>
                </li>
            ))}
        </ul>
    )
}
```

### 4.3 使用 action 提交

```tsx
import { Form, useActionData, useNavigation } from 'react-router-dom'

function UserDetail() {
    const user = useLoaderData() as User
    const actionData = useActionData() as { ok: boolean } | undefined
    const navigation = useNavigation()
    const isSubmitting = navigation.state === 'submitting'
    
    return (
        <Form method="post">
            <input name="name" defaultValue={user.name} />
            <input name="email" defaultValue={user.email} />
            <button type="submit" disabled={isSubmitting}>
                {isSubmitting ? '保存中...' : '保存'}
            </button>
            {actionData?.ok && <p>保存成功 ✅</p>}
        </Form>
    )
}
```

---

## 五、React Router vs Vue Router

| 方面 | React Router v6 | Vue Router v4 |
|------|-----------------|---------------|
| 配置方式 | JSX 声明 / createBrowserRouter | JS 对象数组 |
| 嵌套路由 | `<Outlet />` | `<router-view />` |
| 导航守卫 | 组件包裹（ProtectedRoute） | beforeEach / beforeEnter |
| 懒加载 | `React.lazy()` + `<Suspense>` | `() => import()` |
| 数据加载 | loader/action（v6.4+） | 需手动在 beforeEnter 中实现 |
| 类型安全 | 泛型 `useParams<T>()` | typed routes（实验性） |

---

## 六、懒加载路由

```tsx
import { lazy, Suspense } from 'react'

const UserList = lazy(() => import('./pages/UserList'))
const UserDetail = lazy(() => import('./pages/UserDetail'))

function App() {
    return (
        <Suspense fallback={<div>Loading...</div>}>
            <Routes>
                <Route path="/users" element={<UserList />} />
                <Route path="/users/:id" element={<UserDetail />} />
            </Routes>
        </Suspense>
    )
}
```

---

## 七、常见面试题

### Q1: React Router 的 hash 模式和 history 模式？

- `BrowserRouter` = history 模式（`/about`）
- `HashRouter` = hash 模式（`/#/about`）
- 区别与 Vue Router 完全一致

### Q2: loader 模式的优势？

数据在路由切换时**并行加载**（不需要等组件渲染后才 fetch），消除了"渲染 → 请求 → loading → 渲染"的瀑布流。

### Q3: 如何实现路由过渡动画？

配合 `framer-motion` 或 `react-transition-group`，在 `<Outlet>` 外层包裹动画组件。

---

## 导航

⬅️ [[04-React状态管理]] | ➡️ [[06-React性能优化与测试]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
