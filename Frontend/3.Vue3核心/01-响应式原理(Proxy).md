---
tags:
  - Frontend
  - Vue3
  - 响应式
  - Proxy
aliases:
  - 响应式原理
  - Vue 响应式
  - Proxy 原理
  - 依赖收集
phase: 2
---

# 01 - 响应式原理 (Proxy)

> **学习目标**：理解 Vue 3 的核心魔法——为什么改了数据页面就自动更新？底层的 Proxy 拦截与依赖收集机制是怎么工作的。

> [!info] 🔗 关联知识
> - JS 对象基础 → [[02-原型链与ES6类|对象与属性]]
> - 闭包用于收集依赖 → [[01-闭包与作用域链|闭包]]
> - 异步更新队列 → [[03-事件循环(EventLoop)与异步|微任务]]
> - Go 对比思考 → 无自动响应式，Go 手动管理状态

---

## 一、问题的起点

没有框架的原始做法：

```javascript
// 手动写法：改了数据后，必须自己去更新 DOM
let count = 0;
const el = document.querySelector("#count");

function increment() {
    count++;
    el.innerText = count;  // 每次都要手动同步 DOM ← 繁琐且容易漏
}
```

**Vue 的承诺**：你只管改数据，页面自己变。

```javascript
// Vue 写法
const count = ref(0);
// 模板中 {{ count }} 会自动更新，你永远不需要碰 DOM
count.value++;  // 页面自动变了！
```

这种"改数据 → 页面自动变"的能力，就是**响应式 (Reactivity)**。

---

## 二、Proxy —— 响应式的底层引擎

### 2.1 什么是 Proxy？

Proxy 是 ES6 提供的"对象劫持器"。它可以在你读取/修改对象属性时，偷偷插入自定义逻辑。

```javascript
const original = { name: "Alice", age: 25 };

const proxy = new Proxy(original, {
    // 当读取属性时触发
    get(target, key) {
        console.log(`📖 读取了 ${key}`);
        return target[key];
    },
    // 当修改属性时触发
    set(target, key, value) {
        console.log(`✏️ 修改了 ${key}: ${target[key]} → ${value}`);
        target[key] = value;
        return true;
    }
});

proxy.name;          // 控制台: 📖 读取了 name
proxy.age = 26;      // 控制台: ✏️ 修改了 age: 25 → 26
```

> **关键洞察**：Vue 3 就是用 Proxy 包裹了你的数据对象。当模板渲染时"读取"数据 → 记录依赖；当你"修改"数据 → 通知更新。

### 2.2 对比 Vue 2 的 Object.defineProperty

| 特性 | Vue 2 (defineProperty) | Vue 3 (Proxy) |
|------|----------------------|---------------|
| 监听新增属性 | ❌ 不行，需要 `Vue.set()` | ✅ 自动监听 |
| 监听数组索引 | ❌ 需要特殊处理 | ✅ 自然支持 |
| 监听删除属性 | ❌ 不行 | ✅ `deleteProperty` trap |
| 性能 | 递归遍历所有属性（初始化慢） | 懒代理（用到才代理） |

---

## 三、依赖收集与派发更新

这是 Vue 响应式的**核心算法**。只有理解了这一步，才算真正明白框架在干什么。

### 3.1 完整流程

```
┌──────────────────────────────────────────────────────────┐
│                    Vue 响应式系统                          │
│                                                          │
│   ① 组件渲染（读取数据）  ──→  Proxy 的 get 拦截          │
│                                   │                      │
│                              ② 收集依赖                   │
│                          "这个组件用到了 count"             │
│                          把组件的更新函数存起来              │
│                                   │                      │
│                              记录到 deps Map 中            │
│                                                          │
│   ③ 用户修改数据        ──→  Proxy 的 set 拦截             │
│      count.value++              │                        │
│                              ④ 派发更新                   │
│                          "count 变了，看看谁依赖它"         │
│                          从 deps Map 中找到组件更新函数      │
│                          排入微任务队列异步执行              │
│                                   │                      │
│                              ⑤ 组件重新渲染                │
│                          页面显示最新的 count 值            │
└──────────────────────────────────────────────────────────┘
```

### 3.2 简化版实现（帮助理解原理）

```javascript
// 全局变量：当前正在执行的"副作用函数"（比如组件的渲染函数）
let activeEffect = null;

// 依赖存储：Map<target, Map<key, Set<effect>>>
const targetMap = new WeakMap();

// 收集依赖
function track(target, key) {
    if (!activeEffect) return;
    let depsMap = targetMap.get(target);
    if (!depsMap) targetMap.set(target, (depsMap = new Map()));
    let deps = depsMap.get(key);
    if (!deps) depsMap.set(key, (deps = new Set()));
    deps.add(activeEffect);  // 把当前副作用函数记下来
}

// 派发更新
function trigger(target, key) {
    const depsMap = targetMap.get(target);
    if (!depsMap) return;
    const deps = depsMap.get(key);
    if (deps) deps.forEach(effect => effect());  // 重新执行所有依赖这个 key 的函数
}

// 创建响应式对象
function reactive(obj) {
    return new Proxy(obj, {
        get(target, key) {
            track(target, key);      // 读取时收集
            return target[key];
        },
        set(target, key, value) {
            target[key] = value;
            trigger(target, key);    // 修改时触发
            return true;
        }
    });
}

// 注册副作用函数
function effect(fn) {
    activeEffect = fn;
    fn();                // 执行一次，触发 get → 收集依赖
    activeEffect = null;
}

// ---- 使用 ----
const state = reactive({ count: 0 });

effect(() => {
    // 这个函数读取了 state.count → 被收集为 count 的依赖
    console.log("页面显示:", state.count);
});
// 输出: "页面显示: 0"

state.count = 1;
// 自动输出: "页面显示: 1"   ← 没有手动调用！魔法生效了
```

---

## 四、ref 与 reactive 的区别

```javascript
import { ref, reactive } from 'vue';

// ref：包装单个值（基础类型或对象都行）
const count = ref(0);        // 内部: { value: 0 }
count.value++;               // 必须用 .value 访问
// 在模板中不需要 .value，Vue 自动解包

// reactive：包装整个对象
const state = reactive({
    count: 0,
    user: { name: "Alice" }
});
state.count++;               // 直接访问，不需要 .value
state.user.name = "Bob";     // 嵌套对象也是响应式的

// ⚠️ reactive 的陷阱：不能解构！
const { count } = state;     // ❌ count 变成了普通数字，失去响应式
// 解决：用 toRefs
const { count } = toRefs(state);  // ✅ count 变成 ref，保持响应式
```

### 选择指南

```
基础类型 (number, string, boolean) → 用 ref
对象/数组                          → 用 reactive 或 ref 都行
组件 props                        → 已经是响应式的，不要再包
不确定用哪个？                      → 统一用 ref（官方推荐）
```

---

## 五、effectScope — 批量管理副作用

Vue 3.2+ 新增，在组件外（如 composable、store）统一管理副作用的生命周期：

```typescript
import { effectScope, ref, watch, computed } from 'vue'

const scope = effectScope()

scope.run(() => {
    const count = ref(0)
    const doubled = computed(() => count.value * 2)
    
    watch(count, (val) => console.log('count 变了:', val))
    
    // 所有在 scope.run 中创建的响应式副作用都属于这个 scope
})

// 一次性停止所有副作用（watch、computed 等）
scope.stop()
```

> **Pinia 的 Store 就是基于 effectScope 实现的**，每个 Store 有自己的 scope，Store 被销毁时自动停止所有副作用。

---

## 六、shallowRef 与 shallowReactive

```typescript
import { shallowRef, shallowReactive, triggerRef } from 'vue'

// shallowRef：只有 .value 的替换才会触发更新
const list = shallowRef([1, 2, 3])
list.value.push(4)          // ❌ 不会触发更新（深层修改无效）
list.value = [...list.value, 4]  // ✅ 替换整个值才触发
triggerRef(list)             // ✅ 手动触发更新（强制刷新）

// shallowReactive：只有第一层属性是响应式的
const state = shallowReactive({
    user: { name: 'Alice' },  // user 本身的替换会触发
    count: 0,
})
state.count++              // ✅ 第一层，触发更新
state.user.name = 'Bob'   // ❌ 深层修改不触发
state.user = { name: 'Bob' } // ✅ 替换整个对象触发
```

**使用场景**：大数据列表（如 1000+ 条数据）用 shallowRef 可以避免深层响应式的性能开销。

---

## 七、toRefs、toRaw、markRaw

```typescript
import { reactive, toRefs, toRaw, markRaw } from 'vue'

// toRefs：将 reactive 对象的每个属性转成独立的 ref
const state = reactive({ name: 'Alice', age: 25 })
const { name, age } = toRefs(state)
// name.value === 'Alice'，且和 state.name 双向同步
// 常用于 composable 返回值的解构

// toRaw：获取 Proxy 背后的原始对象
const raw = toRaw(state)
// raw === 传给 reactive() 的那个原始对象
// 适合传给不需要响应式的第三方库

// markRaw：标记对象永远不被转为响应式
import * as THREE from 'three'
const scene = markRaw(new THREE.Scene())
const state = reactive({ scene }) // scene 不会被 Proxy 包装
```

---

## 八、关键要点总结

| 要点 | 描述 |
|------|------|
| 响应式核心 | 改数据 → 页面自动更新 |
| Proxy | ES6 对象劫持器，拦截 get/set |
| 依赖收集 | 渲染时读取数据 → track() 记录谁依赖了什么 |
| 派发更新 | 数据修改 → trigger() 通知所有依赖方重新执行 |
| ref vs reactive | ref 包单值(.value)，reactive 包对象 |
| effectScope | 批量管理副作用，Pinia 的基础 |
| shallow 系列 | 只追踪第一层，优化大数据性能 |

---

## 九、常见面试题

### Q1: ref 和 reactive 的区别？什么时候用哪个？

- `ref`：可以包任何类型，通过 `.value` 访问，模板中自动解包，适合原始值
- `reactive`：只能包对象/数组，直接访问属性，解构会丢失响应性
- **官方推荐统一用 ref**，因为 ref 更一致、更不容易出错

### Q2: 为什么解构 reactive 会丢失响应性？

```typescript
const state = reactive({ count: 0 })
let { count } = state  // ❌ count 现在是普通数字 0，不是响应式的
count++                 // 不会触发视图更新

// 正确做法
const { count } = toRefs(state) // count 是 Ref<number>
count.value++                    // ✅ 触发更新
```

### Q3: Vue 3 响应式相比 Vue 2 有哪些改进？

| | Vue 2 (defineProperty) | Vue 3 (Proxy) |
|---|---|---|
| 新增属性 | ❌ 需 Vue.set | ✅ 自动检测 |
| 删除属性 | ❌ 需 Vue.delete | ✅ 自动检测 |
| 数组索引 | ❌ 需重写方法 | ✅ 自动检测 |
| 性能 | 初始化递归劫持 | 惰性劫持（访问时才代理） |

---

## 导航

➡️ 下一篇 [[02-组件化思想与组合式API]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
