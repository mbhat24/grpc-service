package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	userv1 "github.com/maheshbhat/grpc-service/api/gen/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserStore struct {
	userv1.UnimplementedUserServiceServer
	mu    sync.RWMutex
	users map[string]*userv1.User
}

func NewUserStore() *UserStore {
	return &UserStore{
		users: make(map[string]*userv1.User),
	}
}

func (s *UserStore) CreateUser(ctx context.Context, req *userv1.CreateUserRequest) (*userv1.User, error) {
	if req.Email == "" || req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "email and name are required")
	}

	now := timestamppb.New(time.Now().UTC())
	user := &userv1.User{
		Id:        uuid.New().String(),
		Email:     req.Email,
		Name:      req.Name,
		Age:       req.Age,
		Role:      req.Role,
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.mu.Lock()
	s.users[user.Id] = user
	s.mu.Unlock()

	return user, nil
}

func (s *UserStore) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.User, error) {
	s.mu.RLock()
	user, ok := s.users[req.Id]
	s.mu.RUnlock()

	if !ok {
		return nil, status.Errorf(codes.NotFound, "user %s not found", req.Id)
	}
	return user, nil
}

func (s *UserStore) UpdateUser(ctx context.Context, req *userv1.UpdateUserRequest) (*userv1.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[req.Id]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "user %s not found", req.Id)
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Age != nil {
		user.Age = *req.Age
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.Active != nil {
		user.Active = *req.Active
	}
	user.UpdatedAt = timestamppb.New(time.Now().UTC())

	return user, nil
}

func (s *UserStore) DeleteUser(ctx context.Context, req *userv1.DeleteUserRequest) (*emptypb.Empty, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[req.Id]; !ok {
		return nil, status.Errorf(codes.NotFound, "user %s not found", req.Id)
	}

	delete(s.users, req.Id)
	return &emptypb.Empty{}, nil
}

func (s *UserStore) ListUsers(ctx context.Context, req *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var users []*userv1.User
	for _, u := range s.users {
		if req.Filter == "" || u.Role == req.Filter {
			users = append(users, u)
		}
	}

	return &userv1.ListUsersResponse{
		Users:      users,
		TotalCount: int32(len(users)),
	}, nil
}

func (s *UserStore) StreamUsers(req *emptypb.Empty, stream userv1.UserService_StreamUsersServer) error {
	s.mu.RLock()
	users := make([]*userv1.User, 0, len(s.users))
	for _, u := range s.users {
		users = append(users, u)
	}
	s.mu.RUnlock()

	for _, u := range users {
		if err := stream.Send(u); err != nil {
			return fmt.Errorf("send user: %w", err)
		}
	}
	return nil
}
