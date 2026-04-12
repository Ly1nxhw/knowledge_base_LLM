---
tags:
  - Frontend
  - Electron
  - 桌面应用
  - IPC
  - 主进程
aliases:
  - Electron基础
  - 主进程渲染进程
  - IPC通信
phase: 4
---

# 01 - Electron 基础架构

> **学习目标**：理解 Electron 的双进程架构、IPC 通信机制、BrowserWindow 管理。

> [!info] 🔗 关联知识
> - Node.js → [[../5.Node.js与服务端/01-Node.js运行时与模块系统|Node 运行时]]
> - React/Vue → 渲染进程使用前端框架
> - Go 桌面对比 → Wails / Fyne

---

## 一、Electron 架构

```
┌──────────────────────────────────────────┐
│              Electron 应用                │
├──────────────┬───────────────────────────┤
│   主进程      │     渲染进程（可以有多个）   │
│  (Main)      │     (Renderer)            │
│              │                           │
│  Node.js     │     Chromium              │
│  文件系统     │     HTML/CSS/JS           │
│  原生 API    │     React/Vue             │
│  系统托盘     │     UI 界面               │
│  菜单/快捷键  │                           │
├──────────────┤                           │
│         IPC（进程间通信）                   │
└──────────────────────────────────────────┘
```

| | 主进程 (Main) | 渲染进程 (Renderer) |
|---|-------------|-------------------|
| 运行环境 | Node.js | Chromium (浏览器) |
| 数量 | 1 个 | 可以多个（每个窗口一个） |
| 职责 | 窗口管理、系统 API、文件操作 | UI 渲染、用户交互 |
| 可用 API | Node.js + Electron 主进程 API | Web API + 通过 IPC 调用主进程 |

---

## 二、项目结构

```
my-electron-app/
├── src/
│   ├── main/              ← 主进程
│   │   ├── index.ts       ← 入口
│   │   ├── ipc.ts         ← IPC 处理
│   │   └── tray.ts        ← 系统托盘
│   ├── preload/           ← 预加载脚本（桥梁）
│   │   └── index.ts
│   └── renderer/          ← 渲染进程（React/Vue）
│       ├── src/
│       └── index.html
├── electron-builder.yml
├── package.json
└── tsconfig.json
```

---

## 三、BrowserWindow

```typescript
// src/main/index.ts
import { app, BrowserWindow } from 'electron'
import path from 'node:path'

let mainWindow: BrowserWindow | null = null

function createWindow() {
    mainWindow = new BrowserWindow({
        width: 1200,
        height: 800,
        minWidth: 800,
        minHeight: 600,
        titleBarStyle: 'hiddenInset',  // macOS 隐藏标题栏
        webPreferences: {
            preload: path.join(__dirname, '../preload/index.js'),
            nodeIntegration: false,     // ❌ 安全：不在渲染进程暴露 Node
            contextIsolation: true,     // ✅ 安全：隔离上下文
            sandbox: true,              // ✅ 安全：沙箱模式
        },
    })
    
    // 开发时加载 dev server
    if (process.env.NODE_ENV === 'development') {
        mainWindow.loadURL('http://localhost:5173')
        mainWindow.webContents.openDevTools()
    } else {
        mainWindow.loadFile(path.join(__dirname, '../renderer/index.html'))
    }
}

app.whenReady().then(createWindow)

app.on('window-all-closed', () => {
    if (process.platform !== 'darwin') app.quit()
})

app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) createWindow()
})
```

---

## 四、IPC 通信

### 4.1 Preload 脚本（安全桥梁）

```typescript
// src/preload/index.ts
import { contextBridge, ipcRenderer } from 'electron'

// 只暴露安全的 API 给渲染进程
contextBridge.exposeInMainWorld('electronAPI', {
    // 渲染 → 主（请求-响应）
    readFile: (path: string) => ipcRenderer.invoke('file:read', path),
    writeFile: (path: string, content: string) => ipcRenderer.invoke('file:write', path, content),
    selectFile: () => ipcRenderer.invoke('dialog:selectFile'),
    
    // 渲染 → 主（单向）
    setTitle: (title: string) => ipcRenderer.send('window:setTitle', title),
    minimize: () => ipcRenderer.send('window:minimize'),
    
    // 主 → 渲染（监听）
    onUpdateAvailable: (callback: (info: any) => void) => {
        ipcRenderer.on('update:available', (_, info) => callback(info))
    },
    
    // 获取系统信息
    getSystemInfo: () => ipcRenderer.invoke('system:info'),
})
```

### 4.2 主进程处理

```typescript
// src/main/ipc.ts
import { ipcMain, dialog, BrowserWindow } from 'electron'
import fs from 'node:fs/promises'
import os from 'node:os'

export function setupIPC() {
    // invoke 处理（请求-响应，返回 Promise）
    ipcMain.handle('file:read', async (_, path: string) => {
        return fs.readFile(path, 'utf-8')
    })
    
    ipcMain.handle('file:write', async (_, path: string, content: string) => {
        await fs.writeFile(path, content, 'utf-8')
    })
    
    ipcMain.handle('dialog:selectFile', async () => {
        const result = await dialog.showOpenDialog({
            properties: ['openFile'],
            filters: [
                { name: 'Text Files', extensions: ['txt', 'md', 'json'] },
            ],
        })
        return result.filePaths[0] ?? null
    })
    
    ipcMain.handle('system:info', () => ({
        platform: os.platform(),
        arch: os.arch(),
        version: app.getVersion(),
        memory: os.totalmem(),
    }))
    
    // on 处理（单向，无返回值）
    ipcMain.on('window:setTitle', (event, title: string) => {
        BrowserWindow.fromWebContents(event.sender)?.setTitle(title)
    })
    
    ipcMain.on('window:minimize', (event) => {
        BrowserWindow.fromWebContents(event.sender)?.minimize()
    })
}
```

### 4.3 渲染进程使用

```tsx
// 在 React/Vue 中使用
function FileEditor() {
    const [content, setContent] = useState('')
    
    async function handleOpen() {
        const path = await window.electronAPI.selectFile()
        if (path) {
            const text = await window.electronAPI.readFile(path)
            setContent(text)
        }
    }
    
    async function handleSave() {
        await window.electronAPI.writeFile('/tmp/output.md', content)
    }
    
    return (
        <div>
            <button onClick={handleOpen}>打开文件</button>
            <textarea value={content} onChange={e => setContent(e.target.value)} />
            <button onClick={handleSave}>保存</button>
        </div>
    )
}
```

### 4.4 TypeScript 类型声明

```typescript
// src/preload/types.d.ts
interface ElectronAPI {
    readFile: (path: string) => Promise<string>
    writeFile: (path: string, content: string) => Promise<void>
    selectFile: () => Promise<string | null>
    setTitle: (title: string) => void
    minimize: () => void
    onUpdateAvailable: (callback: (info: any) => void) => void
    getSystemInfo: () => Promise<SystemInfo>
}

declare global {
    interface Window {
        electronAPI: ElectronAPI
    }
}
```

---

## 五、安全最佳实践

| 做法 | 说明 |
|------|------|
| `nodeIntegration: false` | 渲染进程不能直接用 Node.js |
| `contextIsolation: true` | 预加载脚本和渲染进程隔离 |
| `sandbox: true` | 限制渲染进程权限 |
| `contextBridge` | 只暴露必要的 API |
| 验证 IPC 输入 | 主进程验证所有渲染进程传来的参数 |

---

## 六、常见面试题

### Q1: 为什么不能在渲染进程直接用 Node.js？

如果渲染进程加载了恶意网页（XSS），攻击者就能通过 Node.js 访问文件系统、执行命令。`contextIsolation + contextBridge` 确保只暴露安全的 API。

### Q2: ipcMain.handle 和 ipcMain.on 的区别？

- `handle`：请求-响应模式，返回 Promise（配合 `ipcRenderer.invoke`）
- `on`：单向通知，无返回值（配合 `ipcRenderer.send`）

---

## 导航

➡️ [[02-Electron实战与打包]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
