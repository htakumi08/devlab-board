package commands

import (
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	grpcv1 "app/gen/grpclab/v1"
	"app/grpclab"
)

// newGRPCListener は、指定されたTCPポートにgRPC通信用の入口を作る。
func newGRPCListener(host, port string, local bool) (net.Listener, error) {
	// Plaintext RPC is a local lab. Outside development, only this host may reach it.
	if !local {
		host = "127.0.0.1"
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		return nil, fmt.Errorf("listen on gRPC port %s: %w", port, err)
	}

	return listener, nil
}

// newGRPCServer は、gRPCの受付本体を作り、利用可能なサービスを登録する。
// TCP listenerの作成とServeの開始は、HTTPとの起動・停止を調整するboard:serveが担当する。
func newGRPCServer(local bool) *grpc.Server {
	server := grpc.NewServer(grpc.MaxRecvMsgSize(64 << 10))
	grpcv1.RegisterGreetingServiceServer(server, grpclab.NewGreetingServer())
	if local {
		reflection.Register(server)
	}

	return server
}
