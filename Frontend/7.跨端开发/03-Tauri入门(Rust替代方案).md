---
tags:
  - Frontend
  - Tauri
  - Rust
  - 桌面应用
aliases:
  - Tauri
  - Tauri vs Electron
  - Rust桌面应用
phase: 4
---

# 03 - Tauri 入门 (Rust 替代方案)

> **学习目标**：理解 Tauri 的架构优势、与 Electron 的核心区别、基础通信模式。

> [!info] 🔗 关联知识
> - Electron 对比 → [[01-Electron基础架构|Electron 架构]]
> - 前端框架 → React/Vue 作为 UI 层

---

## 一、Tauri vs Electron

```
Electron:                        Tauri:
┌────────────┐                   ┌────────────┐
│  Chromium   │ ← 内置浏览器      │  WebView2   │ ← 系统自带
│  (~120MB)   │                   │  (0MB)      │
├────────────┤                   ├────────────┤
│  Node.js    │ ← 内置运行时      │  Rust Core  │ ← 编译为原生
│  (~30MB)    │                   │  (~2MB)     │
└────────────┘                   └────────────┘
  包体积 ~150MB                    包体积 ~3MB
```

| | Electron | Tauri |
|---|---------|-------|
| 后端语言 | JavaScript (Node.js) | **Rust** |
| 渲染引擎 | 内置 Chromium | 系统 WebView（macOS: WebKit, Win: WebView2） |
| 包体积 | ~150MB | **~3MB** |
| 内存占用 | ~100MB+ | **~30MB** |
| 安全模型 | 需要手动配置 | **默认安全**（最小权限） |
| 学习曲线 | 低（JS 全栈） | 中等（需要基础 Rust） |
| 跨平台一致性 | ⭐⭐⭐⭐⭐（同一 Chromium） | ⭐⭐⭐（不同 WebView 有差异） |
| 生态 | 最大 | 快速增长 |

---

## 二、项目创建

```bash
# 创建 Tauri + React 项目
pnpm create tauri-app my-app
# 选择：React + TypeScript + Vite
```

```
my-app/
├── src/                  ← 前端（React/Vue）
│   ├── App.tsx
│   └── main.tsx
├── src-tauri/            ← Rust 后端
│   ├── src/
│   │   ├── main.rs       ← 入口
│   │   └── lib.rs        ← 命令定义
│   ├── Cargo.toml        ← Rust 依赖
│   ├── tauri.conf.json   ← Tauri 配置
│   └── capabilities/     ← 权限配置
├── package.json
└── vite.config.ts
```

---

## 三、Tauri 命令（前后端通信）

### 3.1 Rust 端定义命令

```rust
// src-tauri/src/lib.rs
use tauri::command;
use std::fs;

#[command]
fn greet(name: &str) -> String {
    format!("Hello, {}! From Rust 🦀", name)
}

#[command]
fn read_file(path: &str) -> Result<String, String> {
    fs::read_to_string(path).map_err(|e| e.to_string())
}

#[command]
fn get_system_info() -> SystemInfo {
    SystemInfo {
        os: std::env::consts::OS.to_string(),
        arch: std::env::consts::ARCH.to_string(),
    }
}

#[derive(serde::Serialize)]
struct SystemInfo {
    os: String,
    arch: String,
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![
            greet,
            read_file,
            get_system_info,
        ])
        .run(tauri::generate_context!())
        .expect("error running tauri app");
}
```

### 3.2 前端调用

```tsx
import { invoke } from '@tauri-apps/api/core'

function App() {
    const [greeting, setGreeting] = useState('')
    
    async function handleGreet() {
        // 调用 Rust 命令 — 类型安全！
        const result = await invoke<string>('greet', { name: 'Alice' })
        setGreeting(result)
    }
    
    async function handleReadFile() {
        try {
            const content = await invoke<string>('read_file', { path: '/tmp/test.txt' })
            console.log(content)
        } catch (error) {
            console.error('读取失败:', error)
        }
    }
    
    return (
        <div>
            <button onClick={handleGreet}>Greet</button>
            <p>{greeting}</p>
        </div>
    )
}
```

---

## 四、权限系统

```json
// src-tauri/capabilities/default.json
{
    "$schema": "../gen/schemas/desktop-schema.json",
    "identifier": "default",
    "description": "Default permissions",
    "windows": ["main"],
    "permissions": [
        "core:default",
        "fs:allow-read-text-file",
        "dialog:allow-open",
        "shell:allow-open"
    ]
}
```

> Tauri 2.0 的权限系统是**默认拒绝**的——除非明确授权，应用不能访问文件系统、网络等。这比 Electron 安全得多。

---

## 五、什么时候选 Tauri？

| 选 Tauri | 选 Electron |
|---------|------------|
| 包体积和内存敏感 | 需要最好的跨平台一致性 |
| 安全要求高 | 团队只会 JavaScript |
| 会 Rust（或愿意学） | 依赖大量 Node.js 生态 |
| 新项目 | 迁移成本高的旧项目 |

---

## 六、常见面试题

### Q1: Tauri 为什么比 Electron 小这么多？

Electron 内置了完整的 Chromium（~120MB）和 Node.js（~30MB）。Tauri 使用操作系统自带的 WebView，后端是 Rust 编译的原生二进制（~2MB）。

### Q2: Tauri 的 WebView 差异问题怎么处理？

macOS 用 WebKit、Windows 用 WebView2（Chromium 内核）、Linux 用 WebKitGTK。需要测试跨平台 CSS 兼容性，避免使用浏览器特定 API。

---

## 导航

⬅️ [[02-Electron实战与打包]] | ➡️ [[04-React-Native与移动端概览]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
