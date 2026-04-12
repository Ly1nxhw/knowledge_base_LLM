---
tags:
  - golang
  - 微服务
  - gRPC
  - protobuf
  - RPC
aliases:
  - gRPC与Protobuf
  - Go gRPC
  - Protobuf
  - 远程过程调用
phase: 3
---

# 02 - gRPC 与 Protobuf

> **学习目标**：掌握 gRPC 的核心概念、Protobuf 序列化、四种通信模式，以及在 Go 中的完整实践。

> [!info] 🔗 关联知识
> - REST 对比 → [[02-RESTful-API设计|REST vs gRPC]]
> - HTTP/2 → [[01-net-http源码分析]]
> - 微服务通信 → [[01-微服务架构设计|服务间通信]]
> - Context → [[04-Context机制|gRPC Context]]
> - 中间件 → [[03-中间件模式|gRPC Interceptor]]
> - Struct 定义 → [[05-Struct与方法|Protobuf 生成的 struct]]

---

## 一、gRPC 概述

### 1.1 什么是 gRPC

```
gRPC = Google Remote Procedure Call

特点:
- HTTP/2 传输（多路复用、头部压缩、双向流）
- Protobuf 序列化（二进制，高效）
- 强类型 IDL（接口定义语言）
- 跨语言（Go, Java, Python, C++, ...）
- 内置认证、负载均衡、健康检查
```

### 1.2 REST vs gRPC

| 特性 | REST | gRPC |
|------|------|------|
| 协议 | HTTP/1.1 | HTTP/2 |
| 序列化 | JSON (文本) | Protobuf (二进制) |
| 性能 | 一般 | 高 (比 JSON 快 5-10x) |
| IDL | OpenAPI/Swagger (可选) | .proto (必须) |
| 流式 | 不支持 (除 WebSocket) | 原生支持 |
| 浏览器 | 原生支持 | 需要 gRPC-Web |
| 适用 | 外部 API | 内部服务通信 |

---

## 二、Protobuf

### 2.1 .proto 文件定义

```protobuf
syntax = "proto3";

package user;

option go_package = "github.com/myapp/api/user";

// 消息定义
message User {
    int64 id = 1;           // 字段编号（不是值）
    string name = 2;
    string email = 3;
    int32 age = 4;
    repeated string roles = 5;  // 重复字段 = slice
    optional string avatar = 6; // 可选字段
    Status status = 7;

    // 嵌套枚举
    enum Status {
        UNKNOWN = 0;
        ACTIVE = 1;
        INACTIVE = 2;
        BANNED = 3;
    }
}

// 请求/响应消息
message CreateUserRequest {
    string name = 1;
    string email = 2;
    int32 age = 3;
}

message CreateUserResponse {
    User user = 1;
}

message GetUserRequest {
    int64 id = 1;
}

message ListUsersRequest {
    int32 page = 1;
    int32 page_size = 2;
}

message ListUsersResponse {
    repeated User users = 1;
    int32 total = 2;
}

// 服务定义
service UserService {
    // Unary (一元)
    rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
    rpc GetUser(GetUserRequest) returns (User);

    // Server Streaming (服务端流)
    rpc ListUsers(ListUsersRequest) returns (stream User);

    // Client Streaming (客户端流)
    rpc UploadUsers(stream CreateUserRequest) returns (ListUsersResponse);

    // Bidirectional Streaming (双向流)
    rpc Chat(stream ChatMessage) returns (stream ChatMessage);
}

message ChatMessage {
    string user = 1;
    string text = 2;
}
```

### 2.2 字段编号规则

```
- 编号 1-15 用 1 字节编码（高频字段用这些编号）
- 编号 16-2047 用 2 字节编码
- 编号范围 1 到 536870911
- 19000-19999 保留
- ⚠️ 编号一旦使用，永远不要修改或复用（向后兼容）
```

### 2.3 代码生成

```bash
# 安装工具
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 生成代码
protoc --go_out=. --go-grpc_out=. api/proto/user.proto
```

---

## 三、四种通信模式

### 3.1 Unary（一元调用）

```go
// 服务端实现
func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    user, err := s.store.FindByID(ctx, req.Id)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "user %d not found", req.Id)
    }
    return user.ToProto(), nil
}

// 客户端调用
resp, err := client.GetUser(ctx, &pb.GetUserRequest{Id: 123})
```

### 3.2 Server Streaming（服务端流）

```go
// 服务端：逐条发送
func (s *server) ListUsers(req *pb.ListUsersRequest, stream pb.UserService_ListUsersServer) error {
    users := s.store.FindAll()
    for _, user := range users {
        if err := stream.Send(user.ToProto()); err != nil {
            return err
        }
    }
    return nil
}

// 客户端：逐条接收
stream, err := client.ListUsers(ctx, &pb.ListUsersRequest{})
for {
    user, err := stream.Recv()
    if err == io.EOF { break }
    if err != nil { return err }
    fmt.Println(user.Name)
}
```

### 3.3 Client Streaming（客户端流）

```go
// 客户端：批量发送
stream, _ := client.UploadUsers(ctx)
for _, user := range users {
    stream.Send(&pb.CreateUserRequest{Name: user.Name, Email: user.Email})
}
resp, err := stream.CloseAndRecv()  // 接收汇总响应
```

### 3.4 Bidirectional Streaming（双向流）

```go
// 实时聊天
stream, _ := client.Chat(ctx)
// 发送
go func() {
    for _, msg := range messages {
        stream.Send(&pb.ChatMessage{User: "alice", Text: msg})
    }
    stream.CloseSend()
}()
// 接收
for {
    msg, err := stream.Recv()
    if err == io.EOF { break }
    fmt.Printf("%s: %s\n", msg.User, msg.Text)
}
```

---

## 四、gRPC 错误处理

```go
import "google.golang.org/grpc/status"
import "google.golang.org/grpc/codes"

// 返回错误
return nil, status.Errorf(codes.NotFound, "user %d not found", id)
return nil, status.Errorf(codes.InvalidArgument, "name is required")
return nil, status.Errorf(codes.Internal, "database error: %v", err)

// 客户端检查错误
resp, err := client.GetUser(ctx, req)
if err != nil {
    st, ok := status.FromError(err)
    if ok {
        switch st.Code() {
        case codes.NotFound:
            // 处理未找到
        case codes.InvalidArgument:
            // 处理参数错误
        }
    }
}
```

### gRPC 状态码

| 代码 | 含义 | HTTP 等价 |
|------|------|-----------|
| OK | 成功 | 200 |
| NotFound | 未找到 | 404 |
| InvalidArgument | 参数错误 | 400 |
| Unauthenticated | 未认证 | 401 |
| PermissionDenied | 无权限 | 403 |
| Internal | 内部错误 | 500 |
| Unavailable | 服务不可用 | 503 |
| DeadlineExceeded | 超时 | 504 |

---

## 五、gRPC Interceptor（拦截器）

```go
// 等同于 HTTP 中间件
// 一元拦截器
func loggingUnaryInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    start := time.Now()
    resp, err := handler(ctx, req)
    log.Printf("gRPC %s %v %v", info.FullMethod, time.Since(start), err)
    return resp, err
}

// 注册拦截器
server := grpc.NewServer(
    grpc.UnaryInterceptor(loggingUnaryInterceptor),
    grpc.StreamInterceptor(loggingStreamInterceptor),
)
```

---

## 六、关键要点总结

| 要点 | 描述 |
|------|------|
| Protobuf | 二进制序列化，比 JSON 快 5-10x |
| 四种模式 | Unary / Server Stream / Client Stream / Bidi Stream |
| 状态码 | codes.NotFound, codes.Internal 等 |
| Interceptor | gRPC 版中间件（认证、日志、监控） |
| 适用场景 | 微服务内部通信，高性能 RPC |

---

## 七、面试高频考点

**Q1: gRPC 和 REST 有什么本质区别？**

**A**: ① 协议：gRPC 基于 HTTP/2（多路复用、头压缩），REST 通常 HTTP/1.1 ② 编码：gRPC 用 Protobuf（二进制、体积小 3-10x），REST 用 JSON（文本、可读性好）③ 契约：gRPC 强制 proto 定义（代码生成），REST 可选 OpenAPI ④ 流式：gRPC 原生支持 4 种流模式，REST 需 WebSocket/SSE。

**Q2: Protobuf 为什么比 JSON 快？**

**A**: ① 二进制编码，无键名冗余（用字段编号代替）② 使用 varint 编码整数 ③ 编解码是编译期代码生成，无运行时反射 ④ 没有空格、引号等文本开销。代价是不可读，调试需要工具。

**Q3: gRPC 的四种通信模式分别适用什么场景？**

**A**: ① Unary：普通请求-响应（CRUD）② Server Streaming：服务端推送大量数据（日志流、订阅通知）③ Client Streaming：客户端批量上传（文件上传、批量写入）④ Bidi Streaming：实时双向通信（聊天、协作编辑）。

**Q4: gRPC 的拦截器（Interceptor）和 HTTP 中间件有什么区别？**

**A**: 概念相同（请求前后插入逻辑），实现不同：gRPC 拦截器分 Unary 和 Stream 两种，通过 `grpc.UnaryInterceptor` 注册。多个拦截器用 `grpc.ChainUnaryInterceptor` 链式组合。常用于认证、日志、指标、超时控制。

**Q5: gRPC 服务如何做负载均衡？**

**A**: ① 客户端负载均衡：gRPC 内置 `round_robin` 策略 + 服务发现（etcd/DNS）② 代理层：Envoy/Nginx（需支持 HTTP/2 + gRPC 协议）③ K8s 环境：headless Service + 客户端负载均衡，或 Istio sidecar。注意 HTTP/2 长连接会导致连接级负载不均，需用请求级负载均衡。

---

## 导航

⬅️ 上一篇 [[01-微服务架构设计]] ｜ ➡️ 下一篇 [[03-消息队列]] ｜ 🏠 [[Golang README|Go 学习路线图]]
