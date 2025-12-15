// main.go
package main

import (
	"context"
	"io"
	"log"
	"time"

	"grpc-client-test/interceptor"
	pb "grpc-client-test/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	address = "localhost:9090"
)

func main() {
	// 设置gRPC 客户端连接
	conn, err := grpc.NewClient(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()), // 使用非安全连接（明文传输）
		grpc.WithBlock(),                // 阻塞直到连接成功建立或超时
		grpc.WithTimeout(5*time.Second), // 如果在5秒内无法建立连接，函数会返回超时错误
		grpc.WithUnaryInterceptor(interceptor.UnaryClientInterceptor),   // 注册客户端一元拦截器
		grpc.WithStreamInterceptor(interceptor.StreamClientInterceptor), // 注册客户端流式拦截器
	)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	// 检查gRPC服务健康状态
	checkServerHealth(conn)

	client := pb.NewHelloServiceClient(conn)

	// 简单 RPC 调用
	callSayHello(client)

	// 服务端流式调用
	callLotsOfReplies(client)

	// 客户端流式调用
	callLotsOfGreetings(client)

	// 双向流式调用
	callBidiHello(client)
}

func checkServerHealth(conn *grpc.ClientConn) {
	healthClient := grpc_health_v1.NewHealthClient(conn)

	// 测试Check接口
	respCheck, err := healthClient.Check(context.Background(), &grpc_health_v1.HealthCheckRequest{Service: "hello.HelloService"})
	if err != nil {
		log.Printf("Health check failed: %v", err)
		return
	}

	log.Printf("Server health status: %v", respCheck.Status)

	// 测试List接口
	respList, err := healthClient.List(context.Background(), &grpc_health_v1.HealthListRequest{})
	if err != nil {
		log.Printf("Health list failed: %v", err)
		return
	}

	log.Printf("Server health list: %v", respList.Statuses)

	// 测试Watch接口
	stream, err := healthClient.Watch(context.Background(), &grpc_health_v1.HealthCheckRequest{Service: "hello.HelloService"})
	if err != nil {
		log.Printf("Health watch failed: %v", err)
		return
	}

	// 接收Watch接口的响应
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Health watch error: %v", err)
			return
		}
		log.Printf("Server health watch: %v", resp)
	}
}

func callSayHello(client pb.HelloServiceClient) {
	// ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// defer cancel()

	// 1. 创建请求
	req := &pb.HelloRequest{
		Name: "John Doe",
		Age:  30,
	}

	// 创建带有元数据的上下文
	md := metadata.Pairs("client-key", "client-value")
	ctx := metadata.NewOutgoingContext(context.Background(), md)
	var header, trailer metadata.MD

	// 2. 调用方法（触发拦截器）
	res, err := client.SayHello(ctx, req, grpc.Header(&header), grpc.Trailer(&trailer), grpc.UseCompressor(gzip.Name)) // ← 这里进入拦截器
	if err != nil {
		s, ok := status.FromError(err) // ok:（true表示是gRPC错误，false表示非gRPC错误）
		log.Printf("SayHello failed: %v - %v", s.Code(), s.Message())
		if ok {
			switch s.Code() {
			case codes.InvalidArgument:
				log.Printf("Invalid argument: %v", s.Message())
			case codes.DeadlineExceeded:
				log.Printf("Timeout exceeded")
			default:
				log.Printf("RPC failed: %v", err)
			}
		} else {
			log.Printf("Non-gRPC error: %v", err)
		}
		return
	}

	// 处理元数据
	log.Printf("Received header: %v", header)
	log.Printf("Received trailer: %v", trailer)

	// 3. 打印响应
	log.Printf("SayHello response: %+v", res) // ← 这里打印响应
}

func callLotsOfReplies(client pb.HelloServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := &pb.HelloRequest{Name: "Stream Test"}
	stream, err := client.LotsOfReplies(ctx, req)
	if err != nil {
		log.Fatalf("LotsOfReplies failed: %v", err)
	}

	for {
		res, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Error receiving stream: %v", err)
		}
		log.Printf("Stream reply: %+v", res)
	}
}

func callLotsOfGreetings(client pb.HelloServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.LotsOfGreetings(ctx)
	if err != nil {
		log.Fatalf("LotsOfGreetings failed: %v", err)
	}

	names := []string{"Alice", "Bob", "Charlie"}
	for _, name := range names {
		if err := stream.Send(&pb.HelloRequest{Name: name}); err != nil {
			log.Fatalf("Error sending stream: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}

	reply, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("CloseAndRecv failed: %v", err)
	}
	log.Printf("LotsOfGreetings summary: %+v", reply)
}

/*
通信流程示意图：

客户端 (callBidiHello)          服务端 (BidiHello)

	|                             |
	|--- 建立双向流连接 ----------->|
	|                             |
	|--- 启动接收协程 ------------>|
	|                             |
	|--- 发送 "Tom" ------------->|
	|<-- 返回响应 ----------------|
	|    打印: "Hello, Tom!"      |
	|                             |
	|--- 发送 "Jerry" ----------->|
	|<-- 返回响应 ----------------|
	|    打印: "Hello, Jerry!"    |
	|                             |
	|--- 发送 "Spike" ----------->|
	|<-- 返回响应 ----------------|
	|    打印: "Hello, Spike!"    |
	|                             |
	|--- CloseSend() ------------>|
	|<-- EOF (流结束) ------------|
	|--- 等待接收完成 ------------>|
	|                             |
*/
func callBidiHello(client pb.HelloServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.BidiHello(ctx)
	if err != nil {
		log.Fatalf("BidiHello failed: %v", err)
	}

	// 双向通信处理
	waitc := make(chan struct{})

	// 接收协程
	go func() {
		for {
			res, err := stream.Recv()
			if err == io.EOF {
				close(waitc)
				return
			}
			if err != nil {
				log.Fatalf("Error receiving: %v", err)
			}
			log.Printf("BidiHello received: %v", res.Greeting)
		}
	}()

	// 发送协程
	names := []string{"Tom", "Jerry", "Spike"}
	for _, name := range names {
		if err := stream.Send(&pb.HelloRequest{Name: name}); err != nil {
			log.Fatalf("Error sending: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}

	stream.CloseSend() // 通知服务端客户端发送完成
	<-waitc
}
