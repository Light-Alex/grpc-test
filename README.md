# grpc-test
## 项目介绍
一个简单的grpc项目，包含服务端和客户端demo

## 项目结构
```
grpc-server-test/
├── go.mod                          # Go 模块定义
├── go.sum                          # 依赖锁定文件
├── main.go                         # 应用程序入口点
├── proto/                          # Protocol Buffers 定义
│   ├── hello.proto                 # 服务定义文件
│   ├── hello.pb.go                 # 生成的 Go 消息类型
│   └── hello_grpc.pb.go            # 生成的 gRPC 服务代码
├── controller/                     # 业务逻辑控制器
│   └── hello_server.go             # HelloService 实现
├── interceptor/                    # 服务端拦截器
│   └── interceptor.go              # 服务端拦截器实现
├── .gitignore                      # Git 忽略文件
└── README.md                       # 项目说明文档
```

```
grpc-client-test/
├── go.mod                          # Go 模块定义
├── go.sum                          # 依赖锁定文件
├── main.go                         # 应用程序入口点
├── proto/                          # Protocol Buffers 定义
│   ├── hello.proto                 # 服务定义文件
│   ├── hello.pb.go                 # 生成的 Go 消息类型
│   └── hello_grpc.pb.go            # 生成的 gRPC 服务代码
├── client/                         # 客户端
│   └── client.go                   # 客户端封装
├── interceptor/                    # 客户端拦截器
│   └── interceptor.go              # 客户端拦截器实现
├── .gitignore                      # Git 忽略文件
└── README.md                       # 项目说明文档
```

## 项目启动
```bash
# 启动服务端
cd grpc-server-test
go run main.go

# 启动客户端
cd ../grpc-client-test
go run main.go
```

## 项目测试
### 使用gRPCurl测试
```bash
# mac安装
brew install grpcurl

# linux & windows
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# 列出所有可用的服务
grpcurl -plaintext localhost:9090 list
# 输出
# grpc.reflection.v1.ServerReflection
# grpc.reflection.v1alpha.ServerReflection
# hello.HelloService

# 列出 HelloService 的方法
grpcurl -plaintext localhost:9090 list hello.HelloService
# 输出
# hello.HelloService.BidiHello
# hello.HelloService.LotsOfGreetings
# hello.HelloService.LotsOfReplies
# hello.HelloService.SayHello

# 查看SayHello方法的详细信息
grpcurl -plaintext localhost:9090 describe hello.HelloService.SayHello
# 输出
# hello.HelloService.SayHello is a method:
# rpc SayHello ( .hello.HelloRequest ) returns ( .hello.HelloResponse )

# 调用简单 RPC
grpcurl -plaintext -d '{"name": "Alice", "age": 25}' localhost:9090 hello.HelloService/SayHello
# 输出
# {
#   "greeting": "Hello, Alice! (Age: 25)",
#   "timestamp": "2025-12-15T13:28:59.440385300Z"
# }

# 调用流式 RPC
grpcurl -plaintext -d '{"name": "Stream"}' localhost:9090 hello.HelloService/LotsOfReplies
# 输出
# {
#   "greeting": "Reply #1 for Stream",
#   "timestamp": "2025-12-15T13:31:11.657606900Z"
# }
# {
#   "greeting": "Reply #2 for Stream",
#   "timestamp": "2025-12-15T13:31:12.657943300Z"
# }
# {
#   "greeting": "Reply #3 for Stream",
#   "timestamp": "2025-12-15T13:31:13.658223Z"
# }
# {
#   "greeting": "Reply #4 for Stream",
#   "timestamp": "2025-12-15T13:31:14.659044700Z"
# }
# {
#   "greeting": "Reply #5 for Stream",
#   "timestamp": "2025-12-15T13:31:15.659548700Z"
# }

# 测试List方法
grpcurl -plaintext localhost:9090 grpc.health.v1.Health/List
# 输出
# {
#   "statuses": {
#     "hello.HelloService": {
#       "status": "SERVING"
#     }
#   }
# }

# 测试特定服务的Check方法
grpcurl -plaintext -d '{"service": "hello.HelloService"}' localhost:9090 grpc.health.v1.Health/Check
# 输出
# {
#   "status": "SERVING"
# }

# 测试整体健康状态
grpcurl -plaintext -d '{"service": ""}' localhost:9090 grpc.health.v1.Health/Check
# 输出
# {
#   "status": "SERVING"
# }
```

### 使用 BloomRPC GUI 客户端
BloomRPC 是一个图形化的 gRPC 客户端，支持：
- 导入 proto 文件
- 可视化调用方法
- 查看请求和响应
下载地址：https://github.com/bloomrpc/bloomrpc/releases
使用方法：https://juejin.cn/post/7129414359419191303