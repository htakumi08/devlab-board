package commands

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"go.laravel.com/console"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	grpcv1 "app/gen/grpclab/v1"
)

// GRPCHello calls the local, plaintext greeting lab.
type GRPCHello struct {
	target, name string
	timeout      time.Duration
}

func (*GRPCHello) Name() string        { return "grpc:hello" }
func (*GRPCHello) Description() string { return "Call the local gRPC greeting service" }

func (h *GRPCHello) Flags(flags *flag.FlagSet) {
	flags.StringVar(&h.target, "target", "127.0.0.1:50051", "gRPC server address")
	flags.StringVar(&h.name, "name", "Taro", "name sent to GreetingService.Hello")
	flags.DurationVar(&h.timeout, "timeout", 3*time.Second, "RPC timeout")
}

func (h *GRPCHello) Run(ctx context.Context, c *console.Console) error {
	message, err := requestGreeting(ctx, h.target, h.name, h.timeout)
	if err != nil {
		return err
	}
	c.Line(message)
	return nil
}

func requestGreeting(
	parent context.Context,
	target string,
	name string,
	timeout time.Duration,
) (string, error) {
	// NewClientは仮想的な通信路を作る。実際の接続は通常、最初のRPCで開始される。
	connection, err := grpc.NewClient(
		target,
		// 現在のローカル学習環境はTLSを構成していないため、plaintextで接続する。
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return "", fmt.Errorf("create gRPC client connection: %w", err)
	}
	defer func() {
		if closeErr := connection.Close(); closeErr != nil {
			log.Printf("close gRPC client connection: %v", closeErr)
		}
	}()

	client := grpcv1.NewGreetingServiceClient(connection)

	return callHello(parent, client, name, timeout)
}

// callHello は指定された期限内にHello RPCを1回呼び出し、応答メッセージを返す。
func callHello(
	parent context.Context,
	client grpcv1.GreetingServiceClient,
	name string,
	timeout time.Duration,
) (string, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	response, err := client.Hello(
		ctx,
		&grpcv1.HelloRequest{Name: name},
	)
	if err != nil {
		return "", fmt.Errorf("call GreetingService.Hello: %w", err)
	}

	return response.GetMessage(), nil
}
