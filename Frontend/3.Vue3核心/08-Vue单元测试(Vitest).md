---
tags:
  - Frontend
  - Vue3
  - Vitest
  - 测试
  - 单元测试
  - 组件测试
aliases:
  - Vue单元测试
  - Vitest
  - 组件测试
  - Pinia测试
phase: 2
---

# 08 - Vue 单元测试 (Vitest)

> **学习目标**：掌握 Vitest 配置、Vue 组件测试、Pinia Store 测试、路由测试、快照测试，以及测试覆盖率与 CI 集成。

> [!info] 🔗 关联知识
> - Composable 测试 → [[07-Composables模式与最佳实践#五、测试 Composable|withSetup 模式]]
> - Pinia → [[03-组件通信与Pinia状态管理|defineStore]]
> - Vue Router → [[04-Vue-Router路由体系|导航守卫]]
> - Go 测试对比 → Go `testing` 包 + `go test`

---

## 一、Vitest 项目配置

### 1.1 安装

```bash
npm install -D vitest @vue/test-utils happy-dom @vitest/coverage-v8
```

### 1.2 vite.config.ts 集成

```typescript
/// <reference types="vitest" />
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
    plugins: [vue()],
    test: {
        globals: true,              // 全局 describe/it/expect
        environment: 'happy-dom',   // DOM 模拟（比 jsdom 快）
        include: ['src/**/*.{test,spec}.{ts,tsx}'],
        coverage: {
            provider: 'v8',
            reporter: ['text', 'html', 'lcov'],
            include: ['src/**/*.{ts,vue}'],
            exclude: ['src/**/*.d.ts', 'src/main.ts'],
            thresholds: {
                branches: 80,
                functions: 80,
                lines: 80,
            },
        },
        setupFiles: ['./src/test/setup.ts'],
    },
})
```

### 1.3 全局 setup

```typescript
// src/test/setup.ts
import { config } from '@vue/test-utils'
import { createTestingPinia } from '@pinia/testing'

// 全局插件
config.global.plugins = [
    createTestingPinia({ createSpy: vi.fn }),
]

// 全局 stubs
config.global.stubs = {
    RouterLink: true,
    RouterView: true,
}

// 清理
afterEach(() => {
    vi.restoreAllMocks()
    localStorage.clear()
})
```

---

## 二、组件测试

### 2.1 基础渲染测试

```typescript
// components/__tests__/HelloWorld.test.ts
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import HelloWorld from '../HelloWorld.vue'

describe('HelloWorld', () => {
    it('renders message', () => {
        const wrapper = mount(HelloWorld, {
            props: { msg: 'Hello Vitest' },
        })
        expect(wrapper.text()).toContain('Hello Vitest')
    })
    
    it('renders with default props', () => {
        const wrapper = mount(HelloWorld)
        expect(wrapper.exists()).toBe(true)
    })
})
```

### 2.2 事件测试

```typescript
// components/__tests__/Counter.test.ts
import { mount } from '@vue/test-utils'
import Counter from '../Counter.vue'

describe('Counter', () => {
    it('increments count on click', async () => {
        const wrapper = mount(Counter)
        
        expect(wrapper.find('[data-testid="count"]').text()).toBe('0')
        
        await wrapper.find('[data-testid="increment"]').trigger('click')
        expect(wrapper.find('[data-testid="count"]').text()).toBe('1')
        
        await wrapper.find('[data-testid="increment"]').trigger('click')
        expect(wrapper.find('[data-testid="count"]').text()).toBe('2')
    })
    
    it('emits update event', async () => {
        const wrapper = mount(Counter)
        
        await wrapper.find('[data-testid="increment"]').trigger('click')
        
        expect(wrapper.emitted('update')).toBeTruthy()
        expect(wrapper.emitted('update')![0]).toEqual([1])
    })
})
```

### 2.3 异步组件测试

```typescript
import { mount, flushPromises } from '@vue/test-utils'
import UserProfile from '../UserProfile.vue'

// Mock API
vi.mock('@/api/user', () => ({
    userApi: {
        getById: vi.fn().mockResolvedValue({
            id: 1,
            name: 'Alice',
            email: 'alice@test.com',
        }),
    },
}))

describe('UserProfile', () => {
    it('loads and displays user data', async () => {
        const wrapper = mount(UserProfile, {
            props: { userId: 1 },
        })
        
        // 初始状态：loading
        expect(wrapper.find('.loading').exists()).toBe(true)
        
        // 等待异步操作完成
        await flushPromises()
        
        // 数据渲染
        expect(wrapper.find('.loading').exists()).toBe(false)
        expect(wrapper.text()).toContain('Alice')
        expect(wrapper.text()).toContain('alice@test.com')
    })
})
```

### 2.4 表单测试

```typescript
import { mount } from '@vue/test-utils'
import LoginForm from '../LoginForm.vue'

describe('LoginForm', () => {
    it('submits form with correct data', async () => {
        const wrapper = mount(LoginForm)
        
        // 填写表单
        await wrapper.find('input[name="email"]').setValue('alice@test.com')
        await wrapper.find('input[name="password"]').setValue('123456')
        
        // 提交
        await wrapper.find('form').trigger('submit.prevent')
        
        // 验证 emit
        const submitEvents = wrapper.emitted('submit')!
        expect(submitEvents).toHaveLength(1)
        expect(submitEvents[0][0]).toEqual({
            email: 'alice@test.com',
            password: '123456',
        })
    })
    
    it('shows validation error for empty email', async () => {
        const wrapper = mount(LoginForm)
        
        await wrapper.find('form').trigger('submit.prevent')
        
        expect(wrapper.find('.error').text()).toContain('邮箱不能为空')
    })
})
```

---

## 三、Pinia Store 测试

### 3.1 安装测试工具

```bash
npm install -D @pinia/testing
```

### 3.2 测试 Store

```typescript
// stores/__tests__/user.test.ts
import { describe, it, expect, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useUserStore } from '../user'

describe('useUserStore', () => {
    beforeEach(() => {
        setActivePinia(createPinia())
    })
    
    it('has correct initial state', () => {
        const store = useUserStore()
        expect(store.user).toBeNull()
        expect(store.isLoggedIn).toBe(false)
    })
    
    it('logs in user', async () => {
        const store = useUserStore()
        
        await store.login({ email: 'alice@test.com', password: '123456' })
        
        expect(store.user).not.toBeNull()
        expect(store.user!.name).toBe('Alice')
        expect(store.isLoggedIn).toBe(true)
    })
    
    it('logs out user', async () => {
        const store = useUserStore()
        await store.login({ email: 'alice@test.com', password: '123456' })
        
        store.logout()
        
        expect(store.user).toBeNull()
        expect(store.isLoggedIn).toBe(false)
    })
})
```

### 3.3 在组件测试中 Mock Store

```typescript
import { mount } from '@vue/test-utils'
import { createTestingPinia } from '@pinia/testing'
import UserHeader from '../UserHeader.vue'
import { useUserStore } from '@/stores/user'

describe('UserHeader', () => {
    it('shows user name when logged in', () => {
        const wrapper = mount(UserHeader, {
            global: {
                plugins: [
                    createTestingPinia({
                        initialState: {
                            user: {
                                user: { id: 1, name: 'Alice' },
                            },
                        },
                    }),
                ],
            },
        })
        
        expect(wrapper.text()).toContain('Alice')
    })
    
    it('shows login button when not logged in', () => {
        const wrapper = mount(UserHeader, {
            global: {
                plugins: [createTestingPinia()],
            },
        })
        
        expect(wrapper.find('[data-testid="login-btn"]').exists()).toBe(true)
    })
})
```

---

## 四、路由测试

```typescript
import { mount } from '@vue/test-utils'
import { createRouter, createWebHistory } from 'vue-router'
import App from '../App.vue'

const routes = [
    { path: '/', component: { template: '<div>Home</div>' } },
    { path: '/about', component: { template: '<div>About</div>' } },
]

describe('Router', () => {
    it('navigates to about page', async () => {
        const router = createRouter({
            history: createWebHistory(),
            routes,
        })
        
        router.push('/')
        await router.isReady()
        
        const wrapper = mount(App, {
            global: { plugins: [router] },
        })
        
        expect(wrapper.html()).toContain('Home')
        
        await router.push('/about')
        expect(wrapper.html()).toContain('About')
    })
})
```

---

## 五、快照测试

```typescript
describe('Button', () => {
    it('matches snapshot — primary', () => {
        const wrapper = mount(Button, {
            props: { variant: 'primary' },
            slots: { default: '点击我' },
        })
        expect(wrapper.html()).toMatchSnapshot()
    })
    
    it('matches snapshot — disabled', () => {
        const wrapper = mount(Button, {
            props: { variant: 'primary', disabled: true },
            slots: { default: '不可点击' },
        })
        expect(wrapper.html()).toMatchSnapshot()
    })
})

// 首次运行会生成 __snapshots__/Button.test.ts.snap
// 后续运行会对比，不一致则报错
// 更新快照：npx vitest --update
```

---

## 六、测试覆盖率与 CI

### 6.1 运行命令

```bash
# 运行所有测试
npx vitest

# 监听模式（开发时）
npx vitest --watch

# 单次运行（CI 环境）
npx vitest run

# 生成覆盖率报告
npx vitest run --coverage

# 只运行特定文件
npx vitest run src/components/__tests__/Button.test.ts
```

### 6.2 GitHub Actions CI

```yaml
# .github/workflows/test.yml
name: Test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 20
          cache: 'npm'
      - run: npm ci
      - run: npx vitest run --coverage
      - uses: codecov/codecov-action@v3
        with:
          files: coverage/lcov.info
```

---

## 七、与 Go 测试对比

| 方面 | Vitest (Vue) | Go testing |
|------|-------------|------------|
| 测试文件 | `*.test.ts` / `*.spec.ts` | `*_test.go` |
| 运行 | `npx vitest` | `go test ./...` |
| 断言 | `expect(x).toBe(y)` | `if x != y { t.Error() }` |
| Mock | `vi.fn()` / `vi.mock()` | 接口 + 手写 mock |
| 覆盖率 | `--coverage` → v8/istanbul | `-cover` → 内置 |
| 表驱动 | `it.each([...])` | `for _, tt := range tests` |
| 基准测试 | `bench` (vitest bench) | `func BenchmarkXxx` |

---

## 八、常见面试题

### Q1: mount 和 shallowMount 的区别？

- **mount**：完整渲染，包括所有子组件
- **shallowMount**：浅渲染，子组件被 stub 替代
- 单元测试用 `shallowMount`（隔离），集成测试用 `mount`

### Q2: 如何测试异步组件？

使用 `flushPromises()` 等待所有 Promise resolve，或者 `await nextTick()` 等待 DOM 更新。

### Q3: 快照测试的优缺点？

- **优点**：快速发现 UI 变更，代码量少
- **缺点**：容易产生大量无意义更新，可能掩盖真正问题
- **建议**：只对稳定的小组件用快照，复杂组件用行为测试

---

## 导航

⬅️ [[07-Composables模式与最佳实践]] | ➡️ 工程化系列 | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
