---
tags:
  - Frontend
  - WebAPI
  - Storage
  - Cookie
  - WebWorker
aliases:
  - Web Storage与浏览器API
  - localStorage
  - Cookie
  - IndexedDB
  - Web Worker
  - Intersection Observer
phase: 0
---

# 07 - Web Storage 与浏览器 API

> **学习目标**：掌握浏览器端数据存储方案（localStorage/sessionStorage/Cookie/IndexedDB），以及常用浏览器 API（Web Worker、Intersection Observer 等），理解各方案的适用场景。

> [!info] 🔗 关联知识
> - JS 基础语法 → [[04-JS基础语法与异步请求|Fetch API]]
> - 浏览器渲染 → [[06-浏览器渲染原理|渲染流水线]]
> - Go 后端 Session → Cookie 与 Go HTTP Handler 的关系
> - Vue 状态管理 → [[03-组件通信与Pinia状态管理|Pinia 持久化]]

---

## 一、localStorage 与 sessionStorage

### 1.1 基本 API

```javascript
// ---- localStorage：数据永久保存（关浏览器也不会丢） ----
localStorage.setItem('theme', 'dark');
localStorage.getItem('theme');        // "dark"
localStorage.removeItem('theme');
localStorage.clear();                 // 清空所有

// 存储对象必须序列化
const user = { name: 'Alice', age: 25 };
localStorage.setItem('user', JSON.stringify(user));
const saved = JSON.parse(localStorage.getItem('user'));

// ---- sessionStorage：数据仅在当前标签页有效 ----
// API 完全一样，只是生命周期不同
sessionStorage.setItem('temp', 'value');
// 关闭标签页后自动清除
```

### 1.2 特性对比

| 特性 | localStorage | sessionStorage |
|------|-------------|---------------|
| 生命周期 | 永久（手动删除） | 当前标签页关闭即失效 |
| 容量 | ~5MB | ~5MB |
| 作用域 | 同源（协议+域名+端口） | 同源 + 同标签页 |
| 跨标签页 | 是（同源下共享） | 否 |
| 数据类型 | 只能存字符串 | 只能存字符串 |

### 1.3 监听 Storage 变化（跨标签页通信）

```javascript
// 当其他标签页修改了 localStorage，本页会收到事件
window.addEventListener('storage', (event) => {
    console.log('Key:', event.key);
    console.log('旧值:', event.oldValue);
    console.log('新值:', event.newValue);
    console.log('来源:', event.url);
});
```

> 注意：只有**其他标签页**的修改才会触发事件，当前页的修改不会。这可以用于实现简单的跨标签页通信。

---

## 二、Cookie

### 2.1 Cookie 属性详解

```javascript
// 设置 Cookie（JS 方式，不推荐敏感数据）
document.cookie = "username=Alice; max-age=86400; path=/; SameSite=Lax";

// 读取所有 Cookie（只能拿到 name=value 对）
console.log(document.cookie); // "username=Alice; theme=dark"
```

### 2.2 关键属性

| 属性 | 说明 | 安全建议 |
|------|------|---------|
| `HttpOnly` | JS 不可访问（防 XSS 窃取） | 敏感 Cookie 必须开启 |
| `Secure` | 只在 HTTPS 下发送 | 生产环境必须开启 |
| `SameSite` | 控制跨站请求是否携带 | `Lax`（默认）或 `Strict` |
| `Domain` | 生效域名 | `.example.com` 包含子域 |
| `Path` | 生效路径 | `/api` 只在 API 路由携带 |
| `Max-Age` | 过期秒数 | 不设置 = 会话 Cookie（关浏览器即失效） |
| `Expires` | 过期日期 | 与 Max-Age 二选一 |

### 2.3 与 Go 后端的配合

```go
// Go 后端设置 Cookie（推荐方式）
http.SetCookie(w, &http.Cookie{
    Name:     "session_id",
    Value:    token,
    HttpOnly: true,   // JS 不可读
    Secure:   true,   // 仅 HTTPS
    SameSite: http.SameSiteLaxMode,
    MaxAge:   86400,  // 1天
    Path:     "/",
})
```

```javascript
// 前端请求自动携带 Cookie（同源情况下默认携带）
fetch('/api/me', { credentials: 'include' }); // 跨域时需要明确指定
```

---

## 三、Cookie vs Storage 速查

| 特性 | Cookie | localStorage | sessionStorage |
|------|--------|-------------|---------------|
| 容量 | ~4KB | ~5MB | ~5MB |
| 每次请求自动发送 | 是 | 否 | 否 |
| 服务端可设置 | 是（Set-Cookie） | 否 | 否 |
| 生命周期 | 可控（Max-Age） | 永久 | 标签页关闭 |
| 安全性 | HttpOnly 可防 XSS | 暴露给 JS | 暴露给 JS |
| **适用场景** | 认证 Token、会话 | 用户偏好、缓存 | 临时表单数据 |

---

## 四、IndexedDB — 浏览器端数据库

当需要存储大量结构化数据时（如离线缓存、本地数据库），IndexedDB 是唯一选择：

```javascript
// 打开数据库（不存在则创建）
const request = indexedDB.open('MyApp', 1);

request.onupgradeneeded = (event) => {
    const db = event.target.result;
    // 创建对象仓库（类似数据库表）
    const store = db.createObjectStore('users', { keyPath: 'id' });
    store.createIndex('name', 'name', { unique: false });
};

request.onsuccess = (event) => {
    const db = event.target.result;
    
    // 写入数据
    const tx = db.transaction('users', 'readwrite');
    tx.objectStore('users').add({ id: 1, name: 'Alice', age: 25 });
    
    // 读取数据
    const getTx = db.transaction('users', 'readonly');
    const getReq = getTx.objectStore('users').get(1);
    getReq.onsuccess = () => console.log(getReq.result);
};
```

> **实际项目中**推荐使用封装库 `idb`（Promise 化的 IndexedDB）或 `Dexie.js`，原生 API 太繁琐。

---

## 五、Web Worker — 多线程计算

JavaScript 是单线程的，但 Web Worker 可以在后台线程运行 JS，不阻塞 UI：

### 5.1 基本用法

```javascript
// main.js — 主线程
const worker = new Worker('/worker.js');

worker.postMessage({ type: 'compute', data: largeArray });

worker.onmessage = (event) => {
    console.log('Worker 计算结果:', event.data);
};

worker.onerror = (error) => {
    console.error('Worker 错误:', error.message);
};
```

```javascript
// worker.js — Worker 线程
self.onmessage = (event) => {
    const { type, data } = event.data;
    
    if (type === 'compute') {
        // 密集计算在这里执行，不会卡住主线程 UI
        const result = data.reduce((sum, n) => sum + n, 0);
        self.postMessage(result);
    }
};
```

### 5.2 Worker 的限制

```
Worker 线程中：
✅ 可以用：fetch、setTimeout、IndexedDB、WebSocket
❌ 不能用：DOM API（document/window）、localStorage
❌ 不能直接访问主线程变量（只能通过 postMessage 通信）
```

> **AI 全栈场景**：可以用 Web Worker 在前端做 AI 模型推理（如 ONNX Runtime Web），避免推理时页面卡顿。

---

## 六、常用浏览器 API

### 6.1 Intersection Observer — 元素可见性监听

```javascript
// 图片懒加载的标准实现
const observer = new IntersectionObserver((entries) => {
    entries.forEach(entry => {
        if (entry.isIntersecting) {
            const img = entry.target;
            img.src = img.dataset.src;  // 加载真实图片
            observer.unobserve(img);     // 加载后停止观察
        }
    });
}, {
    rootMargin: '200px',  // 提前 200px 开始加载
    threshold: 0          // 只要露出一点就触发
});

document.querySelectorAll('img[data-src]').forEach(img => {
    observer.observe(img);
});
```

### 6.2 Resize Observer — 元素尺寸变化监听

```javascript
const observer = new ResizeObserver((entries) => {
    for (const entry of entries) {
        const { width, height } = entry.contentRect;
        console.log(`元素尺寸: ${width} x ${height}`);
        // 常用于图表组件自适应尺寸
    }
});

observer.observe(document.querySelector('.chart-container'));
```

### 6.3 Clipboard API — 剪贴板操作

```javascript
// 复制文本到剪贴板
async function copyText(text) {
    try {
        await navigator.clipboard.writeText(text);
        console.log('已复制!');
    } catch (err) {
        // 降级方案
        const textarea = document.createElement('textarea');
        textarea.value = text;
        document.body.appendChild(textarea);
        textarea.select();
        document.execCommand('copy');
        document.body.removeChild(textarea);
    }
}
```

### 6.4 Notification API — 桌面通知

```javascript
// 请求权限
const permission = await Notification.requestPermission();

if (permission === 'granted') {
    new Notification('新消息', {
        body: 'Alice 给你发了一条消息',
        icon: '/avatar.png',
        tag: 'message-1',  // 相同 tag 的通知会替换而非堆叠
    });
}
```

---

## 七、关键要点总结

| API | 容量 | 场景 | 关键点 |
|-----|------|------|--------|
| localStorage | ~5MB | 用户偏好、缓存 | 同源共享、永久保存 |
| sessionStorage | ~5MB | 临时状态 | 标签页级别、关闭即失 |
| Cookie | ~4KB | 认证、会话 | 自动随请求发送、HttpOnly |
| IndexedDB | 几百MB+ | 大量结构化数据 | 异步 API、支持索引 |
| Web Worker | — | 密集计算 | 后台线程、不阻塞 UI |
| Intersection Observer | — | 懒加载、无限滚动 | 替代 scroll 事件监听 |

---

## 导航

⬅️ [[06-浏览器渲染原理]] | ➡️ [[08-错误处理与调试技巧]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
