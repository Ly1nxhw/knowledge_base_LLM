---
tags:
  - Frontend
  - React
  - 性能优化
  - React.memo
  - Testing Library
  - Suspense
aliases:
  - React性能优化
  - React测试
  - React.memo
  - 并发模式
phase: 2
---

# 06 - React 性能优化与测试

> **学习目标**：掌握 React.memo、Suspense、并发特性等性能优化手段，以及 Testing Library 的组件测试方法。

> [!info] 🔗 关联知识
> - Hooks 缓存 → [[03-高级Hooks与自定义Hook#二、useMemo & useCallback|useMemo/useCallback]]
> - Vue 性能对比 → [[../3.Vue3核心/06-性能优化实战|Vue 性能优化]]
> - Vue 测试 → [[../3.Vue3核心/08-Vue单元测试(Vitest)|Vitest]]

---

## 一、React.memo — 跳过不必要渲染

```tsx
// 默认：父组件渲染 → 子组件也渲染（即使 props 没变）
// React.memo：props 没变 → 跳过渲染

const UserCard = React.memo(function UserCard({ user }: { user: User }) {
    console.log('UserCard rendered')
    return <div>{user.name}</div>
})

// 自定义比较函数
const ExpensiveList = React.memo(
    function ExpensiveList({ items }: { items: Item[] }) {
        return <div>{/* 复杂渲染 */}</div>
    },
    (prevProps, nextProps) => {
        // 返回 true = 跳过渲染（props 相同）
        return prevProps.items.length === nextProps.items.length
    },
)
```

---

## 二、React Suspense — 异步加载

### 2.1 懒加载组件

```tsx
const Dashboard = lazy(() => import('./pages/Dashboard'))

function App() {
    return (
        <Suspense fallback={<Loading />}>
            <Dashboard />
        </Suspense>
    )
}
```

### 2.2 嵌套 Suspense（细粒度 loading）

```tsx
function Page() {
    return (
        <div>
            <Suspense fallback={<HeaderSkeleton />}>
                <Header />
            </Suspense>
            
            <div className="flex">
                <Suspense fallback={<SidebarSkeleton />}>
                    <Sidebar />
                </Suspense>
                
                <Suspense fallback={<ContentSkeleton />}>
                    <MainContent />
                </Suspense>
            </div>
        </div>
    )
}
```

---

## 三、React 18+ 并发特性

### 3.1 useTransition — 非紧急更新

```tsx
function SearchPage() {
    const [query, setQuery] = useState('')
    const [results, setResults] = useState<Item[]>([])
    const [isPending, startTransition] = useTransition()
    
    function handleChange(e: React.ChangeEvent<HTMLInputElement>) {
        const value = e.target.value
        setQuery(value)               // 紧急：立即更新输入框
        
        startTransition(() => {
            setResults(filterItems(value))  // 非紧急：可以延迟
        })
    }
    
    return (
        <div>
            <input value={query} onChange={handleChange} />
            {isPending && <span>搜索中...</span>}
            <List items={results} />
        </div>
    )
}
```

### 3.2 useDeferredValue — 延迟值

```tsx
function SearchResults({ query }: { query: string }) {
    // 紧急更新不等它，空闲时再更新
    const deferredQuery = useDeferredValue(query)
    const isStale = query !== deferredQuery
    
    const results = useMemo(() => filterItems(deferredQuery), [deferredQuery])
    
    return (
        <div style={{ opacity: isStale ? 0.5 : 1 }}>
            {results.map(item => <Item key={item.id} {...item} />)}
        </div>
    )
}
```

---

## 四、性能优化检查清单

| 优化手段 | 何时使用 | React | Vue |
|---------|---------|-------|-----|
| 跳过子组件渲染 | 子组件渲染开销大 | `React.memo` | 自动（Proxy 追踪） |
| 缓存计算 | 排序/过滤大数组 | `useMemo` | `computed`（自动） |
| 缓存回调 | 传给 memo 子组件 | `useCallback` | 不需要 |
| 虚拟滚动 | 长列表 | `@tanstack/react-virtual` | `vue-virtual-scroller` |
| 懒加载 | 非首屏组件 | `React.lazy` | `defineAsyncComponent` |
| 优先级调度 | 输入 + 搜索 | `useTransition` | 不需要（精准更新） |

---

## 五、Testing Library 测试

### 5.1 安装

```bash
npm install -D vitest @testing-library/react @testing-library/jest-dom @testing-library/user-event
```

### 5.2 基础组件测试

```tsx
// components/__tests__/Button.test.tsx
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Button } from '../Button'

describe('Button', () => {
    it('renders text', () => {
        render(<Button>Click me</Button>)
        expect(screen.getByText('Click me')).toBeInTheDocument()
    })
    
    it('calls onClick', async () => {
        const handleClick = vi.fn()
        render(<Button onClick={handleClick}>Click</Button>)
        
        await userEvent.click(screen.getByText('Click'))
        expect(handleClick).toHaveBeenCalledTimes(1)
    })
    
    it('is disabled when loading', () => {
        render(<Button loading>Submit</Button>)
        expect(screen.getByRole('button')).toBeDisabled()
    })
})
```

### 5.3 异步测试

```tsx
import { render, screen, waitFor } from '@testing-library/react'

// Mock fetch
global.fetch = vi.fn().mockResolvedValue({
    ok: true,
    json: () => Promise.resolve([
        { id: 1, name: 'Alice' },
        { id: 2, name: 'Bob' },
    ]),
})

describe('UserList', () => {
    it('loads and displays users', async () => {
        render(<UserList />)
        
        expect(screen.getByText('Loading...')).toBeInTheDocument()
        
        await waitFor(() => {
            expect(screen.getByText('Alice')).toBeInTheDocument()
            expect(screen.getByText('Bob')).toBeInTheDocument()
        })
    })
})
```

### 5.4 表单测试

```tsx
describe('LoginForm', () => {
    it('submits with correct data', async () => {
        const handleSubmit = vi.fn()
        render(<LoginForm onSubmit={handleSubmit} />)
        
        const user = userEvent.setup()
        await user.type(screen.getByLabelText('Email'), 'alice@test.com')
        await user.type(screen.getByLabelText('Password'), '123456')
        await user.click(screen.getByRole('button', { name: '登录' }))
        
        expect(handleSubmit).toHaveBeenCalledWith({
            email: 'alice@test.com',
            password: '123456',
        })
    })
})
```

### 5.5 Testing Library vs Vue Test Utils

| | Testing Library (React) | Vue Test Utils |
|---|------------------------|----------------|
| 理念 | 像用户一样测试（按角色/文本查找） | 可以直接访问组件内部 |
| 查询 | `getByRole` / `getByText` | `find` / `get` + CSS 选择器 |
| 事件 | `userEvent.click()` | `wrapper.trigger('click')` |
| 断言 | `toBeInTheDocument()` | `wrapper.text()` |
| 风格 | 黑盒测试 | 白盒 + 黑盒 |

---

## 六、常见面试题

### Q1: React.memo 和 Vue 的更新机制有什么区别？

React 默认父组件更新 → 所有子组件重新执行，需要 `React.memo` 手动优化。Vue 靠 Proxy 精准追踪依赖，自动跳过不需要更新的组件。

### Q2: useTransition 和 setTimeout 的区别？

`useTransition` 是 React 调度器管理的优先级机制，可被更高优先级的更新打断；`setTimeout` 是宏任务，一旦执行就不可中断。

### Q3: Testing Library 为什么推荐 getByRole 而不是 className？

`getByRole` 基于 ARIA 角色查询，更接近真实用户的使用方式，也能保证组件的无障碍性。

---

## 导航

⬅️ [[05-React-Router与数据加载]] | ➡️ Node.js 系列 | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
