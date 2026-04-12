---
tags:
  - Frontend
  - Node.js
  - JWT
  - OAuth
  - 认证
  - 安全
aliases:
  - JWT认证
  - OAuth2.0
  - Node安全
phase: 3
---

# 04 - 认证与安全 (JWT / OAuth)

> **学习目标**：掌握 Node.js 中的 JWT 认证流程、OAuth2.0 授权、常见安全防护。

> [!info] 🔗 关联知识
> - Express 中间件 → [[02-Express与Koa框架|认证中间件]]
> - 前端存储 → [[../0.Web基础/07-Web Storage与浏览器API|Cookie/localStorage]]
> - Go 对比 → Go JWT 签发与验证

---

## 一、JWT 认证

### 1.1 JWT 结构

```
eyJhbGciOiJIUzI1NiJ9.eyJ1c2VySWQiOjEsInJvbGUiOiJhZG1pbiJ9.xxxxx
       Header              Payload                    Signature

Header:  { "alg": "HS256", "typ": "JWT" }
Payload: { "userId": 1, "role": "admin", "exp": 1700000000 }
Signature: HMAC-SHA256(base64(header) + "." + base64(payload), SECRET)
```

### 1.2 实现

```typescript
import jwt from 'jsonwebtoken'
import bcrypt from 'bcrypt'

const SECRET = process.env.JWT_SECRET!
const EXPIRES_IN = '7d'

// 注册
async function register(email: string, password: string, name: string) {
    const hashed = await bcrypt.hash(password, 10)
    const user = await prisma.user.create({
        data: { email, password: hashed, name },
    })
    return generateTokens(user)
}

// 登录
async function login(email: string, password: string) {
    const user = await prisma.user.findUnique({ where: { email } })
    if (!user) throw new Error('User not found')
    
    const valid = await bcrypt.compare(password, user.password)
    if (!valid) throw new Error('Invalid password')
    
    return generateTokens(user)
}

// 生成 Token
function generateTokens(user: { id: number; role: string }) {
    const accessToken = jwt.sign(
        { userId: user.id, role: user.role },
        SECRET,
        { expiresIn: '15m' },
    )
    const refreshToken = jwt.sign(
        { userId: user.id },
        SECRET,
        { expiresIn: '7d' },
    )
    return { accessToken, refreshToken }
}

// 认证中间件
function auth(req: Request, res: Response, next: NextFunction) {
    const token = req.headers.authorization?.replace('Bearer ', '')
    if (!token) return res.status(401).json({ error: 'No token' })
    
    try {
        const payload = jwt.verify(token, SECRET) as { userId: number; role: string }
        req.user = payload
        next()
    } catch {
        res.status(401).json({ error: 'Invalid token' })
    }
}

// 角色守卫
function requireRole(...roles: string[]) {
    return (req: Request, res: Response, next: NextFunction) => {
        if (!roles.includes(req.user!.role)) {
            return res.status(403).json({ error: 'Forbidden' })
        }
        next()
    }
}
```

### 1.3 Token 刷新流程

```
1. 登录 → 获取 accessToken(15min) + refreshToken(7d)
2. 请求 → Authorization: Bearer <accessToken>
3. accessToken 过期 → 前端用 refreshToken 请求新 accessToken
4. refreshToken 过期 → 重新登录
```

```typescript
// 前端拦截器
axios.interceptors.response.use(
    (res) => res,
    async (error) => {
        if (error.response?.status === 401 && !error.config._retry) {
            error.config._retry = true
            const { accessToken } = await refreshTokenApi()
            localStorage.setItem('token', accessToken)
            error.config.headers.Authorization = `Bearer ${accessToken}`
            return axios(error.config)
        }
        return Promise.reject(error)
    },
)
```

---

## 二、OAuth 2.0

### 2.1 授权码流程

```
1. 用户点击 "GitHub 登录"
2. 前端重定向到 GitHub 授权页面
3. 用户同意 → GitHub 回调到你的服务器，带上 code
4. 服务器用 code 向 GitHub 换取 access_token
5. 服务器用 access_token 获取用户信息
6. 服务器创建/关联本地用户，返回你自己的 JWT
```

```typescript
// GitHub OAuth 示例
app.get('/auth/github', (req, res) => {
    const url = `https://github.com/login/oauth/authorize?client_id=${GITHUB_CLIENT_ID}&redirect_uri=${CALLBACK_URL}&scope=user:email`
    res.redirect(url)
})

app.get('/auth/github/callback', async (req, res) => {
    const { code } = req.query
    
    // 用 code 换 token
    const tokenRes = await fetch('https://github.com/login/oauth/access_token', {
        method: 'POST',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
        body: JSON.stringify({
            client_id: GITHUB_CLIENT_ID,
            client_secret: GITHUB_CLIENT_SECRET,
            code,
        }),
    })
    const { access_token } = await tokenRes.json()
    
    // 获取用户信息
    const userRes = await fetch('https://api.github.com/user', {
        headers: { Authorization: `Bearer ${access_token}` },
    })
    const githubUser = await userRes.json()
    
    // 创建或关联本地用户
    const user = await findOrCreateUser(githubUser)
    const jwt = generateTokens(user)
    
    res.redirect(`${FRONTEND_URL}/auth/callback?token=${jwt.accessToken}`)
})
```

---

## 三、安全防护

| 威胁 | 防护 |
|------|------|
| XSS | CSP 头、输入转义、HttpOnly Cookie |
| CSRF | SameSite Cookie、CSRF Token |
| SQL 注入 | ORM 参数化查询（Prisma 自动处理） |
| 暴力破解 | 限速（rate-limit）、账户锁定 |
| 敏感数据泄露 | HTTPS、环境变量、不返回密码字段 |

```typescript
import helmet from 'helmet'
import rateLimit from 'express-rate-limit'
import cors from 'cors'

app.use(helmet())       // 安全 HTTP 头
app.use(cors({ origin: FRONTEND_URL, credentials: true }))
app.use(rateLimit({ windowMs: 15 * 60 * 1000, max: 100 })) // 15 分钟 100 次
```

---

## 四、常见面试题

### Q1: JWT 存在 Cookie 还是 localStorage？

| | Cookie (HttpOnly) | localStorage |
|---|-------------------|-------------|
| XSS 防护 | ✅ JS 无法读取 | ❌ JS 可读取 |
| CSRF 防护 | ❌ 需额外防护 | ✅ 不自动发送 |
| 推荐 | 生产环境推荐 | 简单项目可用 |

### Q2: Access Token 和 Refresh Token 为什么要分开？

Access Token 短期有效（15min），即使泄露影响小。Refresh Token 长期有效但只用于换取新 Access Token，可以存在 HttpOnly Cookie 中增强安全性。

---

## 导航

⬅️ [[03-数据库操作(Prisma-Drizzle)]] | ➡️ [[05-REST与GraphQL-API设计]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
