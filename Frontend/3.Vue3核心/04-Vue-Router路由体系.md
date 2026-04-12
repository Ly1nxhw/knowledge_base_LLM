---
tags:
  - Frontend
  - Vue3
  - VueRouter
  - SPA
  - 路由
aliases:
  - Vue-Router路由体系
  - Vue Router
  - 前端路由
  - 导航守卫
phase: 2
---

# 04 - Vue-Router 路由体系

> **学习目标**：理解单页应用 (SPA) 的路由原理，掌握 Vue Router 的配置、动态路由、导航守卫与懒加载。

> [!info] 🔗 关联知识
> - 组件系统 → [[02-组件化思想与组合式API|组件定义]]
> - 认证鉴权 → [[03-组件通信与Pinia状态管理|Pinia 用户状态]]
> - 后端路由对比 → [[02-RESTful-API设计|Go 路由匹配]]
> - 中间件对比 → [[03-中间件模式|Go 导航守卫≈中间件]]

---

## 一、什么是 SPA 路由？

### 1.1 传统多页应用 vs SPA

```
传统多页 (MPA):                    单页应用 (SPA):
点击链接 → 浏览器向服务器请求新页面    点击链接 → JS 拦截，不刷新页面
         → 整个页面重新加载                    → 只替换页面中间的内容区
         → 白屏闪烁                            → 丝滑切换，无白屏

/home   → 服务器返回 home.html       /home   → Vue 切换到 Home 组件
/about  → 服务器返回 about.html      /about  → Vue 切换到 About 组件
                                     实际上始终只有一个 index.html
```

### 1.2 原理：URL 变了但不刷新

```
两种模式：

1. Hash 模式:  http://example.com/#/about
   - # 后面的内容变化不会触发页面刷新
   - 兼容性好，但 URL 带 # 不好看

2. History 模式:  http://example.com/about
   - 用 HTML5 History API (pushState)
   - URL 干净好看
   - 需要后端配合（所有路由都返回 index.html）
```

---

## 二、基础配置

### 2.1 安装与创建路由

```typescript
// router/index.ts
import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

// 路由表（类似 Go 的路由注册）
const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/Home.vue'),  // 懒加载
  },
  {
    path: '/about',
    name: 'About',
    component: () => import('@/views/About.vue'),
  },
  {
    path: '/users/:id',     // 动态路由参数
    name: 'UserDetail',
    component: () => import('@/views/UserDetail.vue'),
  },
  {
    path: '/:pathMatch(.*)*',  // 404 兜底
    name: 'NotFound',
    component: () => import('@/views/NotFound.vue'),
  },
]

const router = createRouter({
  history: createWebHistory(),  // History 模式
  routes,
})

export default router
```

### 2.2 在 main.ts 中挂载

```typescript
// main.ts
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'

const app = createApp(App)
app.use(createPinia())  // 状态管理
app.use(router)         // 路由
app.mount('#app')
```

### 2.3 在模板中使用

```vue
<!-- App.vue -->
<template>
  <nav>
    <!-- router-link：不刷新页面的超链接 -->
    <router-link to="/">首页</router-link>
    <router-link to="/about">关于</router-link>
    <router-link :to="{ name: 'UserDetail', params: { id: 1 } }">
      用户1
    </router-link>
  </nav>
  
  <!-- router-view：当前路由匹配到的组件渲染在这里 -->
  <router-view />
</template>
```

---

## 三、动态路由与参数

```vue
<!-- views/UserDetail.vue -->
<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { watch } from 'vue'

const route = useRoute()    // 获取当前路由信息（只读）
const router = useRouter()  // 获取路由器实例（可编程导航）

// 获取路由参数
const userId = route.params.id   // URL 是 /users/42 → id = "42"

// 监听路由参数变化（同一组件不同参数时不会重新创建）
watch(() => route.params.id, (newId) => {
  console.log('用户ID变了:', newId)
  // 重新发请求...
})

// 编程式导航（JS 代码控制跳转）
function goHome() {
  router.push('/')                    // 跳转到首页
}
function goUser(id: number) {
  router.push({ name: 'UserDetail', params: { id } })
}
function goBack() {
  router.back()                       // 浏览器后退
}
</script>
```

---

## 四、导航守卫（路由中间件）

导航守卫就是 Vue Router 版的"中间件"——在路由跳转前/后执行检查逻辑。

### 4.1 全局前置守卫

```typescript
// router/index.ts
router.beforeEach((to, from) => {
  const userStore = useUserStore()
  
  // 如果目标页面需要登录，但用户没登录
  if (to.meta.requiresAuth && !userStore.isLoggedIn) {
    // 重定向到登录页
    return { name: 'Login', query: { redirect: to.fullPath } }
  }
  
  // 更新页面标题
  document.title = (to.meta.title as string) || '我的应用'
})
```

### 4.2 路由元信息 (meta)

```typescript
const routes = [
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: {
      requiresAuth: true,    // 需要登录
      title: '控制面板',
      roles: ['admin'],      // 需要管理员角色
    },
  },
]
```

### 4.3 与 Go 中间件的对比

```
Go 中间件:                          Vue 导航守卫:
func AuthMiddleware(next Handler)    router.beforeEach((to, from) => {
  return func(w, r) {                  if (!isLoggedIn) {
    if !isAuthed(r) {                    return { name: 'Login' }
      http.Redirect(w, r, "/login")    }
      return                           })
    }
    next(w, r)
  }
```

---

## 五、路由懒加载（性能关键）

```typescript
// ❌ 全部打包在一起（首屏加载慢）
import Home from '@/views/Home.vue'
import About from '@/views/About.vue'
import Dashboard from '@/views/Dashboard.vue'

// ✅ 懒加载：只有访问时才下载该页面的代码
const routes = [
  { path: '/', component: () => import('@/views/Home.vue') },
  { path: '/about', component: () => import('@/views/About.vue') },
  { path: '/dashboard', component: () => import('@/views/Dashboard.vue') },
]

// Vite 会自动把每个懒加载的组件打包成独立的 .js 文件
// 用户打开首页时只下载 Home 的代码，不下载 About 和 Dashboard 的
```

---

## 六、嵌套路由（布局共享）

```typescript
const routes = [
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'), // 带侧边栏的布局
    children: [
      { path: '',       component: () => import('@/views/admin/Overview.vue') },
      { path: 'users',  component: () => import('@/views/admin/Users.vue') },
      { path: 'settings', component: () => import('@/views/admin/Settings.vue') },
    ],
  },
]
```

```vue
<!-- layouts/AdminLayout.vue -->
<template>
  <div class="flex">
    <aside class="w-64">侧边栏导航</aside>
    <main class="flex-1">
      <router-view />  <!-- 子路由在这里渲染 -->
    </main>
  </div>
</template>
```

---

## 七、动态路由 addRoute — 权限路由

```typescript
// 根据用户权限动态添加路由（后台管理系统常用）
const router = useRouter()

async function initDynamicRoutes() {
    const userStore = useUserStore()
    const permissions = await fetchUserPermissions()
    
    // 根据权限动态注册路由
    if (permissions.includes('admin')) {
        router.addRoute({
            path: '/admin',
            component: () => import('@/views/Admin.vue'),
            children: [
                { path: 'users', component: () => import('@/views/admin/Users.vue') },
                { path: 'settings', component: () => import('@/views/admin/Settings.vue') },
            ]
        })
    }
    
    // 删除路由
    const removeRoute = router.addRoute({ path: '/temp', component: Temp })
    removeRoute() // 调用返回值即可删除
    
    // 检查路由是否存在
    router.hasRoute('admin') // true/false
}
```

---

## 八、滚动行为控制

```typescript
const router = createRouter({
    history: createWebHistory(),
    routes,
    
    scrollBehavior(to, from, savedPosition) {
        // 浏览器后退/前进时恢复位置
        if (savedPosition) return savedPosition
        
        // 有锚点跳到锚点
        if (to.hash) return { el: to.hash, behavior: 'smooth' }
        
        // 默认回到顶部
        return { top: 0, behavior: 'smooth' }
    },
})
```

---

## 九、路由过渡动画

```vue
<template>
    <router-view v-slot="{ Component, route }">
        <transition :name="route.meta.transition || 'fade'" mode="out-in">
            <keep-alive :include="cachedViews">
                <component :is="Component" :key="route.path" />
            </keep-alive>
        </transition>
    </router-view>
</template>

<style>
.fade-enter-active, .fade-leave-active {
    transition: opacity 0.3s ease;
}
.fade-enter-from, .fade-leave-to {
    opacity: 0;
}
</style>
```

---

## 十、关键要点总结

| 要点 | 描述 |
|------|------|
| SPA 路由 | URL 变化不刷新页面，JS 控制组件切换 |
| `useRoute()` | 获取当前路由参数、query 等信息 |
| `useRouter()` | 编程式导航：push、replace、back |
| 导航守卫 | beforeEach 检查权限，相当于中间件 |
| 懒加载 | `() => import(...)` 按需加载，优化首屏 |
| 嵌套路由 | children 实现布局共享 |
| addRoute | 动态添加/删除路由（权限系统） |
| scrollBehavior | 控制路由切换后的滚动位置 |

---

## 十一、常见面试题

### Q1: hash 模式和 history 模式的区别？

| | Hash 模式 | History 模式 |
|---|----------|-------------|
| URL 形式 | `/#/about` | `/about` |
| 原理 | `hashchange` 事件 | `pushState/popstate` |
| 服务器配置 | 不需要 | 需要配置回退到 index.html |
| SEO | 不友好 | 友好 |
| 兼容性 | IE 全支持 | IE10+ |

### Q2: 如何实现路由权限控制？

1. **静态路由**：所有人可见的路由（登录页、404）
2. **动态路由**：登录后根据角色用 `addRoute` 动态注册
3. **守卫拦截**：`beforeEach` 检查是否登录 + 是否有权限
4. **菜单控制**：前端根据权限列表过滤侧边栏菜单

### Q3: 路由懒加载的原理？

`() => import('./Page.vue')` 利用了 Vite/Webpack 的代码分割（code splitting），每个懒加载路由会生成独立的 JS chunk，只在用户访问时才下载。

---

## 导航

⬅️ 上一篇 [[03-组件通信与Pinia状态管理]] ｜ ➡️ 下一篇 [[05-Slot插槽与高级组件模式]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
