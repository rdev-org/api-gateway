package service

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "github.com/rdev-org/contracts/pb/users"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
)

type UserService struct {
	Conn *grpc.ClientConn
	Auth pb.AuthenticationClient
}

func SetUserService(url string) (UserService, error) {
	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to user service: %v", err)
	}

	conn.Connect()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	for {
		state := conn.GetState()
		if state == connectivity.Ready {
			break
		}

		if !conn.WaitForStateChange(ctx, state) {
			conn.Close()
			return UserService{}, fmt.Errorf("timeout: user service at %s is unreachable (state: %v)", url, state)
		}
	}

	return UserService{
		Conn: conn,
		Auth: pb.NewAuthenticationClient(conn),
	}, nil
}
