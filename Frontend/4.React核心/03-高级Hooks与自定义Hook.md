---
tags:
  - Frontend
  - React
  - Hooks
  - useRef
  - useMemo
  - useCallback
  - useContext
aliases:
  - 高级Hooks
  - 自定义Hook
  - useRef
  - useMemo
  - useContext
phase: 2
---

# 03 - 高级 Hooks 与自定义 Hook

> **学习目标**：掌握 useRef、useMemo、useCallback、useContext 等核心 Hook，理解性能优化时机，以及如何编写可复用的自定义 Hook。

> [!info] 🔗 关联知识
> - Hooks 基础 → [[02-Hooks核心(useState-useEffect)|useState/useEffect]]
> - Vue Composable 对比 → [[../3.Vue3核心/07-Composables模式与最佳实践|Vue Composable]]
> - 性能优化 → [[06-React性能优化与测试|React.memo]]

---

## 一、useRef — 可变引用

### 1.1 访问 DOM 元素

```tsx
function TextInput() {
    const inputRef = useRef<HTMLInputElement>(null)
    
    function handleFocus() {
        inputRef.current?.focus()
    }
    
    return (
        <>
            <input ref={inputRef} type="text" />
            <button onClick={handleFocus}>聚焦</button>
        </>
    )
}
```

### 1.2 保存可变值（不触发重渲染）

```tsx
function Timer() {
    const [count, setCount] = useState(0)
    const intervalRef = useRef<ReturnType<typeof setInterval>>()
    
    function start() {
        intervalRef.current = setInterval(() => {
            setCount(prev => prev + 1)
        }, 1000)
    }
    
    function stop() {
        clearInterval(intervalRef.current)
    }
    
    useEffect(() => {
        return () => clearInterval(intervalRef.current)
    }, [])
    
    return (
        <div>
            <p>{count}</p>
            <button onClick={start}>开始</button>
            <button onClick={stop}>停止</button>
        </div>
    )
}
```

### 1.3 useRef vs Vue ref

| | React useRef | Vue ref |
|---|-------------|---------|
| 响应式 | ❌ 修改不触发渲染 | ✅ 修改触发更新 |
| 用途 | DOM 引用 + 可变存储 | 响应式数据 + DOM 引用 |
| 对应物 | Vue `shallowRef` 更接近 | — |

---

## 二、useMemo & useCallback — 缓存

### 2.1 useMemo — 缓存计算结果

```tsx
function FilteredList({ items, query }: { items: Item[]; query: string }) {
    // ✅ 只在 items 或 query 变化时重新计算
    const filtered = useMemo(() => {
        console.log('重新过滤...')
        return items.filter(item =>
            item.name.toLowerCase().includes(query.toLowerCase())
        )
    }, [items, query])
    
    return <List items={filtered} />
}
```

### 2.2 useCallback — 缓存函数引用

```tsx
function Parent() {
    const [count, setCount] = useState(0)
    
    // ❌ 每次渲染创建新函数 → 子组件每次都重渲染
    const handleClick = () => setCount(prev => prev + 1)
    
    // ✅ 缓存函数引用 → 子组件可以跳过渲染
    const handleClick = useCallback(() => {
        setCount(prev => prev + 1)
    }, [])
    
    return <MemoizedChild onClick={handleClick} />
}

const MemoizedChild = React.memo(({ onClick }: { onClick: () => void }) => {
    console.log('Child rendered')
    return <button onClick={onClick}>Click</button>
})
```

### 2.3 什么时候需要 useMemo/useCallback？

```
需要的场景：
✅ 计算量大的派生数据（排序/过滤大列表）
✅ 作为 props 传给 React.memo 包裹的子组件
✅ 作为 useEffect 的依赖项

不需要的场景：
❌ 简单计算（a + b）
❌ 没有 React.memo 的子组件
❌ 不是任何依赖的值
```

> **Vue 对比**：Vue 的 `computed` 自动缓存，不需要手动指定依赖。React 需要 `useMemo` + 手动依赖数组。

---

## 三、useContext — 跨层级状态

### 3.1 基础用法

```tsx
// 1. 创建 Context
interface ThemeContextType {
    theme: 'light' | 'dark'
    toggleTheme: () => void
}

const ThemeContext = createContext<ThemeContextType | null>(null)

// 2. Provider 提供数据
function ThemeProvider({ children }: { children: React.ReactNode }) {
    const [theme, setTheme] = useState<'light' | 'dark'>('light')
    const toggleTheme = () => setTheme(prev => prev === 'light' ? 'dark' : 'light')
    
    return (
        <ThemeContext.Provider value={{ theme, toggleTheme }}>
            {children}
        </ThemeContext.Provider>
    )
}

// 3. 自定义 Hook 消费（推荐封装）
function useTheme() {
    const context = useContext(ThemeContext)
    if (!context) throw new Error('useTheme must be used within ThemeProvider')
    return context
}

// 4. 在任意子组件使用
function ThemeToggle() {
    const { theme, toggleTheme } = useTheme()
    return <button onClick={toggleTheme}>当前: {theme}</button>
}
```

### 3.2 Context vs Vue Provide/Inject

| | React Context | Vue Provide/Inject |
|---|--------------|-------------------|
| 类型安全 | 需要手动封装 | `InjectionKey<T>` |
| 性能 | Provider value 变化时**所有**消费者重渲染 | 精准追踪依赖 |
| 适用场景 | 主题/语言/认证等低频变化 | 同上 + 组件库内部通信 |

---

## 四、useReducer — 复杂状态管理

```tsx
interface State {
    items: Todo[]
    filter: 'all' | 'active' | 'completed'
    loading: boolean
}

type Action =
    | { type: 'ADD_TODO'; payload: string }
    | { type: 'TOGGLE_TODO'; payload: number }
    | { type: 'DELETE_TODO'; payload: number }
    | { type: 'SET_FILTER'; payload: State['filter'] }
    | { type: 'SET_LOADING'; payload: boolean }

function reducer(state: State, action: Action): State {
    switch (action.type) {
        case 'ADD_TODO':
            return {
                ...state,
                items: [...state.items, { id: Date.now(), text: action.payload, done: false }],
            }
        case 'TOGGLE_TODO':
            return {
                ...state,
                items: state.items.map(item =>
                    item.id === action.payload ? { ...item, done: !item.done } : item
                ),
            }
        case 'DELETE_TODO':
            return {
                ...state,
                items: state.items.filter(item => item.id !== action.payload),
            }
        case 'SET_FILTER':
            return { ...state, filter: action.payload }
        case 'SET_LOADING':
            return { ...state, loading: action.payload }
    }
}

function TodoApp() {
    const [state, dispatch] = useReducer(reducer, {
        items: [],
        filter: 'all',
        loading: false,
    })
    
    return (
        <div>
            <button onClick={() => dispatch({ type: 'ADD_TODO', payload: 'New task' })}>
                添加
            </button>
            {state.items.map(item => (
                <div key={item.id} onClick={() => dispatch({ type: 'TOGGLE_TODO', payload: item.id })}>
                    {item.done ? '✅' : '⬜'} {item.text}
                </div>
            ))}
        </div>
    )
}
```

---

## 五、自定义 Hook

### 5.1 useLocalStorage

```tsx
function useLocalStorage<T>(key: string, initialValue: T) {
    const [value, setValue] = useState<T>(() => {
        const stored = localStorage.getItem(key)
        return stored ? JSON.parse(stored) : initialValue
    })
    
    useEffect(() => {
        localStorage.setItem(key, JSON.stringify(value))
    }, [key, value])
    
    return [value, setValue] as const
}

// 使用
const [theme, setTheme] = useLocalStorage('theme', 'light')
```

### 5.2 useDebounce

```tsx
function useDebounce<T>(value: T, delay = 300): T {
    const [debounced, setDebounced] = useState(value)
    
    useEffect(() => {
        const timer = setTimeout(() => setDebounced(value), delay)
        return () => clearTimeout(timer)
    }, [value, delay])
    
    return debounced
}

// 使用
const [query, setQuery] = useState('')
const debouncedQuery = useDebounce(query, 500)

useEffect(() => {
    if (debouncedQuery) searchUsers(debouncedQuery)
}, [debouncedQuery])
```

### 5.3 useMediaQuery

```tsx
function useMediaQuery(query: string): boolean {
    const [matches, setMatches] = useState(() =>
        typeof window !== 'undefined' ? window.matchMedia(query).matches : false
    )
    
    useEffect(() => {
        const mql = window.matchMedia(query)
        const handler = (e: MediaQueryListEvent) => setMatches(e.matches)
        mql.addEventListener('change', handler)
        return () => mql.removeEventListener('change', handler)
    }, [query])
    
    return matches
}

// 使用
const isMobile = useMediaQuery('(max-width: 768px)')
```

---

## 六、常见面试题

### Q1: useRef 和 useState 的区别？

- `useState`：值变化触发重渲染，适合 UI 数据
- `useRef`：值变化不触发重渲染，适合 DOM 引用和可变存储（定时器 ID、上一次的值等）

### Q2: useCallback 和 useMemo 的关系？

`useCallback(fn, deps)` 等价于 `useMemo(() => fn, deps)`。useCallback 缓存函数本身，useMemo 缓存函数的执行结果。

### Q3: 为什么 useContext 会导致性能问题？

Context value 变化时，所有调用 `useContext(Ctx)` 的组件都会重渲染，即使它只用了 value 中的一个字段。解决方案：拆分 Context、使用 `useMemo`、或使用 Zustand 等外部状态库。

---

## 导航

⬅️ [[02-Hooks核心(useState-useEffect)]] | ➡️ [[04-React状态管理]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
