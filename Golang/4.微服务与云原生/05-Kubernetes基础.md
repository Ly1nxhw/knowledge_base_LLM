---
tags:
  - golang
  - 微服务
  - Kubernetes
  - K8s
  - 云原生
aliases:
  - Kubernetes基础
  - Go K8s
  - Kubernetes
  - K8s 部署
phase: 3
---

# 05 - Kubernetes 基础

> **学习目标**：理解 Kubernetes 核心概念、资源对象、Go 应用部署实践。

> [!info] 🔗 关联知识
> - Docker 基础 → [[04-Docker与容器化]]
> - 微服务架构 → [[01-微服务架构设计|服务发现]]
> - 健康检查 → [[01-微服务架构设计|healthz]]
> - 优雅关闭 → [[05-并发设计模式|Graceful Shutdown]]
> - gRPC 服务 → [[02-gRPC与Protobuf]]

---

## 一、Kubernetes 架构

```
┌─────────────────────────────────────────────────┐
│                Control Plane                     │
│  ┌──────────┐ ┌──────────┐ ┌────────────────┐  │
│  │ API Server│ │ Scheduler│ │Controller Manager│  │
│  └──────────┘ └──────────┘ └────────────────┘  │
│  ┌──────────┐                                   │
│  │   etcd   │  (分布式键值存储)                    │
│  └──────────┘                                   │
└─────────────────────────────────────────────────┘
         │
┌────────┼────────────────────────────────────────┐
│        ▼         Worker Nodes                    │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐      │
│  │  Node 1  │  │  Node 2  │  │  Node 3  │      │
│  │ ┌──────┐ │  │ ┌──────┐ │  │ ┌──────┐ │      │
│  │ │Pod A │ │  │ │Pod B │ │  │ │Pod C │ │      │
│  │ │Pod D │ │  │ │Pod E │ │  │ │Pod F │ │      │
│  │ └──────┘ │  │ └──────┘ │  │ └──────┘ │      │
│  │ kubelet  │  │ kubelet  │  │ kubelet  │      │
│  │ kube-proxy│  │ kube-proxy│  │ kube-proxy│      │
│  └──────────┘  └──────────┘  └──────────┘      │
└─────────────────────────────────────────────────┘
```

---

## 二、核心资源对象

### 2.1 Pod — 最小调度单元

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: myapp
  labels:
    app: myapp
spec:
  containers:
  - name: myapp
    image: myapp:v1
    ports:
    - containerPort: 8080
    resources:
      requests:
        cpu: "100m"      # 0.1 核
        memory: "128Mi"
      limits:
        cpu: "500m"
        memory: "256Mi"
    livenessProbe:
      httpGet:
        path: /healthz
        port: 8080
      initialDelaySeconds: 5
      periodSeconds: 10
    readinessProbe:
      httpGet:
        path: /readyz
        port: 8080
      initialDelaySeconds: 3
      periodSeconds: 5
```

### 2.2 Deployment — 无状态应用管理

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp
spec:
  replicas: 3                    # 3 个副本
  selector:
    matchLabels:
      app: myapp
  strategy:
    type: RollingUpdate          # 滚动更新
    rollingUpdate:
      maxSurge: 1                # 最多多创建 1 个
      maxUnavailable: 0          # 不允许不可用
  template:
    metadata:
      labels:
        app: myapp
    spec:
      containers:
      - name: myapp
        image: myapp:v1
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          valueFrom:
            configMapKeyRef:
              name: myapp-config
              key: db_host
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: myapp-secrets
              key: db_password
```

### 2.3 Service — 服务发现与负载均衡

```yaml
apiVersion: v1
kind: Service
metadata:
  name: myapp-service
spec:
  selector:
    app: myapp
  type: ClusterIP              # 集群内部访问
  ports:
  - port: 80                   # Service 端口
    targetPort: 8080           # Pod 端口
    protocol: TCP
---
# 外部访问
apiVersion: v1
kind: Service
metadata:
  name: myapp-external
spec:
  selector:
    app: myapp
  type: LoadBalancer
  ports:
  - port: 80
    targetPort: 8080
```

### 2.4 ConfigMap 与 Secret

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: myapp-config
data:
  db_host: "postgres-service"
  log_level: "info"
  config.yaml: |
    server:
      port: 8080
      timeout: 30s
---
apiVersion: v1
kind: Secret
metadata:
  name: myapp-secrets
type: Opaque
data:
  db_password: cGFzc3dvcmQ=     # base64 编码
  jwt_secret: c2VjcmV0MTIz
```

### 2.5 Ingress — 外部流量入口

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: myapp-ingress
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
spec:
  rules:
  - host: api.myapp.com
    http:
      paths:
      - path: /api/v1/users
        pathType: Prefix
        backend:
          service:
            name: user-service
            port:
              number: 80
      - path: /api/v1/orders
        pathType: Prefix
        backend:
          service:
            name: order-service
            port:
              number: 80
```

---

## 三、常用 kubectl 命令

```bash
# 部署
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml

# 查看
kubectl get pods
kubectl get deployments
kubectl get services
kubectl describe pod myapp-xxx

# 日志
kubectl logs myapp-xxx
kubectl logs -f myapp-xxx          # 实时日志

# 调试
kubectl exec -it myapp-xxx -- sh   # 进入容器
kubectl port-forward myapp-xxx 8080:8080  # 端口转发

# 扩缩容
kubectl scale deployment myapp --replicas=5

# 滚动更新
kubectl set image deployment/myapp myapp=myapp:v2
kubectl rollout status deployment/myapp
kubectl rollout undo deployment/myapp    # 回滚
```

---

## 四、Go 应用 K8s 最佳实践

### 4.1 优雅关闭（配合 K8s）

```go
// K8s 发送 SIGTERM → preStop hook → 等待 → SIGKILL
func main() {
    server := &http.Server{Addr: ":8080", Handler: mux}

    go func() {
        if err := server.ListenAndServe(); err != http.ErrServerClosed {
            log.Fatal(err)
        }
    }()

    // 等待 SIGTERM
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    // 给 K8s 时间更新 Endpoints
    time.Sleep(5 * time.Second)

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    server.Shutdown(ctx)
}
```

### 4.2 配置管理

```go
type Config struct {
    Server struct {
        Port    string `env:"SERVER_PORT" envDefault:"8080"`
        Timeout int    `env:"SERVER_TIMEOUT" envDefault:"30"`
    }
    DB struct {
        Host     string `env:"DB_HOST" envDefault:"localhost"`
        Password string `env:"DB_PASSWORD,required"`
    }
}
// 12-Factor App: 配置从环境变量读取
```

---

## 五、关键要点总结

| 要点 | 描述 |
|------|------|
| Pod | 最小调度单元，包含一个或多个容器 |
| Deployment | 管理无状态应用的副本和更新 |
| Service | 服务发现和负载均衡 |
| ConfigMap/Secret | 外部化配置管理 |
| Ingress | 外部流量路由 |
| 优雅关闭 | SIGTERM + preStop + Shutdown |

---

## 导航

⬅️ 上一篇 [[04-Docker与容器化]] ｜ ➡️ 下一章 [[01-内存管理与GC|底层原理]] ｜ 🏠 [[Golang README|Go 学习路线图]]
