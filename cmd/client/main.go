package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"os"
	"strings"
	"time"

	userv1 "github.com/maheshbhat/grpc-service/api/gen/v1"
	"github.com/maheshbhat/grpc-service/internal/client"
	"github.com/maheshbhat/grpc-service/internal/config"
	"github.com/maheshbhat/grpc-service/internal/logger"
	tlsutil "github.com/maheshbhat/grpc-service/pkg/tls"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/emptypb"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	var tlsProvider func() (*tls.Config, error)
	if cfg.Client.EnableTLS {
		tlsProvider = func() (*tls.Config, error) {
			if cfg.Client.TLSCert != "" && cfg.Client.TLSKey != "" {
				return tlsutil.LoadClientMTLS(cfg.Client.TLSCert, cfg.Client.TLSKey, cfg.Client.TLSCA)
			}
			return tlsutil.LoadClientCredentials(cfg.Client.TLSCA)
		}
	}

	conn, err := client.NewConnection(&cfg.Client, log.Logger, tlsProvider)
	if err != nil {
		log.Error("create client", zap.Error(err))
		os.Exit(1)
	}
	defer conn.Close()

	userClient := userv1.NewUserServiceClient(conn)

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("gRPC Client Interactive Shell")
	fmt.Println("Commands: create, get, list, update, delete, stream, quit")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		ctx = metadata.AppendToOutgoingContext(ctx, "x-request-id", fmt.Sprintf("cli-%d", time.Now().UnixNano()))

		switch parts[0] {
		case "create":
			if len(parts) < 4 {
				fmt.Println("Usage: create <email> <name> <age> [role]")
				cancel()
				continue
			}
			role := "user"
			if len(parts) > 4 {
				role = parts[4]
			}
			age := int32(0)
			fmt.Sscanf(parts[3], "%d", &age)
			resp, err := userClient.CreateUser(ctx, &userv1.CreateUserRequest{
				Email: parts[1],
				Name:  parts[2],
				Age:   age,
				Role:  role,
			})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Created: %+v\n", resp)
			}

		case "get":
			if len(parts) < 2 {
				fmt.Println("Usage: get <id>")
				cancel()
				continue
			}
			resp, err := userClient.GetUser(ctx, &userv1.GetUserRequest{Id: parts[1]})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("User: %+v\n", resp)
			}

		case "list":
			resp, err := userClient.ListUsers(ctx, &userv1.ListUsersRequest{PageSize: 100})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Users (%d total):\n", resp.TotalCount)
				for _, u := range resp.Users {
					fmt.Printf("  - %s (%s, %s)\n", u.Id, u.Name, u.Email)
				}
			}

		case "update":
			if len(parts) < 3 {
				fmt.Println("Usage: update <id> <field=value> ...")
				cancel()
				continue
			}
			req := &userv1.UpdateUserRequest{Id: parts[1]}
			for _, kv := range parts[2:] {
				kvParts := strings.SplitN(kv, "=", 2)
				if len(kvParts) != 2 {
					continue
				}
				switch kvParts[0] {
				case "email":
					req.Email = &kvParts[1]
				case "name":
					req.Name = &kvParts[1]
				case "role":
					req.Role = &kvParts[1]
				case "active":
					v := kvParts[1] == "true"
					req.Active = &v
				}
			}
			resp, err := userClient.UpdateUser(ctx, req)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Updated: %+v\n", resp)
			}

		case "delete":
			if len(parts) < 2 {
				fmt.Println("Usage: delete <id>")
				cancel()
				continue
			}
			_, err := userClient.DeleteUser(ctx, &userv1.DeleteUserRequest{Id: parts[1]})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Deleted successfully")
			}

		case "stream":
			stream, err := userClient.StreamUsers(ctx, &emptypb.Empty{})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				cancel()
				continue
			}
			fmt.Println("Streaming users:")
			for {
				u, err := stream.Recv()
				if err != nil {
					break
				}
				fmt.Printf("  - %s (%s)\n", u.Id, u.Name)
			}

		case "quit", "exit":
			cancel()
			return

		default:
			fmt.Println("Unknown command. Available: create, get, list, update, delete, stream, quit")
		}
		cancel()
	}
}
