// main.go
package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	hello_controller "grpc-server-test/controller"
	"grpc-server-test/interceptor"
	pb "grpc-server-test/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

const (
	port = ":9090"
)

func main() {
	// 创建监听
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// 创建 gRPC 服务器
	s := grpc.NewServer(
		grpc.MaxRecvMsgSize(10*1024*1024),                     // 10MB 最大接收大小
		grpc.MaxSendMsgSize(10*1024*1024),                     // 10MB 最大发送大小
		grpc.UnaryInterceptor(interceptor.UnaryInterceptor),   // 注册服务端一元拦截器
		grpc.StreamInterceptor(interceptor.StreamInterceptor), // 注册服务端流拦截器

		grpc.RPCCompressor(grpc.NewGZIPCompressor()),     // 注册 GZIP 压缩器
		grpc.RPCDecompressor(grpc.NewGZIPDecompressor()), // 注册 GZIP 解压缩器
	)

	// 注册服务
	pb.RegisterHelloServiceServer(s, &hello_controller.HelloServer{})

	// 注册健康检查服务
	grpc_health_v1.RegisterHealthServer(s, &hello_controller.HealthServer{})

	// 启用服务反射（方便测试）
	// 允许客户端在运行时动态发现服务的信息
	/* 启用反射后，你可以使用各种工具来测试你的服务：
	1. 使用 grpcurl 工具测试
	# 列出所有可用的服务
	grpcurl -plaintext localhost:9090 list

	# 列出 HelloService 的方法
	grpcurl -plaintext localhost:9090 list hello.HelloService

	# 调用 SayHello 方法
	grpcurl -plaintext -d '{"name": "Alice", "age": 25}' localhost:50051 hello.HelloService/SayHello

	2. 使用 BloomRPC 或 Postman 测试
	图形化工具可以自动发现服务并生成测试界面
	*/
	// 注意：服务反射会暴露服务器的 API 结构，因此在生产环境中需要谨慎使用
	reflection.Register(s)

	// 优雅关闭处理
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down server...")
		s.GracefulStop()
	}()

	// 启动服务
	log.Printf("Server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
