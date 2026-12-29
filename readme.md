# ⚙️ 撮合交易微服务系统（Go + gRPC + Kafka）

本项目是一个基于 **Go、gRPC、Kafka** 的轻量级撮合交易系统示例，支持「下单 → 撮合 → 异步清算」完整链路。  
系统采用冷热分区策略，将高频撮合的订单保留在内存中（热区），长期无活跃订单自动迁移到冷区（Redis/数据库）。  

---

## 🧱 架构概览
```yaml
用户 → [Order Service] → Kafka(order-topic) → [Match Service] → Kafka(settle-topic) → [Settle Service]
```

| 模块 | 通信方式 | 功能说明 |
|------|-----------|----------|
| **Order Service** | gRPC | 接收下单请求，写入热区缓存，并异步发送至 Kafka 进行撮合 |
| **Match Service** | Kafka 消费 | 撮合撮合订单，生成成交信息，异步发送清算事件 |
| **Settle Service** | Kafka 消费 | 执行资金清算，更新状态并转移订单到冷区（Redis/DB） |

## 📂 项目结构
```yaml
match-engine/
├── go.mod
├── proto/
│ └── order.proto # gRPC 协议定义
├── internal/
│ ├── x_kafka/ # Kafka 封装层
│ │ ├── producer.go
│ │ └── consumer.go
│ ├── order/ # 下单服务
│ │ ├── service.go
│ │ ├── handler.go
│ │ └── repository.go
│ ├── match/ # 撮合引擎
│ │ └── matcher.go
│ └── settle/ # 清算服务
│ └── settle.go
└── cmd/
├── order_svc/main.go # 下单微服务入口
├── match_svc/main.go # 撮合微服务入口
└── settle_svc/main.go # 清算微服务入口
```

## 🚀 功能链路说明

### 1️⃣ 下单服务（Order Service）
- 提供 gRPC 接口：`PlaceOrder`
- 生成订单 ID
- 将订单暂存于 **内存热区**
- 通过 `x_kafka.Producer` 异步发送至 Kafka 主题：`order-topic`

### 2️⃣ 撮合服务（Match Service）
- 订阅 Kafka `order-topic`
- 撮合引擎匹配买卖单（本示例中模拟撮合）
- 将撮合结果异步发布至 Kafka `settle-topic`

### 3️⃣ 清算服务（Settle Service）
- 消费 Kafka `settle-topic`
- 模拟结算逻辑（例如计算金额）
- 将订单从 **热区转移到冷区**

---

## ❄️ 冷热分区策略

| 区域 | 存储介质 | 特点 |
|------|-----------|------|
| **热区（Hot Zone）** | Go 内存（sync.Map） | 处理速度快、适用于活跃订单 |
| **冷区（Cold Zone）** | Redis 或数据库 | 存储长时间未活跃订单，节省内存占用 |

> ✅ 实际生产中可增加 Redis 自动过期与异步落盘机制。

---

## ⚙️ 环境依赖

| 组件 | 版本 | 说明 |
|------|------|------|
| Go | ≥ 1.20 | 主语言 |
| Kafka | ≥ 2.8 | 消息队列 |
| protoc | ≥ 3.20 | gRPC 协议编译器 |
| protoc-gen-go | 最新 | Go Protobuf 插件 |
| protoc-gen-go-grpc | 最新 | gRPC 插件 |

---

## 🧩 安装依赖

```bash
# 安装 protoc 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 生成 gRPC 代码
protoc --go_out=. --go-grpc_out=. proto/order.proto

# 拉取 Go 依赖
go mod tidy
🧠 启动服务
确保本地已启动 Kafka（默认监听 localhost:9092），然后分别运行三个服务：

# 启动下单服务
go run cmd/order_svc/main.go

# 启动撮合服务
go run cmd/match_svc/main.go

# 启动清算服务
go run cmd/settle_svc/main.go
```

🧪 测试下单流程
可使用 grpcurl 或编写客户端测试调用：
``` graphql
grpcurl -plaintext -d '{
  "user_id": "u123",
  "symbol": "BTC/USDT",
  "price": 45000,
  "quantity": 0.1,
  "side": "buy"
}' localhost:50051 orderpb.OrderService/PlaceOrder

输出日志示例
🚀 OrderService gRPC 启动 :50051
⚙️ 撮合引擎处理中: buy BTC/USDT 0.10@45000.00
💰 清算完成: ORD-32415234 已撮合，金额=4500.00
```

🔥 优化方向
✅ Redis 实现冷区持久化

✅ Kafka 分区策略优化（按交易对）

✅ 撮合逻辑改为挂单簿算法（OrderBook）

✅ 增加 Prometheus 监控

✅ 使用 Docker Compose 启动 Kafka + Redis + 三服务

🧭 技术要点回顾
技术点	作用
gRPC	高效的 RPC 通信，服务间同步调用
Kafka	异步消息解耦，提高系统吞吐
sync.Map	并发安全内存热区
冷热分区	平衡性能与资源使用
微服务拆分	可独立部署与扩展

---

💬 作者提示：本项目适用于撮合交易、下单清算、异步队列等业务场景的架构演示。
生产环境请补充 Redis、数据库、异常重试机制及数据一致性保障。