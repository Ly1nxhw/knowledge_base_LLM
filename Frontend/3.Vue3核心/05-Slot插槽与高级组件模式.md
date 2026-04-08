---
tags:
  - Frontend
  - Vue3
  - Slot
  - 组件
aliases:
  - Slot插槽与高级组件模式
  - Vue 插槽
  - Slot
  - 作用域插槽
phase: 2
---

# 05 - Slot 插槽与高级组件模式

> **学习目标**：掌握 Vue 3 的插槽机制——组件的"留白"能力，理解如何让组件既可复用又可定制。

> [!info] 🔗 关联知识
> - 组件基础 → [[02-组件化思想与组合式API|组件定义]]
> - Props 传数据 vs Slot 传结构 → [[03-组件通信与Pinia状态管理|Props]]
> - Go 接口设计类比 → [[02-接口底层实现|接口抽象]]

---

## 一、为什么需要 Slot？

Props 能传**数据**，但不能传 **HTML 结构**。

```
场景：你封装了一个 Card 组件，希望：
- Card A 里面放一段文字
- Card B 里面放一个图表
- Card C 里面放一个表单

如果用 Props：你得传 type="text" | "chart" | "form"
然后在组件里写一堆 v-if... 太丑了！

Slot 的思路：Card 组件只负责外壳（卡片样式），
           里面放什么由使用者决定。
```

---

## 二、默认插槽 (Default Slot)

### 组件定义

```vue
<!-- BaseCard.vue -->
<template>
  <div class="rounded-xl bg-slate-800 p-6 shadow-lg">
    <slot />  <!-- 这里就是"留白区域"，使用者填什么就渲染什么 -->
  </div>
</template>
```

### 使用

```vue
<template>
  <!-- 卡片 A：放文字 -->
  <BaseCard>
    <h2>标题</h2>
    <p>这是一段描述文字</p>
  </BaseCard>

  <!-- 卡片 B：放图表 -->
  <BaseCard>
    <ChartComponent :data="chartData" />
  </BaseCard>
</template>
```

### 默认内容（后备内容）

```vue
<!-- BaseCard.vue -->
<template>
  <div class="card">
    <slot>
      <!-- 如果使用者什么都不传，就显示这个 -->
      <p class="text-slate-500">暂无内容</p>
    </slot>
  </div>
</template>
```

---

## 三、具名插槽 (Named Slots)

一个组件可以有**多个插槽**，通过名字区分。

### 组件定义

```vue
<!-- PageLayout.vue -->
<template>
  <div class="min-h-screen flex flex-col">
    <header class="bg-slate-900 p-4">
      <slot name="header" />       <!-- 头部插槽 -->
    </header>
    
    <main class="flex-1 p-6">
      <slot />                     <!-- 默认插槽（主内容） -->
    </main>
    
    <footer class="bg-slate-900 p-4 text-center">
      <slot name="footer">
        <p>© 2026 默认页脚</p>     <!-- 后备内容 -->
      </slot>
    </footer>
  </div>
</template>
```

### 使用

```vue
<template>
  <PageLayout>
    <!-- 用 #name 指定往哪个插槽里塞内容 -->
    <template #header>
      <nav class="flex gap-4">
        <a href="/">首页</a>
        <a href="/about">关于</a>
      </nav>
    </template>

    <!-- 默认插槽不需要 template 包裹 -->
    <h1>页面主体内容</h1>
    <p>这里是正文...</p>

    <template #footer>
      <p>自定义页脚 - 做了很酷的事</p>
    </template>
  </PageLayout>
</template>
```

> `#header` 是 `v-slot:header` 的缩写。

---

## 四、作用域插槽 (Scoped Slots)

有时候，组件内部有数据，需要"暴露"给使用者来决定怎么渲染。

### 场景

```
你的 UserList 组件负责：获取用户列表、处理分页加载
使用者负责：决定每个用户长什么样（简洁卡片 or 详细表格行）
```

### 组件定义

```vue
<!-- UserList.vue -->
<script setup lang="ts">
import { ref, onMounted } from 'vue'

interface User { id: number; name: string; avatar: string }

const users = ref<User[]>([])
const loading = ref(true)

onMounted(async () => {
  const res = await fetch('/api/users')
  users.value = await res.json()
  loading.value = false
})
</script>

<template>
  <div v-if="loading">加载中...</div>
  <ul v-else>
    <li v-for="user in users" :key="user.id">
      <!-- 把 user 数据"暴露"给父组件 -->
      <slot :user="user" :index="index" />
    </li>
  </ul>
</template>
```

### 使用

```vue
<template>
  <!-- 方式 A：简洁卡片 -->
  <UserList v-slot="{ user }">
    <div class="flex items-center gap-2">
      <img :src="user.avatar" class="w-8 h-8 rounded-full" />
      <span>{{ user.name }}</span>
    </div>
  </UserList>

  <!-- 方式 B：详细表格行 -->
  <UserList v-slot="{ user, index }">
    <div class="grid grid-cols-3">
      <span>{{ index + 1 }}</span>
      <span>{{ user.name }}</span>
      <button @click="editUser(user.id)">编辑</button>
    </div>
  </UserList>
</template>
```

> **核心理解**：作用域插槽 = 组件说"我有这些数据，你来决定怎么渲染"。就像 Go 中传入一个**回调函数**让调用者自定义行为。

---

## 五、组件上的 v-model（双向绑定语法糖）

在自定义组件上使用 `v-model`，本质是 Props + Emit 的语法糖：

```vue
<!-- CustomInput.vue -->
<script setup lang="ts">
const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
</script>

<template>
  <input
    :value="modelValue"
    @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    class="rounded-lg border border-slate-600 bg-slate-800 px-4 py-2 text-white"
  />
</template>
```

```vue
<!-- 使用方（写法极简） -->
<template>
  <CustomInput v-model="searchQuery" />
  <!-- 等价于：
  <CustomInput 
    :modelValue="searchQuery" 
    @update:modelValue="searchQuery = $event" 
  /> -->
</template>
```

### 多个 v-model

```vue
<UserForm 
  v-model:name="formData.name"
  v-model:email="formData.email"
/>
```

---

## 六、关键要点总结

| 模式 | 用途 | 核心语法 |
|------|------|---------|
| 默认插槽 | 让组件内容可定制 | `<slot />` |
| 具名插槽 | 多个定制区域 | `<slot name="x" />` + `<template #x>` |
| 作用域插槽 | 子组件暴露数据给父组件渲染 | `<slot :data="x" />` + `v-slot="{ data }"` |
| 组件 v-model | 双向绑定语法糖 | `modelValue` prop + `update:modelValue` emit |

---

## 导航

⬅️ 上一篇 [[04-Vue-Router路由体系]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
