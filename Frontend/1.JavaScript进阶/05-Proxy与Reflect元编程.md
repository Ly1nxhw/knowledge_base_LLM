---
tags:
  - Frontend
  - JavaScript
  - Proxy
  - Reflect
  - 元编程
  - Vue3响应式
aliases:
  - Proxy与Reflect元编程
  - Proxy
  - Reflect
  - 元编程
  - 数据劫持
phase: 1
---

# 05 - Proxy 与 Reflect 元编程

> **学习目标**：深入理解 ES6 Proxy/Reflect 的全部拦截能力、实际应用场景，以及它如何成为 Vue 3 响应式系统的基石。

> [!info] 🔗 关联知识
> - Vue 3 响应式 → [[01-响应式原理(Proxy)|Proxy 在 Vue3 中的应用]]
> - 原型链 → [[02-原型链与ES6类|对象系统]]
> - Go 对比 → Go 没有 Proxy，但 `reflect` 包提供运行时类型信息

---

## 一、Proxy 基本原理

Proxy 可以拦截并自定义对象的基本操作（读取、赋值、删除、遍历等）：

```javascript
const target = { name: 'Alice', age: 25 };

const proxy = new Proxy(target, {
    // 拦截属性读取
    get(target, prop, receiver) {
        console.log(`读取 ${String(prop)}`);
        return Reflect.get(target, prop, receiver);
    },
    
    // 拦截属性赋值
    set(target, prop, value, receiver) {
        console.log(`设置 ${String(prop)} = ${value}`);
        return Reflect.set(target, prop, value, receiver);
    },
    
    // 拦截 delete
    deleteProperty(target, prop) {
        console.log(`删除 ${String(prop)}`);
        return Reflect.deleteProperty(target, prop);
    },
    
    // 拦截 prop in obj
    has(target, prop) {
        console.log(`检查 ${String(prop)} 是否存在`);
        return Reflect.has(target, prop);
    },
});

proxy.name;           // 读取 name → "Alice"
proxy.age = 26;       // 设置 age = 26
delete proxy.age;     // 删除 age
'name' in proxy;      // 检查 name 是否存在
```

---

## 二、全部 13 种拦截器 (Handler Traps)

| 拦截器 | 触发操作 | 示例 |
|--------|---------|------|
| `get` | 读取属性 | `obj.foo` / `obj['foo']` |
| `set` | 赋值属性 | `obj.foo = 1` |
| `has` | `in` 操作符 | `'foo' in obj` |
| `deleteProperty` | `delete` 操作符 | `delete obj.foo` |
| `ownKeys` | 枚举属性 | `Object.keys(obj)` / `for...in` |
| `getOwnPropertyDescriptor` | 属性描述符 | `Object.getOwnPropertyDescriptor` |
| `defineProperty` | 定义属性 | `Object.defineProperty` |
| `getPrototypeOf` | 原型查询 | `Object.getPrototypeOf` |
| `setPrototypeOf` | 原型设置 | `Object.setPrototypeOf` |
| `isExtensible` | 可扩展性查询 | `Object.isExtensible` |
| `preventExtensions` | 阻止扩展 | `Object.preventExtensions` |
| `apply` | 函数调用 | `proxy()` / `proxy.call()` |
| `construct` | new 操作符 | `new proxy()` |

---

## 三、Reflect — 为什么要用它？

Reflect 是 Proxy 的伴生 API，它提供了与 Proxy 拦截器一一对应的静态方法：

```javascript
// ❌ 不推荐：在 Proxy handler 中直接操作 target
const handler = {
    get(target, prop) {
        return target[prop];  // 问题：忽略了 receiver（继承场景会出 bug）
    }
};

// ✅ 推荐：使用 Reflect（正确传递 receiver）
const handler = {
    get(target, prop, receiver) {
        return Reflect.get(target, prop, receiver);
    }
};
```

### receiver 的重要性

```javascript
const parent = new Proxy({ name: 'parent' }, {
    get(target, prop, receiver) {
        console.log('receiver 是:', receiver === child);
        return Reflect.get(target, prop, receiver);
    }
});

const child = Object.create(parent);
child.name;
// receiver 是: true ← receiver 是实际触发 get 的对象（child），不是 target（parent）
// 这对于 Vue 3 的响应式追踪至关重要！
```

### Reflect 方法对照表

| 旧操作 | Reflect 等价 | 优势 |
|--------|-------------|------|
| `obj[prop]` | `Reflect.get(obj, prop)` | 保留 receiver |
| `obj[prop] = val` | `Reflect.set(obj, prop, val)` | 返回布尔值 |
| `delete obj[prop]` | `Reflect.deleteProperty(obj, prop)` | 返回布尔值 |
| `prop in obj` | `Reflect.has(obj, prop)` | 函数化 |
| `Object.keys(obj)` | `Reflect.ownKeys(obj)` | 包含 Symbol |

---

## 四、实战应用

### 4.1 数据验证代理

```javascript
function createValidatedObject(schema) {
    return new Proxy({}, {
        set(target, prop, value) {
            const validator = schema[prop];
            if (validator && !validator(value)) {
                throw new TypeError(`属性 ${prop} 验证失败: ${value}`);
            }
            return Reflect.set(target, prop, value);
        }
    });
}

const user = createValidatedObject({
    name: (v) => typeof v === 'string' && v.length > 0,
    age:  (v) => Number.isInteger(v) && v >= 0 && v <= 150,
    email: (v) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v),
});

user.name = 'Alice';        // ✅
user.age = 25;               // ✅
user.age = -1;               // ❌ TypeError: 属性 age 验证失败: -1
user.email = 'not-an-email'; // ❌ TypeError
```

### 4.2 负索引数组

```javascript
function createNegativeArray(arr) {
    return new Proxy(arr, {
        get(target, prop, receiver) {
            const index = Number(prop);
            if (Number.isInteger(index) && index < 0) {
                prop = String(target.length + index);
            }
            return Reflect.get(target, prop, receiver);
        }
    });
}

const arr = createNegativeArray([1, 2, 3, 4, 5]);
arr[-1]; // 5（最后一个元素，类似 Python）
arr[-2]; // 4
arr[0];  // 1（正常访问不受影响）
```

### 4.3 属性访问日志（调试工具）

```javascript
function withLogging(obj, label = 'Object') {
    return new Proxy(obj, {
        get(target, prop, receiver) {
            const value = Reflect.get(target, prop, receiver);
            console.log(`[${label}] GET ${String(prop)} → ${JSON.stringify(value)}`);
            return value;
        },
        set(target, prop, value, receiver) {
            console.log(`[${label}] SET ${String(prop)} = ${JSON.stringify(value)}`);
            return Reflect.set(target, prop, value, receiver);
        }
    });
}

const state = withLogging({ count: 0 }, 'State');
state.count;      // [State] GET count → 0
state.count = 1;  // [State] SET count = 1
```

### 4.4 不可变对象（Readonly）

```javascript
function readonly(obj) {
    return new Proxy(obj, {
        set() {
            console.warn('不允许修改只读对象');
            return true; // 静默失败
        },
        deleteProperty() {
            console.warn('不允许删除只读对象的属性');
            return true;
        }
    });
}

const config = readonly({ apiUrl: '/api', timeout: 5000 });
config.apiUrl = '/new-api'; // 警告: 不允许修改只读对象
// config.apiUrl 仍然是 '/api'
```

> **这就是 Vue 3 `readonly()` 的核心原理！**

---

## 五、Proxy vs Object.defineProperty

这是 Vue 2 → Vue 3 响应式升级的关键技术选型：

| 特性 | Object.defineProperty (Vue 2) | Proxy (Vue 3) |
|------|------------------------------|---------------|
| 监听新增属性 | ❌ 需要 `Vue.set()` | ✅ 自动监听 |
| 监听删除属性 | ❌ 需要 `Vue.delete()` | ✅ 自动监听 |
| 监听数组变化 | ❌ 需要重写 7 个方法 | ✅ 自动监听 |
| 深层嵌套 | 递归遍历所有属性（初始化慢） | 惰性代理（访问时才代理） |
| 性能 | 属性越多越慢 | 基本恒定 |
| 拦截能力 | 只有 get/set | 13 种拦截器 |

```javascript
// Vue 2 的痛点：
const data = { items: [1, 2, 3] };
// 以下操作 Vue 2 无法检测：
data.newProp = 'hello';  // ❌ 新增属性
delete data.items;        // ❌ 删除属性
data.items[0] = 99;      // ❌ 数组索引赋值
data.items.length = 0;   // ❌ 修改数组长度

// Vue 3 用 Proxy 全部解决！
```

---

## 六、深层递归代理 — Vue 3 reactive 简化版

```javascript
const reactiveMap = new WeakMap();

function reactive(obj) {
    // 已代理过的直接返回
    if (reactiveMap.has(obj)) return reactiveMap.get(obj);
    
    const proxy = new Proxy(obj, {
        get(target, prop, receiver) {
            const value = Reflect.get(target, prop, receiver);
            track(target, prop);  // 依赖收集
            // 惰性深层代理：只有访问到的嵌套对象才会被代理
            if (typeof value === 'object' && value !== null) {
                return reactive(value);
            }
            return value;
        },
        set(target, prop, value, receiver) {
            const oldValue = target[prop];
            const result = Reflect.set(target, prop, value, receiver);
            if (oldValue !== value) {
                trigger(target, prop);  // 派发更新
            }
            return result;
        },
        deleteProperty(target, prop) {
            const hadKey = prop in target;
            const result = Reflect.deleteProperty(target, prop);
            if (hadKey) {
                trigger(target, prop);
            }
            return result;
        }
    });
    
    reactiveMap.set(obj, proxy);
    return proxy;
}

// track / trigger 是 Vue 3 的依赖追踪系统（详见 Vue 响应式原理篇）
function track(target, key) { /* 收集当前 effect */ }
function trigger(target, key) { /* 通知相关 effect 重新执行 */ }
```

---

## 七、常见面试题

### Q1: Proxy 可以代理函数吗？

```javascript
function sum(a, b) { return a + b; }

const proxy = new Proxy(sum, {
    apply(target, thisArg, argsList) {
        console.log(`调用函数，参数: ${argsList}`);
        return Reflect.apply(target, thisArg, argsList);
    },
    construct(target, argsList) {
        console.log(`new 调用，参数: ${argsList}`);
        return Reflect.construct(target, argsList);
    }
});

proxy(1, 2);     // 调用函数，参数: 1,2 → 3
```

### Q2: Proxy 的局限性？

- **无法代理原始值**：Proxy 只能代理对象（Vue 3 用 `ref()` + `.value` 包装原始值）
- **无法拦截 `===`**：`proxy === target` 永远是 `false`
- **内置对象的内部槽**：如 `Map`/`Set` 的方法需要特殊处理（this 绑定问题）

### Q3: 为什么 Vue 3 的 `ref` 需要 `.value`？

```javascript
// Proxy 无法代理原始值（number/string/boolean）
// 所以 ref 把它包在一个对象里
function ref(value) {
    return reactive({ value }); // 简化版
}

const count = ref(0);
count.value++;  // .value 触发 Proxy 的 get/set → 响应式生效
```

---

## 导航

⬅️ [[04-Promise深入与异步模式]] | ➡️ [[06-JS设计模式精选]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
