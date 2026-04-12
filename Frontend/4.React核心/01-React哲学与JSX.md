---
tags:
  - Frontend
  - React
  - JSX
  - 虚拟DOM
  - 单向数据流
aliases:
  - React哲学与JSX
  - React基础
  - JSX语法
phase: 2
---

# 01 - React 哲学与 JSX

> **学习目标**：理解 React 的核心哲学（UI = f(state)）、JSX 语法本质、组件思维模型，以及与 Vue 的思维差异。

> [!info] 🔗 关联知识
> - Vue 组件对比 → [[../3.Vue3核心/02-组件化思想与组合式API|Vue 组合式 API]]
> - 虚拟 DOM → [[../3.Vue3核心/02-虚拟DOM与Diff算法|Vue Diff 对比]]
> - TS 集成 → [[../2.TypeScript/05-TS与框架集成|React + TS]]
> - JS 闭包 → [[../1.JavaScript进阶/01-闭包与作用域链|Hooks 中的闭包]]

---

## 一、React 核心哲学

### 1.1 UI = f(state)

```
React 的世界观：
  UI 是状态的纯函数映射

  state → render() → UI
  state 变化 → 重新 render → 新 UI → Diff → 最小 DOM 更新
```

| 概念 | React | Vue |
|------|-------|-----|
| 核心理念 | UI = f(state)，一切皆 JS | 模板 + 响应式数据绑定 |
| 数据流 | **单向**：props ↓，callback ↑ | 支持双向绑定 v-model |
| 更新机制 | 整个组件重新执行函数 | 精确追踪依赖，只更新变化部分 |
| 模板 | JSX（JS 表达式） | HTML 模板 + 指令 |
| 风格 | 一切在 JS 中（CSS-in-JS） | 单文件组件（SFC） |

### 1.2 React 的思维模型

```
Vue 思维：                       React 思维：
"声明响应式数据，模板自动更新"       "描述 UI 长什么样，状态变了重新描述"

const count = ref(0)              const [count, setCount] = useState(0)
// 修改 count，模板自动更新         // setCount → 重新执行整个函数 → 返回新 JSX
```

---

## 二、JSX 语法

### 2.1 JSX 本质 = JavaScript 表达式

```tsx
// JSX 编译后 = React.createElement() 调用
// 之前：
const element = React.createElement('h1', { className: 'title' }, 'Hello')

// 现在用 JSX：
const element = <h1 className="title">Hello</h1>

// JSX 里可以嵌入任意 JS 表达式
const name = 'Alice'
const element = <h1>Hello, {name.toUpperCase()}!</h1>
```

### 2.2 JSX vs Vue 模板

```tsx
// === 条件渲染 ===

// React: JS 三元表达式
function Greeting({ isLoggedIn }: { isLoggedIn: boolean }) {
    return isLoggedIn ? <Dashboard /> : <Login />
}

// Vue: v-if 指令
// <Dashboard v-if="isLoggedIn" />
// <Login v-else />
```

```tsx
// === 列表渲染 ===

// React: Array.map()
function UserList({ users }: { users: User[] }) {
    return (
        <ul>
            {users.map(user => (
                <li key={user.id}>{user.name}</li>
            ))}
        </ul>
    )
}

// Vue: v-for 指令
// <li v-for="user in users" :key="user.id">{{ user.name }}</li>
```

```tsx
// === 事件处理 ===

// React: camelCase + 函数引用
<button onClick={handleClick}>Click</button>
<button onClick={() => handleDelete(id)}>Delete</button>

// Vue: v-on 指令
// <button @click="handleClick">Click</button>
// <button @click="handleDelete(id)">Delete</button>
```

### 2.3 JSX 注意事项

```tsx
// 1. className 而非 class
<div className="container">...</div>

// 2. htmlFor 而非 for
<label htmlFor="email">Email</label>

// 3. style 是对象，camelCase
<div style={{ backgroundColor: 'red', fontSize: '16px' }}>...</div>

// 4. 必须有唯一根元素（或用 Fragment）
function App() {
    return (
        <>  {/* Fragment 简写 */}
            <Header />
            <Main />
            <Footer />
        </>
    )
}

// 5. 组件必须大写开头
function MyButton() { ... }  // ✅
function myButton() { ... }  // ❌ 会被当作 HTML 标签
```

---

## 三、组件基础

### 3.1 函数组件（现代 React 唯一写法）

```tsx
// 最简单的组件
function Welcome({ name }: { name: string }) {
    return <h1>Hello, {name}</h1>
}

// 使用
<Welcome name="Alice" />
```

### 3.2 Props

```tsx
interface CardProps {
    title: string
    description?: string
    variant?: 'default' | 'outlined' | 'elevated'
    children: React.ReactNode        // 等价于 Vue 的默认插槽
    footer?: React.ReactNode         // 等价于 Vue 的具名插槽
    onClose?: () => void
}

function Card({ title, description, variant = 'default', children, footer, onClose }: CardProps) {
    return (
        <div className={`card card-${variant}`}>
            <div className="card-header">
                <h3>{title}</h3>
                {onClose && <button onClick={onClose}>×</button>}
            </div>
            {description && <p className="card-desc">{description}</p>}
            <div className="card-body">{children}</div>
            {footer && <div className="card-footer">{footer}</div>}
        </div>
    )
}

// 使用
<Card title="用户信息" onClose={() => setOpen(false)} footer={<button>保存</button>}>
    <p>这里是内容（children = Vue 默认插槽）</p>
</Card>
```

### 3.3 Children vs Slots 对比

| Vue | React | 说明 |
|-----|-------|------|
| `<slot />` | `{children}` | 默认内容区域 |
| `<slot name="header" />` | `{header}` (props) | 具名区域 |
| `<slot :data="item" />` | `renderItem(item)` (render prop) | 作用域传递 |

---

## 四、React 渲染机制

```
组件调用流程：
1. 初始渲染：React 调用组件函数 → 返回 JSX → 创建虚拟 DOM → 挂载到真实 DOM
2. 更新：setState → React 重新调用组件函数 → 新 JSX → Diff → 更新变化的 DOM
3. 卸载：组件从树中移除 → 清理副作用
```

```tsx
function Counter() {
    console.log('Counter 被调用了') // 每次 state 变化都会打印
    const [count, setCount] = useState(0)
    
    return (
        <div>
            <p>{count}</p>
            <button onClick={() => setCount(count + 1)}>+1</button>
        </div>
    )
}

// 点击按钮 → setCount(1) → Counter() 重新执行 → 返回新 JSX → Diff → 更新 <p>
```

> **关键区别**：Vue 组件的 setup 只执行一次，后续靠 Proxy 追踪更新；React 函数组件**每次更新都完整执行**。

---

## 五、常见面试题

### Q1: 为什么 React 选择 JSX 而不是模板？

- JSX = JavaScript，可以使用 JS 全部表达能力（map、filter、三元、IIFE）
- 类型安全：TSX 天然享受 TypeScript 支持
- 没有额外的模板语法（v-if、v-for 等指令）需要学习
- 缺点：对设计师不友好，条件渲染可读性不如模板

### Q2: React 和 Vue 最本质的区别？

- **React**：运行时框架，每次更新重新执行组件函数，靠 Fiber + Reconciler 做调度
- **Vue**：编译时 + 运行时框架，编译器标记静态节点，运行时靠 Proxy 精准追踪依赖
- React 更灵活（一切皆 JS），Vue 更智能（编译优化 + 自动依赖追踪）

### Q3: key 在 React 和 Vue 中的作用一样吗？

一样。都是帮助 Diff 算法识别列表项的唯一标识，避免不必要的 DOM 操作。都不应使用 index 作为 key（除非列表不会重排）。

---

## 导航

➡️ [[02-Hooks核心(useState-useEffect)]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
