// client.go
package client

import (
	"time"

	pb "grpc-client-test/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClient struct {
	conn   *grpc.ClientConn
	client pb.HelloServiceClient
}

func NewGRPCClient(addr string) (*GRPCClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()), // // 使用非安全连接（明文传输）
		grpc.WithConnectParams(grpc.ConnectParams{
			// 退避策略（Backoff）
			Backoff: backoff.Config{
				BaseDelay:  1.0 * time.Second, //  第一次重试等待1秒
				Multiplier: 1.6,               // 每次重试延迟乘以1.6倍
				MaxDelay:   10 * time.Second,  // 最大延迟不超过10秒；后续重试: 保持10秒间隔
			},
			MinConnectTimeout: 5 * time.Second, // 连接建立的最短超时时间
		}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(10*1024*1024), // 10MB接收限制
			grpc.MaxCallSendMsgSize(10*1024*1024), // 10MB发送限制
		),
	)
	if err != nil {
		return nil, err
	}

	return &GRPCClient{
		conn:   conn,
		client: pb.NewHelloServiceClient(conn),
	}, nil
}

func (c *GRPCClient) Close() error {
	return c.conn.Close()
}

// 封装各种调用方法...
