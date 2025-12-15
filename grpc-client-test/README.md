# grpc-client-test
## 项目描述
grpc 客户端 demo

## 服务代码生成
```bash
# 同时生成消息和 gRPC 代码
protoc -I "E:\go_workspace\protoc-33.2-win64\include" -I . \
  --go_out=paths=source_relative:. \
  --go-grpc_out=paths=source_relative:. \
  .\proto\hello.proto
```
会在 proto 目录下生成 hello.pb.go 和 hello_grpc.pb.go 文件
- hello.pb.go 包含消息定义
- hello_grpc.pb.go 包含 gRPC 服务定义

## 服务端启动
```bash
go run main.go
```