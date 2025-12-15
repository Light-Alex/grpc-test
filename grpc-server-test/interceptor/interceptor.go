package interceptor

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

// 一元拦截器
/*
参数说明:
- ctx context.Context: 调用上下文，包含超时、取消等信息
- req interface{}: 客户端请求的消息对象
- info *grpc.UnaryServerInfo: 方法信息（方法名、服务名等）
- handler grpc.UnaryHandler: 实际的服务处理方法
*/
func UnaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// 前置处理
	start := time.Now()

	// 调用方法
	resp, err := handler(ctx, req)

	// 后置处理
	log.Printf("Method: %s, Duration: %s, Error: %v", info.FullMethod, time.Since(start), err)

	return resp, err
}

// 流拦截器
/*
参数说明:
- srv interface{}: 服务实现对象
- ss grpc.ServerStream: 原始的服务器流对象
- info *grpc.StreamServerInfo: 流方法信息
- handler grpc.StreamHandler: 实际的流处理方法
*/
func StreamInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	// 前置处理
	log.Printf("Stream method: %s", info.FullMethod)
	start := time.Now()

	// 包装流
	wrappedStream := &wrappedServerStream{ss}

	// 调用方法
	err := handler(srv, wrappedStream)

	// 后置处理
	log.Printf("Stream completed, Method: %s, Duration: %s, Error: %v", info.FullMethod, time.Since(start), err)

	return err
}

type wrappedServerStream struct {
	grpc.ServerStream
}

func (w *wrappedServerStream) RecvMsg(m interface{}) error {
	err := w.ServerStream.RecvMsg(m)
	if err != nil {
		log.Printf("Receive message error: %v", err)
		return err
	}
	log.Printf("Receive message: %v", m)

	return nil
}

func (w *wrappedServerStream) SendMsg(m interface{}) error {
	log.Printf("Send message: %v", m)
	return w.ServerStream.SendMsg(m)
}
