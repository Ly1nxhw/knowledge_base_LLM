---
tags:
  - Frontend
  - React
  - Zustand
  - Redux
  - 状态管理
aliases:
  - React状态管理
  - Zustand
  - Redux Toolkit
  - Context API
phase: 2
---

# 04 - React 状态管理

> **学习目标**：掌握 React 生态中主流状态管理方案，包括 Context API、Zustand、Redux Toolkit，理解各方案的适用场景。

> [!info] 🔗 关联知识
> - Context → [[03-高级Hooks与自定义Hook#三、useContext|useContext]]
> - Vue 对比 → [[../3.Vue3核心/03-组件通信与Pinia状态管理|Pinia]]
> - TS 类型 → [[../2.TypeScript/05-TS与框架集成|类型安全状态]]

---

## 一、状态管理选型

```
                状态规模
   小 ←──────────────────→ 大
   
   useState → useReducer → Context → Zustand → Redux Toolkit
   
   组件内部     组件内复杂     跨组件     全局      大型应用
```

| 方案 | 体积 | 学习曲线 | 适用场景 |
|------|------|---------|---------|
| useState | 0 | ⭐ | 组件内简单状态 |
| useReducer | 0 | ⭐⭐ | 组件内复杂状态逻辑 |
| Context | 0 | ⭐⭐ | 主题/认证等低频全局状态 |
| **Zustand** | **~1KB** | **⭐⭐** | **中小型应用首选** |
| Redux Toolkit | ~11KB | ⭐⭐⭐ | 大型应用 + 团队协作 |
| Jotai | ~3KB | ⭐⭐ | 原子化状态（类似 Recoil） |

---

## 二、Zustand — 轻量首选

### 2.1 基础用法

```typescript
// stores/useCounterStore.ts
import { create } from 'zustand'

interface CounterState {
    count: number
    increment: () => void
    decrement: () => void
    reset: () => void
}

export const useCounterStore = create<CounterState>((set) => ({
    count: 0,
    increment: () => set((state) => ({ count: state.count + 1 })),
    decrement: () => set((state) => ({ count: state.count - 1 })),
    reset: () => set({ count: 0 }),
}))
```

```tsx
// 组件中使用 — 无需 Provider！
function Counter() {
    const count = useCounterStore((state) => state.count)
    const increment = useCounterStore((state) => state.increment)
    
    return <button onClick={increment}>{count}</button>
}
```

### 2.2 异步操作

```typescript
interface UserState {
    user: User | null
    loading: boolean
    error: string | null
    fetchUser: (id: number) => Promise<void>
    logout: () => void
}

export const useUserStore = create<UserState>((set) => ({
    user: null,
    loading: false,
    error: null,
    
    fetchUser: async (id) => {
        set({ loading: true, error: null })
        try {
            const res = await fetch(`/api/users/${id}`)
            const user = await res.json()
            set({ user, loading: false })
        } catch (e) {
            set({ error: (e as Error).message, loading: false })
        }
    },
    
    logout: () => set({ user: null }),
}))
```

### 2.3 持久化中间件

```typescript
import { create } from 'zustand'
import { persist } from 'zustand/middleware'

export const useSettingsStore = create<SettingsState>()(
    persist(
        (set) => ({
            theme: 'light' as 'light' | 'dark',
            language: 'zh-CN',
            setTheme: (theme: 'light' | 'dark') => set({ theme }),
            setLanguage: (language: string) => set({ language }),
        }),
        {
            name: 'settings-storage',    // localStorage key
            partialize: (state) => ({    // 只持久化部分字段
                theme: state.theme,
                language: state.language,
            }),
        },
    ),
)
```

### 2.4 Zustand vs Pinia 对比

| | Zustand | Pinia |
|---|--------|-------|
| 框架 | React | Vue |
| Provider | 不需要 | 不需要 |
| 体积 | ~1KB | ~1KB |
| DevTools | zustand/middleware | 内置 |
| TS 支持 | 手动标注 | 自动推断 |
| 持久化 | zustand/middleware/persist | pinia-plugin-persistedstate |
| API 风格 | 函数式 | Composition API |

---

## 三、Redux Toolkit — 大型应用

### 3.1 Slice 定义

```typescript
// store/slices/todoSlice.ts
import { createSlice, createAsyncThunk, type PayloadAction } from '@reduxjs/toolkit'

interface Todo {
    id: number
    text: string
    done: boolean
}

interface TodoState {
    items: Todo[]
    loading: boolean
}

// 异步 thunk
export const fetchTodos = createAsyncThunk('todos/fetch', async () => {
    const res = await fetch('/api/todos')
    return res.json() as Promise<Todo[]>
})

const todoSlice = createSlice({
    name: 'todos',
    initialState: { items: [], loading: false } as TodoState,
    reducers: {
        addTodo: (state, action: PayloadAction<string>) => {
            // RTK 使用 Immer，可以"直接修改"
            state.items.push({ id: Date.now(), text: action.payload, done: false })
        },
        toggleTodo: (state, action: PayloadAction<number>) => {
            const todo = state.items.find(t => t.id === action.payload)
            if (todo) todo.done = !todo.done
        },
        removeTodo: (state, action: PayloadAction<number>) => {
            state.items = state.items.filter(t => t.id !== action.payload)
        },
    },
    extraReducers: (builder) => {
        builder
            .addCase(fetchTodos.pending, (state) => { state.loading = true })
            .addCase(fetchTodos.fulfilled, (state, action) => {
                state.items = action.payload
                state.loading = false
            })
    },
})

export const { addTodo, toggleTodo, removeTodo } = todoSlice.actions
export default todoSlice.reducer
```

### 3.2 Store 配置

```typescript
// store/index.ts
import { configureStore } from '@reduxjs/toolkit'
import todoReducer from './slices/todoSlice'
import userReducer from './slices/userSlice'

export const store = configureStore({
    reducer: {
        todos: todoReducer,
        user: userReducer,
    },
})

export type RootState = ReturnType<typeof store.getState>
export type AppDispatch = typeof store.dispatch
```

### 3.3 类型安全 Hooks

```typescript
// store/hooks.ts
import { useDispatch, useSelector, type TypedUseSelectorHook } from 'react-redux'
import type { RootState, AppDispatch } from './index'

export const useAppDispatch = () => useDispatch<AppDispatch>()
export const useAppSelector: TypedUseSelectorHook<RootState> = useSelector
```

```tsx
// 组件使用
function TodoList() {
    const todos = useAppSelector(state => state.todos.items)
    const dispatch = useAppDispatch()
    
    return (
        <div>
            <button onClick={() => dispatch(addTodo('New task'))}>Add</button>
            {todos.map(todo => (
                <div key={todo.id} onClick={() => dispatch(toggleTodo(todo.id))}>
                    {todo.done ? '✅' : '⬜'} {todo.text}
                </div>
            ))}
        </div>
    )
}
```

---

## 四、常见面试题

### Q1: 什么时候该用状态管理库？

- **不需要**：状态只在一个组件内使用、父子传递简单的 props
- **需要**：多个不相关的组件共享状态、服务端状态缓存、复杂的状态逻辑

### Q2: Zustand 为什么不需要 Provider？

Zustand 的 store 是模块级别的单例（闭包），不依赖 React 组件树。通过 `useSyncExternalStore` 与 React 渲染同步。

### Q3: Redux 的 Immer 是什么？

RTK 内置 Immer，允许在 reducer 中"直接修改"state（如 `state.items.push()`），Immer 会自动生成新的不可变对象。实际上没有修改原对象。

---

## 导航

⬅️ [[03-高级Hooks与自定义Hook]] | ➡️ [[05-React-Router与数据加载]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
