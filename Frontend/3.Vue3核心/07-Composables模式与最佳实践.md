---
tags:
  - Frontend
  - Vue3
  - Composables
  - VueUse
  - 逻辑复用
aliases:
  - Composables模式
  - Vue组合函数
  - VueUse源码
phase: 2
---

# 07 - Composables 模式与最佳实践

> **学习目标**：深入理解 Composable 的设计原则、VueUse 核心源码、与 Mixin/HOC 的对比，以及如何编写可测试的 Composable。

> [!info] 🔗 关联知识
> - 组合式 API 基础 → [[02-组件化思想与组合式API|ref/computed/watch]]
> - 响应式原理 → [[01-响应式原理(Proxy)|effectScope]]
> - TS 泛型 → [[../2.TypeScript/02-泛型与高级类型|泛型 Composable]]
> - Go 对比 → Go 的工具函数包模式

---

## 一、Composable 设计原则

### 1.1 命名规范

```typescript
// ✅ 以 use 开头，清晰表达功能
export function useCounter() { ... }
export function useFetch() { ... }
export function useLocalStorage() { ... }
export function useDarkMode() { ... }

// ❌ 不以 use 开头（不符合约定）
export function counter() { ... }
export function fetchData() { ... }
```

### 1.2 输入输出规范

```typescript
// ✅ 参数支持 ref（MaybeRef 模式）
import { toValue, type MaybeRef } from 'vue'

export function useTitle(title: MaybeRef<string>) {
    watchEffect(() => {
        document.title = toValue(title) // toValue 自动解包 ref 或返回原值
    })
}

// 两种调用方式都支持
useTitle('静态标题')
useTitle(computed(() => `${route.meta.title} - My App`))
```

```typescript
// ✅ 返回值用对象（方便解构重命名）
export function useCounter(initial = 0) {
    const count = ref(initial)
    const increment = () => count.value++
    const decrement = () => count.value--
    const reset = () => { count.value = initial }
    
    return { count, increment, decrement, reset }
}

// 使用时可以重命名
const { count: userCount, increment: addUser } = useCounter()
const { count: itemCount, increment: addItem } = useCounter()
```

### 1.3 副作用清理

```typescript
// ✅ 自动清理副作用
export function useEventListener<K extends keyof WindowEventMap>(
    target: EventTarget,
    event: K,
    handler: (e: WindowEventMap[K]) => void,
    options?: AddEventListenerOptions,
) {
    onMounted(() => target.addEventListener(event, handler as any, options))
    onUnmounted(() => target.removeEventListener(event, handler as any, options))
}

// 使用 — 组件卸载时自动移除监听器
useEventListener(window, 'resize', () => {
    console.log(window.innerWidth)
})
```

---

## 二、实战 Composable 集合

### 2.1 useLocalStorage — 持久化状态

```typescript
export function useLocalStorage<T>(key: string, defaultValue: T) {
    const data = ref<T>(defaultValue) as Ref<T>
    
    // 初始化：从 localStorage 读取
    const stored = localStorage.getItem(key)
    if (stored !== null) {
        try {
            data.value = JSON.parse(stored)
        } catch {
            data.value = defaultValue
        }
    }
    
    // 监听变化：自动写入 localStorage
    watch(data, (newVal) => {
        if (newVal === null || newVal === undefined) {
            localStorage.removeItem(key)
        } else {
            localStorage.setItem(key, JSON.stringify(newVal))
        }
    }, { deep: true })
    
    return data
}

// 使用
const theme = useLocalStorage<'light' | 'dark'>('theme', 'light')
theme.value = 'dark' // 自动同步到 localStorage
```

### 2.2 useFetch — 通用数据请求

```typescript
interface UseFetchOptions<T> {
    immediate?: boolean
    initialData?: T
    onError?: (error: Error) => void
}

interface UseFetchReturn<T> {
    data: Ref<T | undefined>
    error: Ref<Error | null>
    loading: Ref<boolean>
    execute: () => Promise<void>
    abort: () => void
}

export function useFetch<T>(
    url: MaybeRef<string>,
    options: UseFetchOptions<T> = {},
): UseFetchReturn<T> {
    const { immediate = true, initialData, onError } = options
    
    const data = ref<T | undefined>(initialData) as Ref<T | undefined>
    const error = ref<Error | null>(null)
    const loading = ref(false)
    let controller: AbortController | null = null
    
    async function execute() {
        controller?.abort()
        controller = new AbortController()
        
        loading.value = true
        error.value = null
        
        try {
            const res = await fetch(toValue(url), { signal: controller.signal })
            if (!res.ok) throw new Error(`HTTP ${res.status}`)
            data.value = await res.json()
        } catch (e) {
            if (e instanceof Error && e.name !== 'AbortError') {
                error.value = e
                onError?.(e)
            }
        } finally {
            loading.value = false
        }
    }
    
    function abort() {
        controller?.abort()
    }
    
    if (immediate) execute()
    
    // URL 是 ref 时，自动重新请求
    if (isRef(url)) {
        watch(url, () => execute())
    }
    
    onUnmounted(abort)
    
    return { data, error, loading, execute, abort }
}

// 使用
const { data: users, loading, error, execute: refresh } = useFetch<User[]>('/api/users')
```

### 2.3 useDebounce — 防抖值

```typescript
export function useDebounce<T>(value: Ref<T>, delay = 300): Readonly<Ref<T>> {
    const debounced = ref(value.value) as Ref<T>
    let timer: ReturnType<typeof setTimeout>
    
    watch(value, (newVal) => {
        clearTimeout(timer)
        timer = setTimeout(() => {
            debounced.value = newVal
        }, delay)
    })
    
    onUnmounted(() => clearTimeout(timer))
    
    return readonly(debounced)
}

// 使用：搜索防抖
const keyword = ref('')
const debouncedKeyword = useDebounce(keyword, 500)

watch(debouncedKeyword, (val) => {
    // 用户停止输入 500ms 后才触发搜索
    searchUsers(val)
})
```

### 2.4 useInfiniteScroll — 无限滚动

```typescript
interface UseInfiniteScrollOptions {
    distance?: number      // 触底距离（px）
    direction?: 'top' | 'bottom'
}

export function useInfiniteScroll(
    target: Ref<HTMLElement | null>,
    onLoadMore: () => Promise<void>,
    options: UseInfiniteScrollOptions = {},
) {
    const { distance = 100, direction = 'bottom' } = options
    const loading = ref(false)
    
    async function check() {
        const el = target.value
        if (!el || loading.value) return
        
        const shouldLoad = direction === 'bottom'
            ? el.scrollHeight - el.scrollTop - el.clientHeight < distance
            : el.scrollTop < distance
        
        if (shouldLoad) {
            loading.value = true
            try {
                await onLoadMore()
            } finally {
                loading.value = false
            }
        }
    }
    
    useEventListener(target.value ?? window, 'scroll', check, { passive: true })
    
    return { loading }
}
```

### 2.5 useDark — 暗色模式

```typescript
export function useDark() {
    const isDark = useLocalStorage('color-scheme', false)
    
    watchEffect(() => {
        document.documentElement.classList.toggle('dark', isDark.value)
    })
    
    function toggle() {
        isDark.value = !isDark.value
    }
    
    return { isDark: readonly(isDark), toggle }
}
```

---

## 三、VueUse 源码分析

[VueUse](https://vueuse.org/) 是最流行的 Composable 工具库，以下分析其核心设计：

### 3.1 useMouse 源码解读

```typescript
// 简化版 useMouse
export function useMouse() {
    const x = ref(0)
    const y = ref(0)
    
    function handler(e: MouseEvent) {
        x.value = e.pageX
        y.value = e.pageY
    }
    
    // 利用 VueUse 的 useEventListener（自动清理）
    if (typeof window !== 'undefined') {
        useEventListener(window, 'mousemove', handler, { passive: true })
    }
    
    return { x, y }
}

// VueUse 的完整版还支持：
// - touch 事件
// - 自定义 target 元素
// - SSR 安全（isClient 判断）
// - 类型:  'page' | 'client' | 'screen'
```

### 3.2 VueUse 设计模式总结

| 模式 | 说明 | 示例 |
|------|------|------|
| **MaybeRef 参数** | 参数同时接受原始值和 ref | `useFetch(url)` / `useFetch(urlRef)` |
| **返回 readonly** | 内部状态只读暴露 | `readonly(ref(0))` |
| **自动清理** | 利用 `onUnmounted` 清理副作用 | 事件监听、定时器、AbortController |
| **SSR 安全** | 判断 `typeof window !== 'undefined'` | 避免服务端渲染报错 |
| **effectScope** | 批量管理多个 watcher | `effectScope().run(() => { ... })` |

---

## 四、Composable vs Mixin vs HOC

| | Composable | Mixin | HOC |
|---|-----------|-------|-----|
| 框架 | Vue 3 | Vue 2/3 | React |
| 命名冲突 | ❌ 无（解构重命名） | ⚠️ 有（属性覆盖） | ❌ 无 |
| 类型推断 | ✅ 完美 | ❌ 几乎无法推断 | ⚠️ 需要额外类型 |
| 来源追踪 | ✅ 明确（import） | ❌ 不清楚属性来自哪个 mixin | ⚠️ 需要检查包裹顺序 |
| 逻辑组合 | ✅ 自由组合 | ⚠️ 嵌套困难 | ⚠️ 包裹地狱 |
| 代码量 | 少 | 少 | 多（需要创建新组件） |

```typescript
// ❌ Mixin 的问题
const mixin1 = { data() { return { count: 0 } } }
const mixin2 = { data() { return { count: 100 } } }
// 哪个 count 会生效？— 合并策略不透明

// ✅ Composable 清晰明了
const { count: count1 } = useCounter(0)
const { count: count2 } = useCounter(100)
// 完全独立，零冲突
```

---

## 五、测试 Composable

```typescript
// composables/__tests__/useCounter.test.ts
import { describe, it, expect } from 'vitest'
import { useCounter } from '../useCounter'

describe('useCounter', () => {
    it('should initialize with default value', () => {
        const { count } = useCounter()
        expect(count.value).toBe(0)
    })
    
    it('should initialize with custom value', () => {
        const { count } = useCounter(10)
        expect(count.value).toBe(10)
    })
    
    it('should increment', () => {
        const { count, increment } = useCounter()
        increment()
        expect(count.value).toBe(1)
    })
    
    it('should reset', () => {
        const { count, increment, reset } = useCounter(5)
        increment()
        increment()
        expect(count.value).toBe(7)
        reset()
        expect(count.value).toBe(5)
    })
})
```

```typescript
// 需要 DOM 或生命周期的 Composable 测试
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { useLocalStorage } from '../useLocalStorage'

function withSetup<T>(composable: () => T) {
    let result!: T
    const Wrapper = defineComponent({
        setup() {
            result = composable()
            return {}
        },
        template: '<div />',
    })
    const wrapper = mount(Wrapper)
    return { result, wrapper }
}

describe('useLocalStorage', () => {
    it('should read/write localStorage', () => {
        const { result } = withSetup(() => useLocalStorage('test-key', 'hello'))
        expect(result.value).toBe('hello')
        
        result.value = 'world'
        expect(localStorage.getItem('test-key')).toBe('"world"')
    })
})
```

---

## 六、常见面试题

### Q1: Composable 和 React Hook 的区别？

| | Vue Composable | React Hook |
|---|---------------|------------|
| 调用限制 | 可以在任何地方调用 | 只能在组件顶层调用 |
| 条件调用 | ✅ 可以放在 if 里 | ❌ 不允许 |
| 响应式 | 基于 Proxy 自动追踪 | 每次渲染重新执行 |
| 闭包问题 | 无（ref 是引用） | 有（过期闭包） |

### Q2: effectScope 有什么用？

`effectScope` 可以批量管理内部所有的 `watch`、`computed`、`watchEffect`，调用 `scope.stop()` 一次性清理所有副作用。VueUse 内部大量使用。

### Q3: 如何避免 Composable 的 SSR 问题？

在访问浏览器 API（window、document、localStorage）前判断环境：

```typescript
const isClient = typeof window !== 'undefined'
if (isClient) {
    // 浏览器专属逻辑
}
```

---

## 导航

⬅️ [[06-性能优化实战]] | ➡️ [[08-Vue单元测试(Vitest)]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
