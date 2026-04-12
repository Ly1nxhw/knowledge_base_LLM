---
tags:
  - Frontend
  - Electron
  - electron-builder
  - 自动更新
  - 打包
aliases:
  - Electron打包
  - electron-builder
  - 自动更新
phase: 4
---

# 02 - Electron 实战与打包

> **学习目标**：掌握 electron-builder 打包配置、自动更新、系统托盘、原生菜单。

> [!info] 🔗 关联知识
> - Electron 基础 → [[01-Electron基础架构|IPC 与安全]]
> - Node.js → [[../5.Node.js与服务端/01-Node.js运行时与模块系统|模块系统]]

---

## 一、electron-builder 打包

### 1.1 配置

```yaml
# electron-builder.yml
appId: com.myapp.desktop
productName: MyApp
directories:
  output: release

mac:
  target:
    - target: dmg
      arch: [x64, arm64]    # Intel + Apple Silicon
  category: public.app-category.developer-tools
  icon: build/icon.icns
  hardenedRuntime: true
  notarize: true             # macOS 公证

win:
  target:
    - target: nsis
      arch: [x64]
  icon: build/icon.ico

linux:
  target:
    - target: AppImage
    - target: deb
  icon: build/icon.png
  category: Development

nsis:
  oneClick: false
  allowToChangeInstallationDirectory: true

publish:
  provider: github           # 自动更新源
  owner: your-name
  repo: your-repo
```

```bash
# 开发
npm run dev

# 打包当前平台
npx electron-builder

# 打包指定平台
npx electron-builder --mac --win --linux

# 发布（上传到 GitHub Releases）
npx electron-builder --publish always
```

---

## 二、自动更新

```typescript
// src/main/updater.ts
import { autoUpdater } from 'electron-updater'
import { BrowserWindow } from 'electron'

export function setupAutoUpdater(mainWindow: BrowserWindow) {
    autoUpdater.autoDownload = false
    autoUpdater.autoInstallOnAppQuit = true
    
    // 检查更新
    autoUpdater.checkForUpdates()
    
    autoUpdater.on('update-available', (info) => {
        mainWindow.webContents.send('update:available', {
            version: info.version,
            releaseNotes: info.releaseNotes,
        })
    })
    
    autoUpdater.on('download-progress', (progress) => {
        mainWindow.webContents.send('update:progress', {
            percent: progress.percent,
            speed: progress.bytesPerSecond,
        })
    })
    
    autoUpdater.on('update-downloaded', () => {
        mainWindow.webContents.send('update:downloaded')
    })
}

// IPC 处理
ipcMain.handle('update:download', () => autoUpdater.downloadUpdate())
ipcMain.handle('update:install', () => autoUpdater.quitAndInstall())
```

---

## 三、系统托盘

```typescript
import { Tray, Menu, nativeImage } from 'electron'
import path from 'node:path'

let tray: Tray | null = null

export function createTray(mainWindow: BrowserWindow) {
    const icon = nativeImage.createFromPath(
        path.join(__dirname, '../../build/tray-icon.png')
    ).resize({ width: 16, height: 16 })
    
    tray = new Tray(icon)
    
    const contextMenu = Menu.buildFromTemplate([
        { label: '显示窗口', click: () => mainWindow.show() },
        { label: '隐藏窗口', click: () => mainWindow.hide() },
        { type: 'separator' },
        {
            label: '设置',
            submenu: [
                { label: '开机启动', type: 'checkbox', checked: false },
                { label: '最小化到托盘', type: 'checkbox', checked: true },
            ],
        },
        { type: 'separator' },
        { label: '退出', click: () => app.quit() },
    ])
    
    tray.setToolTip('MyApp')
    tray.setContextMenu(contextMenu)
    
    tray.on('double-click', () => mainWindow.show())
}
```

---

## 四、原生菜单与快捷键

```typescript
import { Menu, globalShortcut } from 'electron'

// 应用菜单
const template: Electron.MenuItemConstructorOptions[] = [
    {
        label: app.name,
        submenu: [
            { role: 'about' },
            { type: 'separator' },
            { role: 'quit' },
        ],
    },
    {
        label: '文件',
        submenu: [
            { label: '新建', accelerator: 'CmdOrCtrl+N', click: handleNew },
            { label: '打开', accelerator: 'CmdOrCtrl+O', click: handleOpen },
            { label: '保存', accelerator: 'CmdOrCtrl+S', click: handleSave },
        ],
    },
    {
        label: '编辑',
        submenu: [
            { role: 'undo' },
            { role: 'redo' },
            { type: 'separator' },
            { role: 'cut' },
            { role: 'copy' },
            { role: 'paste' },
        ],
    },
]

Menu.setApplicationMenu(Menu.buildFromTemplate(template))

// 全局快捷键
app.whenReady().then(() => {
    globalShortcut.register('CmdOrCtrl+Shift+I', () => {
        mainWindow?.webContents.toggleDevTools()
    })
})
```

---

## 五、Electron 性能优化

| 优化 | 方法 |
|------|------|
| 启动速度 | 延迟加载非必要模块 |
| 内存占用 | `win.webContents.setBackgroundThrottling(true)` |
| 窗口创建 | 预创建隐藏窗口，显示时直接 show |
| 渲染性能 | 同 Web 优化（虚拟滚动、减少重绘） |
| 包体积 | `files` 字段排除不必要文件 |

---

## 六、常见面试题

### Q1: Electron 的缺点？

- 包体积大（~150MB，因为内置 Chromium + Node.js）
- 内存占用高（每个窗口 ~50-100MB）
- 安全性需要仔细配置
- 不适合轻量级工具

### Q2: electron-forge 和 electron-builder 怎么选？

- **electron-builder**：成熟稳定，配置灵活，社区最大
- **electron-forge**：Electron 官方推荐，集成了 Vite/Webpack，更现代

---

## 导航

⬅️ [[01-Electron基础架构]] | ➡️ [[03-Tauri入门(Rust替代方案)]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
