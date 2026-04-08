---
tags:
  - Frontend
  - Vue3
  - 组件
  - CompositionAPI
  - setup
aliases:
  - 组件化思想与组合式API
  - 组合式API
  - Composition API
  - Vue 组件
phase: 2
---

# 02 - 组件化思想与组合式 API

> **学习目标**：理解 Vue 3 组件的本质，掌握 `<script setup>` 语法和核心组合式 API（ref, computed, watch, 生命周期）。

> [!info] 🔗 关联知识
> - 响应式底层 → [[01-响应式原理(Proxy)|Proxy 依赖收集]]
> - 闭包与 setup → [[01-闭包与作用域链|闭包作用域]]
> - 组件通信进阶 → [[03-组件通信与Pinia状态管理|Props/Emit]]
> - Go 接口 → [[02-接口底层实现|组件就像实现了统一接口的模块]]

---

## 一、什么是组件？

组件 = **一块可复用的 UI 单元**，包含了自己的结构(HTML)、样式(CSS)和逻辑(JS)。

```
传统做法：                        组件化做法：
一个巨大的 index.html              App
+ 一个巨大的 style.css             ├── Header 组件
+ 一个巨大的 main.js               ├── Sidebar 组件
= 无法维护的地狱                    ├── MainContent 组件
                                   │   ├── UserCard 组件
                                   │   └── PostList 组件
                                   └── Footer 组件
```

### Vue 单文件组件 (.vue 文件)

```vue
<!-- UserCard.vue -->
<script setup lang="ts">
// 逻辑区（JavaScript/TypeScript）
import { ref } from 'vue'

const userName = ref('Alice')
</script>

<template>
  <!-- 结构区（HTML 模板） -->
  <div class="card">
    <h2>{{ userName }}</h2>
  </div>
</template>

<style scoped>
/* 样式区（仅作用于当前组件，不会污染其他组件） */
.card {
  padding: 16px;
  border-radius: 8px;
}
</style>
```

> `<script setup>` 是 Vue 3.2+ 的语法糖，省掉了大量模板代码。推荐**始终使用**这种写法。

---

## 二、核心组合式 API

### 2.1 ref 与 reactive（数据声明）

```vue
<script setup lang="ts">
import { ref, reactive } from 'vue'

// ref：基础类型 or 单个值
const count = ref(0)          // 在 JS 中：count.value++
const message = ref('hello')  // 在模板中：{{ message }}（自动解包）

// reactive：对象
const user = reactive({
  name: 'Alice',
  age: 25,
  skills: ['Go', 'Vue']
})
// 直接访问：user.name = 'Bob'
</script>

<template>
  <p>{{ count }}</p>          <!-- 自动显示 ref 的 .value -->
  <p>{{ user.name }}</p>      <!-- 直接用属性名 -->
</template>
```

### 2.2 computed（计算属性）

```vue
<script setup lang="ts">
import { ref, computed } from 'vue'

const firstName = ref('张')
const lastName = ref('三')

// computed：基于已有数据计算得出的派生属性
// 会自动缓存——只有依赖的 ref 变化时才重新计算
const fullName = computed(() => `${firstName.value}${lastName.value}`)

// 对比直接写函数：
// 函数：每次模板渲染都重新执行
// computed：有缓存，依赖不变就不重新算
</script>

<template>
  <p>{{ fullName }}</p>  <!-- "张三" -->
</template>
```

### 2.3 watch 与 watchEffect（侦听器）

```vue
<script setup lang="ts">
import { ref, watch, watchEffect } from 'vue'

const searchQuery = ref('')
const userId = ref(1)

// watch：明确指定监听目标，值变化时执行
watch(searchQuery, (newVal, oldVal) => {
  console.log(`搜索词从 "${oldVal}" 变成了 "${newVal}"`)
  // 发起搜索请求...
})

// 监听多个源
watch([searchQuery, userId], ([newQuery, newId]) => {
  console.log('搜索词或用户ID变了')
})

// watchEffect：自动收集依赖，立即执行一次
// 更像 Vue 内部 effect() 的用法
watchEffect(() => {
  // 只要这个函数内部用到的任何响应式变量变了，就自动重新执行
  console.log(`当前搜索: ${searchQuery.value}, 用户: ${userId.value}`)
})
</script>
```

**选择指南**：
| 场景 | 用哪个 |
|------|--------|
| 需要知道旧值 vs 新值 | `watch` |
| 只关心"变了就执行" | `watchEffect` |
| 需要控制是否立即执行 | `watch` + `{ immediate: true }` |

### 2.4 生命周期钩子

```vue
<script setup lang="ts">
import { onMounted, onUnmounted, onUpdated } from 'vue'

// 组件挂载到 DOM 后（常用于发请求、初始化第三方库）
onMounted(() => {
  console.log('组件已渲染到页面上')
  // 发起初始数据请求
  fetchUserData()
})

// 组件销毁前（清理定时器、解绑事件）
onUnmounted(() => {
  console.log('组件即将被销毁')
  clearInterval(timer)
})

// 组件数据更新并重新渲染后
onUpdated(() => {
  console.log('DOM 已更新')
})
</script>
```

```
生命周期流程:
setup()          ← 最先执行（就是 <script setup> 里的代码）
  ↓
onBeforeMount    ← DOM 还没渲染
  ↓
onMounted        ← DOM 已渲染 ★ 最常用：发请求、操作 DOM
  ↓
onBeforeUpdate   ← 数据变了，DOM 还没更新
  ↓
onUpdated        ← DOM 已更新
  ↓
onBeforeUnmount  ← 组件即将销毁
  ↓
onUnmounted      ← 已销毁 ★ 清理资源
```

---

## 三、模板语法速查

```vue
<template>
  <!-- 文本插值 -->
  <p>{{ message }}</p>

  <!-- 属性绑定 (v-bind 缩写 :) -->
  <img :src="imageUrl" :alt="imageAlt" />
  <div :class="{ active: isActive, 'text-red': hasError }"></div>
  <div :style="{ color: textColor, fontSize: size + 'px' }"></div>

  <!-- 事件绑定 (v-on 缩写 @) -->
  <button @click="handleClick">点击</button>
  <input @input="onInput" @keyup.enter="onSubmit" />

  <!-- 双向绑定 -->
  <input v-model="searchText" />  <!-- 等于 :value + @input 的语法糖 -->

  <!-- 条件渲染 -->
  <div v-if="isLoading">加载中...</div>
  <div v-else-if="error">出错了: {{ error }}</div>
  <div v-else>{{ data }}</div>

  <!-- 列表渲染 -->
  <ul>
    <li v-for="(item, index) in items" :key="item.id">
      {{ index }}. {{ item.name }}
    </li>
  </ul>
</template>
```

> ⚠️ **v-for 必须加 :key**！这是 Vue 识别每个列表项身份的依据，不加会导致诡异的渲染 Bug。

---

## 四、组合式函数 (Composables) —— 逻辑复用

这是 Vue 3 最强大的设计模式，相当于 Go 里把公共逻辑抽取为独立工具函数。

```typescript
// composables/useCounter.ts
import { ref } from 'vue'

export function useCounter(initialValue = 0) {
  const count = ref(initialValue)
  
  function increment() { count.value++ }
  function decrement() { count.value-- }
  function reset() { count.value = initialValue }
  
  return { count, increment, decrement, reset }
}
```

```vue
<!-- 任何组件都可以复用这段逻辑 -->
<script setup lang="ts">
import { useCounter } from '@/composables/useCounter'

const { count, increment, reset } = useCounter(10)
</script>

<template>
  <p>{{ count }}</p>
  <button @click="increment">+1</button>
  <button @click="reset">重置</button>
</template>
```

> **对比 Go**：Composable 函数就像 Go 里的工具包——不依赖全局状态，输入输出明确，哪里需要哪里引入。这比 Vue 2 的 Mixin 方案干净一万倍。

---

## 五、关键要点总结

| 要点 | 描述 |
|------|------|
| 单文件组件 | `.vue` 文件 = template + script + style |
| `<script setup>` | 编译期语法糖，最简洁的写法 |
| ref / reactive | 声明响应式数据 |
| computed | 有缓存的派生数据 |
| watch / watchEffect | 监听变化并执行副作用 |
| Composables | 逻辑复用的最佳模式 |

---

## 导航

⬅️ 上一篇 [[01-响应式原理(Proxy)]] ｜ ➡️ 下一篇 [[03-组件通信与Pinia状态管理]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
