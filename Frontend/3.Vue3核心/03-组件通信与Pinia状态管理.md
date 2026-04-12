---
tags:
  - Frontend
  - Vue3
  - Pinia
  - Props
  - 状态管理
aliases:
  - 组件通信与Pinia状态管理
  - 组件通信
  - Pinia
  - Props Emit
phase: 2
---

# 03 - 组件通信与 Pinia 状态管理

> **学习目标**：掌握 Vue 3 中父子组件、兄弟组件、跨层级组件之间的数据传递方式，理解何时需要引入集中式状态管理 (Pinia)。

> [!info] 🔗 关联知识
> - 组件基础 → [[02-组件化思想与组合式API|Props 定义]]
> - 响应式核心 → [[01-响应式原理(Proxy)|ref/reactive]]
> - TypeScript 类型 → [[01-基础类型与接口|接口定义 Props]]
> - Go 对比 → Context 传递类似 provide/inject [[04-Context机制]]

---

## 一、组件通信全景图

```
                        App
                       / | \
                  Header  Main  Footer
                         / \
                   Sidebar  Content
                             |
                          UserCard

通信场景:
1. 父 → 子:    App → Header          ✅ Props
2. 子 → 父:    UserCard → Content    ✅ Emit 事件
3. 兄弟:       Sidebar ↔ Content     ✅ 通过父级中转 / Pinia
4. 跨层级:     App → UserCard        ✅ Provide/Inject
5. 全局状态:   任何组件都要访问        ✅ Pinia
```

---

## 二、Props（父传子）

### 2.1 基本用法

```vue
<!-- 父组件 Parent.vue -->
<script setup lang="ts">
import UserCard from './UserCard.vue'
import { ref } from 'vue'

const currentUser = ref({ name: 'Alice', age: 25 })
</script>

<template>
  <!-- 用 : 把数据传下去 -->
  <UserCard :user="currentUser" title="用户信息" />
</template>
```

```vue
<!-- 子组件 UserCard.vue -->
<script setup lang="ts">
// 用 defineProps 接收（编译器宏，不需要 import）
interface Props {
  user: { name: string; age: number }
  title: string
  showAvatar?: boolean  // 可选 prop
}

const props = defineProps<Props>()

// 直接用 props.user.name
</script>

<template>
  <div>
    <h3>{{ title }}</h3>
    <p>{{ user.name }}, {{ user.age }}岁</p>
  </div>
</template>
```

> ⚠️ **Props 是单向数据流**：子组件**不能直接修改** Props。如果子组件需要修改，必须通过 Emit 通知父组件去改。这就像 Go 的函数参数传值——你拿到的是副本（概念上的）。

### 2.2 带默认值

```vue
<script setup lang="ts">
const props = withDefaults(defineProps<{
  title: string
  size?: 'sm' | 'md' | 'lg'
  disabled?: boolean
}>(), {
  size: 'md',
  disabled: false,
})
</script>
```

---

## 三、Emit（子传父）

子组件通过"发射事件"把信息传回给父组件：

```vue
<!-- 子组件 SearchBar.vue -->
<script setup lang="ts">
// 定义可以发射的事件
const emit = defineEmits<{
  search: [query: string]          // 事件名: 参数类型
  clear: []                        // 无参数事件
}>()

function handleSearch(e: Event) {
  const input = e.target as HTMLInputElement
  emit('search', input.value)      // 发射 search 事件，带上搜索词
}
</script>

<template>
  <input @input="handleSearch" placeholder="搜索..." />
  <button @click="emit('clear')">清空</button>
</template>
```

```vue
<!-- 父组件 -->
<template>
  <!-- 用 @ 监听子组件发射的事件 -->
  <SearchBar @search="onSearch" @clear="onClear" />
</template>

<script setup lang="ts">
function onSearch(query: string) {
  console.log('收到搜索词:', query)
}
function onClear() {
  console.log('清空了')
}
</script>
```

---

## 四、Provide / Inject（跨层级传递）

当数据需要跨越很多层组件传递时（App → ... → 深层子组件），逐层传 Props 太痛苦了（"Props 钻井"问题）。

```vue
<!-- 祖先组件 App.vue -->
<script setup lang="ts">
import { provide, ref } from 'vue'

const theme = ref<'light' | 'dark'>('dark')
const toggleTheme = () => {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
}

// 提供（注入到组件树中）
provide('theme', theme)
provide('toggleTheme', toggleTheme)
</script>
```

```vue
<!-- 任意深度的后代组件 DeepChild.vue -->
<script setup lang="ts">
import { inject } from 'vue'
import type { Ref } from 'vue'

// 注入（从祖先组件树中取出来）
const theme = inject<Ref<string>>('theme')
const toggleTheme = inject<() => void>('toggleTheme')
</script>

<template>
  <div :class="theme === 'dark' ? 'bg-slate-900' : 'bg-white'">
    <button @click="toggleTheme?.()">切换主题</button>
  </div>
</template>
```

> **对比 Go**：`provide/inject` 很像 Go 的 `context.WithValue()`——在上游注入数据，下游可以随时取出。

---

## 五、Pinia 状态管理（全局集中式）

当多个不相关的组件需要共享同一份数据时（如用户登录状态、购物车），就需要一个**全局状态仓库**。

### 5.1 创建 Store

```typescript
// stores/useUserStore.ts
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

// 推荐使用 Setup Store 写法（和组合式 API 一致）
export const useUserStore = defineStore('user', () => {
  // state（用 ref）
  const user = ref<{ name: string; token: string } | null>(null)
  const isLoading = ref(false)

  // getters（用 computed）
  const isLoggedIn = computed(() => user.value !== null)
  const userName = computed(() => user.value?.name ?? '游客')

  // actions（普通函数）
  async function login(username: string, password: string) {
    isLoading.value = true
    try {
      const res = await fetch('/api/login', {
        method: 'POST',
        body: JSON.stringify({ username, password }),
        headers: { 'Content-Type': 'application/json' },
      })
      const data = await res.json()
      user.value = { name: data.name, token: data.token }
    } finally {
      isLoading.value = false
    }
  }

  function logout() {
    user.value = null
  }

  return { user, isLoading, isLoggedIn, userName, login, logout }
})
```

### 5.2 在组件中使用

```vue
<script setup lang="ts">
import { useUserStore } from '@/stores/useUserStore'

const userStore = useUserStore()
// userStore.isLoggedIn   ← computed 属性
// userStore.login(...)   ← 调用 action
// userStore.userName     ← computed 属性
</script>

<template>
  <div v-if="userStore.isLoggedIn">
    欢迎, {{ userStore.userName }}
    <button @click="userStore.logout()">退出</button>
  </div>
  <div v-else>
    <button @click="userStore.login('admin', '123')">登录</button>
  </div>
</template>
```

### 5.3 什么时候用 Pinia？

```
不需要 Pinia:                   需要 Pinia:
- 父子之间的简单数据传递          - 用户登录状态（全局都要用）
- 只在一个页面内使用的临时状态     - 购物车数据
- 表单输入绑定                   - 多个页面共享的筛选条件
                                - 主题设置（深色/浅色模式）
```

---

## 六、Pinia 插件系统

### 6.1 持久化插件

```typescript
// plugins/pinia-persist.ts
import type { PiniaPluginContext } from 'pinia'

export function piniaLocalStorage({ store }: PiniaPluginContext) {
    // 从 localStorage 恢复数据
    const saved = localStorage.getItem(store.$id)
    if (saved) {
        store.$patch(JSON.parse(saved))
    }
    
    // 每次状态变化时自动保存
    store.$subscribe((mutation, state) => {
        localStorage.setItem(store.$id, JSON.stringify(state))
    })
}

// main.ts
const pinia = createPinia()
pinia.use(piniaLocalStorage)
app.use(pinia)
```

> **实际项目推荐**使用 `pinia-plugin-persistedstate` 插件，支持 sessionStorage、加密等高级配置。

### 6.2 Store 之间互相调用

```typescript
// stores/user.ts
export const useUserStore = defineStore('user', () => {
    const name = ref('Guest')
    return { name }
})

// stores/cart.ts
export const useCartStore = defineStore('cart', () => {
    const userStore = useUserStore()  // 直接在 store 中调用其他 store
    
    const items = ref<CartItem[]>([])
    
    const summary = computed(() => 
        `${userStore.name} 的购物车有 ${items.value.length} 件商品`
    )
    
    return { items, summary }
})
```

---

## 七、关键要点总结

| 通信方式 | 使用场景 | 核心 API |
|---------|---------|---------|
| Props | 父 → 子 | `defineProps<T>()` |
| Emit | 子 → 父 | `defineEmits<T>()` |
| Provide/Inject | 跨层级 | `provide()` / `inject()` |
| Pinia | 全局共享 | `defineStore()` |
| Pinia 插件 | 持久化/日志/扩展 | `pinia.use(plugin)` |

---

## 八、常见面试题

### Q1: Pinia 和 Vuex 的区别？

| | Pinia | Vuex 4 |
|---|-------|--------|
| API 风格 | Composition API | Options API |
| mutations | 没有（直接修改 state） | 必须通过 mutation |
| TypeScript | 完美推断 | 需要大量类型声明 |
| 模块 | 扁平 store，按需导入 | 嵌套 module |
| 体积 | ~1KB | ~10KB |

### Q2: 什么场景用 Provide/Inject 而不用 Pinia？

- **组件库内部**：UI 组件库（如 Element Plus 的 Form/FormItem）用 provide/inject 在组件树内部传递上下文
- **主题系统**：在应用根组件 provide 主题配置
- **非全局、仅限某个组件子树**的状态共享

### Q3: defineProps 和 withDefaults 的用法？

```typescript
// 带默认值的 Props 定义
interface Props {
    title: string
    count?: number
    items?: string[]
}

const props = withDefaults(defineProps<Props>(), {
    count: 0,
    items: () => [],  // 引用类型默认值必须用函数
})
```

---

## 导航

⬅️ 上一篇 [[02-组件化思想与组合式API]] ｜ ➡️ 下一篇 [[04-Vue-Router路由体系]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
