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

### 4.2 client-go SDK 基础

```go
// go get k8s.io/client-go@latest

import (
    "context"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/clientcmd"
)

func main() {
    // 集群内运行用 rest.InClusterConfig()
    // 本地开发用 kubeconfig
    config, _ := clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
    clientset, _ := kubernetes.NewForConfig(config)

    // 列出 Pod
    pods, _ := clientset.CoreV1().Pods("default").List(
        context.Background(), metav1.ListOptions{},
    )
    for _, pod := range pods.Items {
        fmt.Printf("Pod: %s Status: %s\n", pod.Name, pod.Status.Phase)
    }

    // Watch 事件（实时监听变化）
    watcher, _ := clientset.CoreV1().Pods("default").Watch(
        context.Background(), metav1.ListOptions{},
    )
    for event := range watcher.ResultChan() {
        pod := event.Object.(*corev1.Pod)
        fmt.Printf("[%s] Pod: %s\n", event.Type, pod.Name)
        // event.Type: ADDED / MODIFIED / DELETED
    }
}
```

### 4.3 配置管理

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

## 六、面试高频考点

**Q1: K8s 中 Pod、Deployment、Service 的关系？**

**A**: Pod 是最小调度单元（一个或多个容器）。Deployment 管理 Pod 的副本数和更新策略（如 RollingUpdate）。Service 为一组 Pod 提供稳定的访问入口（ClusterIP/NodePort/LoadBalancer），通过 label selector 关联 Pod。

**Q2: Pod 的生命周期和常见状态？**

**A**: Pending（等待调度）→ Running（容器运行中）→ Succeeded/Failed（终止）。常见异常状态：CrashLoopBackOff（反复崩溃重启）、ImagePullBackOff（拉取镜像失败）、OOMKilled（内存超限被杀）。

**Q3: livenessProbe 和 readinessProbe 的区别？**

**A**: liveness 检测容器是否存活——失败则重启容器（解决死锁/僵尸进程）。readiness 检测容器是否就绪——失败则从 Service 的 Endpoints 中移除（不接收流量）。Go 应用通常 `/healthz` 做 liveness，`/readyz` 做 readiness。

**Q4: 滚动更新是怎么工作的？如何回滚？**

**A**: Deployment 创建新 ReplicaSet，逐步增加新 Pod、减少旧 Pod。`maxSurge=1` 最多多 1 个新 Pod，`maxUnavailable=0` 不允许减少可用数。回滚：`kubectl rollout undo deployment/name`，会切换到上一个 ReplicaSet。

**Q5: ConfigMap 和 Secret 有什么区别？Secret 安全吗？**

**A**: ConfigMap 存明文配置，Secret 存敏感数据（base64 编码，**非加密**）。Secret 默认只是 base64，不安全。要真正安全需要：① 开启 etcd 加密 ② 用 External Secrets Operator 对接 Vault/AWS Secrets Manager ③ RBAC 限制访问。

---

## 导航

⬅️ 上一篇 [[04-Docker与容器化]] ｜ ➡️ 下一章 [[01-内存管理与GC|底层原理]] ｜ 🏠 [[Golang README|Go 学习路线图]]
