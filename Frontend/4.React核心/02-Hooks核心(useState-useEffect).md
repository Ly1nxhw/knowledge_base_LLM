---
tags:
  - Frontend
  - React
  - Hooks
  - useState
  - useEffect
aliases:
  - React Hooks核心
  - useState
  - useEffect
phase: 2
---

# 02 - Hooks 核心 (useState / useEffect)

> **学习目标**：掌握 React 两大核心 Hook 的原理与使用模式，理解函数组件的状态管理和副作用处理。

> [!info] 🔗 关联知识
> - React 基础 → [[01-React哲学与JSX|JSX 与组件]]
> - Vue 对比 → ref/reactive → [[../3.Vue3核心/01-响应式原理(Proxy)|Vue 响应式]]
> - 闭包陷阱 → [[../1.JavaScript进阶/01-闭包与作用域链|闭包原理]]

---

## 一、useState — 状态管理

### 1.1 基础用法

```tsx
import { useState } from 'react'

function Counter() {
    // count: 当前值; setCount: 更新函数
    const [count, setCount] = useState(0)
    
    return (
        <div>
            <p>Count: {count}</p>
            <button onClick={() => setCount(count + 1)}>+1</button>
            <button onClick={() => setCount(0)}>Reset</button>
        </div>
    )
}
```

### 1.2 函数式更新（解决闭包问题）

```tsx
function Counter() {
    const [count, setCount] = useState(0)
    
    function handleTripleClick() {
        // ❌ 错误：三次都读到同一个 count 值（闭包捕获）
        setCount(count + 1) // 0 + 1
        setCount(count + 1) // 还是 0 + 1
        setCount(count + 1) // 还是 0 + 1 → 最终只加了 1
        
        // ✅ 正确：用函数式更新，基于上一次的值
        setCount(prev => prev + 1) // 0 → 1
        setCount(prev => prev + 1) // 1 → 2
        setCount(prev => prev + 1) // 2 → 3
    }
    
    return <button onClick={handleTripleClick}>{count}</button>
}
```

### 1.3 对象和数组状态

```tsx
// React 状态是不可变的，必须创建新对象
function UserForm() {
    const [form, setForm] = useState({
        name: '',
        email: '',
        age: 0,
    })
    
    // ✅ 展开旧对象 + 覆盖
    const updateName = (name: string) => {
        setForm(prev => ({ ...prev, name }))
    }
    
    // ❌ 直接修改（不会触发更新！）
    // form.name = 'Alice'
    
    // 数组：也是创建新数组
    const [items, setItems] = useState<string[]>([])
    const addItem = (item: string) => setItems(prev => [...prev, item])
    const removeItem = (index: number) => setItems(prev => prev.filter((_, i) => i !== index))
}
```

### 1.4 惰性初始化

```tsx
// 如果初始值计算开销大，用函数
const [data, setData] = useState(() => {
    // 只在首次渲染时执行
    return JSON.parse(localStorage.getItem('data') || '{}')
})
```

### 1.5 与 Vue 的对比

| | React useState | Vue ref/reactive |
|---|---------------|-----------------|
| 更新方式 | `setState(newVal)` 创建新值 | `ref.value = newVal` 直接修改 |
| 不可变性 | 强制不可变（创建新对象） | 可变（Proxy 追踪） |
| 批量更新 | React 18 自动批量 | 默认批量（nextTick） |
| 闭包问题 | ⚠️ 有（过期闭包） | ❌ 无（ref 是引用） |
| 对象更新 | 必须展开 `{...prev, key: val}` | 直接 `obj.key = val` |

---

## 二、useEffect — 副作用管理

### 2.1 基础用法

```tsx
import { useState, useEffect } from 'react'

function UserProfile({ userId }: { userId: number }) {
    const [user, setUser] = useState<User | null>(null)
    const [loading, setLoading] = useState(true)
    
    // 副作用：获取数据
    useEffect(() => {
        setLoading(true)
        fetch(`/api/users/${userId}`)
            .then(res => res.json())
            .then(data => {
                setUser(data)
                setLoading(false)
            })
    }, [userId]) // 依赖数组：userId 变化时重新执行
    
    if (loading) return <div>Loading...</div>
    return <div>{user?.name}</div>
}
```

### 2.2 依赖数组规则

```tsx
// 1️⃣ 没有依赖数组 → 每次渲染都执行
useEffect(() => {
    console.log('每次渲染')
})

// 2️⃣ 空数组 → 只在挂载时执行一次（≈ Vue onMounted）
useEffect(() => {
    console.log('只执行一次')
}, [])

// 3️⃣ 有依赖 → 依赖变化时执行（≈ Vue watch）
useEffect(() => {
    console.log('userId 变化了:', userId)
}, [userId])
```

### 2.3 清理函数（≈ Vue onUnmounted）

```tsx
function Timer() {
    const [count, setCount] = useState(0)
    
    useEffect(() => {
        const id = setInterval(() => {
            setCount(prev => prev + 1)
        }, 1000)
        
        // 清理函数：组件卸载或依赖变化前执行
        return () => clearInterval(id)
    }, [])
    
    return <p>{count}</p>
}
```

```tsx
// 事件监听清理
useEffect(() => {
    function handleResize() {
        setWidth(window.innerWidth)
    }
    window.addEventListener('resize', handleResize)
    return () => window.removeEventListener('resize', handleResize)
}, [])
```

### 2.4 避免无限循环

```tsx
// ❌ 无限循环：effect 更新 state → 触发渲染 → 重新执行 effect → ...
useEffect(() => {
    setCount(count + 1) // 每次渲染都执行，每次都更新 state
})

// ❌ 对象/数组在依赖中 → 每次渲染都是新引用
const options = { page: 1 }         // 每次渲染都是新对象
useEffect(() => { fetch(options) }, [options]) // 无限循环！

// ✅ 解法：useMemo 或提取到组件外
const options = useMemo(() => ({ page: 1 }), [])
```

### 2.5 与 Vue 的对比

| React | Vue | 用途 |
|-------|-----|------|
| `useEffect(() => {}, [])` | `onMounted(() => {})` | 挂载时 |
| `useEffect(() => { return () => {} }, [])` | `onUnmounted(() => {})` | 卸载时清理 |
| `useEffect(() => {}, [dep])` | `watch(dep, () => {})` | 监听变化 |
| `useEffect(() => {})` | `watchEffect(() => {})` | 每次渲染/自动依赖 |

---

## 三、Hooks 规则

```
✅ 规则 1: 只在顶层调用（不在 if/for/嵌套函数中）
✅ 规则 2: 只在 React 函数组件或自定义 Hook 中调用
```

```tsx
function Bad({ isLoggedIn }: { isLoggedIn: boolean }) {
    // ❌ 条件调用 — 违反规则 1
    if (isLoggedIn) {
        const [user, setUser] = useState(null)
    }
    
    // ❌ 循环调用
    for (let i = 0; i < 3; i++) {
        useEffect(() => {})
    }
}

function Good({ isLoggedIn }: { isLoggedIn: boolean }) {
    // ✅ 始终在顶层调用
    const [user, setUser] = useState<User | null>(null)
    
    useEffect(() => {
        if (isLoggedIn) {
            // 条件逻辑放在 Hook 内部
            fetchUser().then(setUser)
        }
    }, [isLoggedIn])
}
```

> **为什么？** React 靠调用顺序识别每个 Hook。条件调用会打乱顺序，导致状态错乱。Vue Composable 没有这个限制。

---

## 四、常见模式

### 4.1 数据请求模式

```tsx
function useUser(userId: number) {
    const [user, setUser] = useState<User | null>(null)
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState<Error | null>(null)
    
    useEffect(() => {
        const controller = new AbortController()
        
        setLoading(true)
        setError(null)
        
        fetch(`/api/users/${userId}`, { signal: controller.signal })
            .then(res => {
                if (!res.ok) throw new Error(`HTTP ${res.status}`)
                return res.json()
            })
            .then(setUser)
            .catch(err => {
                if (err.name !== 'AbortError') setError(err)
            })
            .finally(() => setLoading(false))
        
        return () => controller.abort()
    }, [userId])
    
    return { user, loading, error }
}
```

### 4.2 受控 vs 非受控组件

```tsx
// 受控组件：React 管理表单值
function ControlledInput() {
    const [value, setValue] = useState('')
    return <input value={value} onChange={e => setValue(e.target.value)} />
}

// 非受控组件：DOM 自己管理值
function UncontrolledInput() {
    const inputRef = useRef<HTMLInputElement>(null)
    const handleSubmit = () => console.log(inputRef.current?.value)
    return <input ref={inputRef} defaultValue="" />
}
```

---

## 五、常见面试题

### Q1: 为什么 useState 要返回数组而不是对象？

数组解构可以自由命名：`const [count, setCount] = useState(0)`。如果返回对象，每次都要重命名：`const { state: count, setState: setCount } = useState(0)`。

### Q2: React 18 的自动批量更新是什么？

React 18 之前只在事件处理函数中批量更新，setTimeout/Promise 中每次 setState 都会触发渲染。React 18 所有场景都自动批量。

### Q3: useEffect 的执行时机？

useEffect 在 DOM 更新完成**之后**异步执行（不阻塞渲染）。如果需要在 DOM 更新前同步执行，用 `useLayoutEffect`。

---

## 导航

⬅️ [[01-React哲学与JSX]] | ➡️ [[03-高级Hooks与自定义Hook]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
