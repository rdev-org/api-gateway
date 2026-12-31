package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	pb "github.com/rdev-org/contracts/pb/users"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
)

type UserService struct {
	conn *grpc.ClientConn
	Auth pb.AuthenticationClient
}

type UserServiceOptions struct {
	WaitForReady bool
	ReadyTimeout time.Duration
	DialOptions  []grpc.DialOption
}

func NewUserService(ctx context.Context, target string, opts UserServiceOptions) (*UserService, error) {
	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	dialOpts = append(dialOpts, opts.DialOptions...)

	conn, err := grpc.NewClient(target, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("create user service client: %w", err)
	}

	if opts.WaitForReady {
		timeout := opts.ReadyTimeout
		if timeout <= 0 {
			timeout = 3 * time.Second
		}
		if err := waitUntilReady(ctx, conn, timeout); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("user service at %s not ready: %w", target, err)
		}
	}

	return &UserService{
		conn: conn,
		Auth: pb.NewAuthenticationClient(conn),
	}, nil
}

func (s *UserService) Close() error {
	if s == nil || s.conn == nil {
		return nil
	}
	return s.conn.Close()
}

func waitUntilReady(ctx context.Context, conn *grpc.ClientConn, timeout time.Duration) error {
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn.Connect()
	for {
		state := conn.GetState()
		if state == connectivity.Ready {
			return nil
		}
		if state == connectivity.Shutdown {
			return errors.New("connection shut down")
		}
		if !conn.WaitForStateChange(waitCtx, state) {
			return fmt.Errorf("timed out waiting for ready state (last state: %s)", state)
		}
	}
}
